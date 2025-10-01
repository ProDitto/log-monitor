package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"log-monitoring/internal/domain"
	"log-monitoring/internal/infrastructure/s3"
	"log/slog"
	"sort"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
)

type searchService struct {
	logRepo   domain.LogRepository
	s3ChunkRepo domain.S3ChunkRepository
	s3Client  *s3.Client
}

func NewSearchService(logRepo domain.LogRepository, s3ChunkRepo domain.S3ChunkRepository, s3Client *s3.Client) SearchUseCase {
	return &searchService{
		logRepo:   logRepo,
		s3ChunkRepo: s3ChunkRepo,
		s3Client:  s3Client,
	}
}

func (s *searchService) Search(ctx context.Context, params SearchParams) (*SearchResult, error) {
	var wg sync.WaitGroup
	hotLogsChan := make(chan []*domain.Log, 1)
	coldLogsChan := make(chan []*domain.Log, 1)
	errChan := make(chan error, 2)

	// Search hot storage
	wg.Add(1)
	go func() {
		defer wg.Done()
		// For simplicity, we ignore cursor for hot storage and paginate the final merged result
		logs, _, err := s.logRepo.Search(ctx, params.TenantID, params.Query, params.Start, params.End, 1000, "") // Fetch a larger batch from hot
		if err != nil {
			errChan <- err
			return
		}
		hotLogsChan <- logs
	}()

	// Search cold storage
	wg.Add(1)
	go func() {
		defer wg.Done()
		logs, err := s.searchColdStorage(ctx, params)
		if err != nil {
			errChan <- err
			return
		}
		coldLogsChan <- logs
	}()

	wg.Wait()
	close(hotLogsChan)
	close(coldLogsChan)
	close(errChan)

	for err := range errChan {
		if err != nil {
			return nil, err
		}
	}

	hotLogs := <-hotLogsChan
	coldLogs := <-coldLogsChan

	allLogs := append(hotLogs, coldLogs...)

	// Sort by timestamp descending
	sort.Slice(allLogs, func(i, j int) bool {
		return allLogs[i].Timestamp.After(allLogs[j].Timestamp)
	})

	// Apply limit
	end := params.Limit
	if len(allLogs) < params.Limit {
		end = len(allLogs)
	}

	// Simple pagination for merged results (no cursor for now)
	resultLogs := allLogs[:end]

	return &SearchResult{
		Logs:       resultLogs,
		NextCursor: "", // TODO: Implement cursor for merged results
	}, nil
}

func (s *searchService) searchColdStorage(ctx context.Context, params SearchParams) ([]*domain.Log, error) {
	chunks, err := s.s3ChunkRepo.FindChunksByTimeRange(ctx, params.TenantID, params.Start, params.End)
	if err != nil {
		return nil, err
	}

	var wg sync.WaitGroup
	logsChan := make(chan *domain.Log, 1000) // Buffered channel
	errChan := make(chan error, len(chunks))

	zstdReader, _ := zstd.NewReader(nil)
	defer zstdReader.Close()

	for _, chunk := range chunks {
		wg.Add(1)
		go func(c *domain.S3ChunkMetadata) {
			defer wg.Done()
			compressedData, err := s.s3Client.Download(ctx, c.S3Key)
			if err != nil {
				errChan <- err
				return
			}

			decompressedData, err := zstdReader.DecodeAll(compressedData, nil)
			if err != nil {
				errChan <- err
				return
			}

			scanner := bufio.NewScanner(bytes.NewReader(decompressedData))
			for scanner.Scan() {
				line := scanner.Bytes()
				var log domain.Log
				if err := json.Unmarshal(line, &log); err != nil {
					slog.Warn("Failed to unmarshal log from S3", "error", err, "s3_key", c.S3Key)
					continue
				}

				if log.Timestamp.After(params.Start) && log.Timestamp.Before(params.End) && strings.Contains(log.Message, params.Query) {
					logsChan <- &log
				}
			}
		}(chunk)
	}

	wg.Wait()
	close(logsChan)
	close(errChan)

	for err := range errChan {
		if err != nil {
			return nil, err // Return first error
		}
	}

	var logs []*domain.Log
	for log := range logsChan {
		logs = append(logs, log)
	}

	return logs, nil
}

