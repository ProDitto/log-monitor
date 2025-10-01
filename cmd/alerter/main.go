package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"log-monitoring/internal/app"
	"log-monitoring/internal/domain"
	"log-monitoring/internal/infrastructure/database"
	"log-monitoring/internal/infrastructure/notifier"
	"log-monitoring/internal/infrastructure/repository"
	"log-monitoring/pkg/config"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	dbPool, err := database.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	alertRuleRepo := repository.NewPostgresAlertRuleRepository(dbPool)
	logRepo := repository.NewPostgresLogRepository(dbPool)
	// Note: In a real system, S3 client and repo would be needed for cold storage search
	searchService := app.NewSearchService(logRepo, nil, nil)
	stdoutNotifier := notifier.NewStdoutNotifier()

	slog.Info("Alerter worker started", "evaluation_interval", cfg.AlerterEvaluationInterval)

	var wg sync.WaitGroup
	wg.Add(1)
	go runEvaluationLoop(ctx, &wg, cfg.AlerterEvaluationInterval, alertRuleRepo, searchService, stdoutNotifier)

	<-ctx.Done()
	slog.Info("Shutting down alerter worker...")
	wg.Wait()
	slog.Info("Alerter worker stopped gracefully")
}

func runEvaluationLoop(
	ctx context.Context,
	wg *sync.WaitGroup,
	interval time.Duration,
	repo domain.AlertRuleRepository,
	searcher app.SearchUseCase,
	notifier notifier.Notifier,
) {
	defer wg.Done()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			slog.Info("Running alert evaluation cycle")
			evaluateRules(ctx, repo, searcher, notifier)
		}
	}
}

func evaluateRules(
	ctx context.Context,
	repo domain.AlertRuleRepository,
	searcher app.SearchUseCase,
	notifier notifier.Notifier,
) {
	rules, err := repo.FindAllEnabled(ctx)
	if err != nil {
		slog.Error("failed to fetch enabled alert rules", "error", err)
		return
	}

	slog.Info("Evaluating alert rules", "count", len(rules))

	for _, rule := range rules {
		go func(r *domain.AlertRule) {
			slog.Info("Evaluating rule", "rule_id", r.ID, "rule_name", r.Name)
			now := time.Now()
			searchParams := app.SearchParams{
				TenantID: r.TenantID,
				Query:    r.Query,
				Start:    now.Add(-time.Duration(r.IntervalSeconds) * time.Second),
				End:      now,
				Limit:    r.Threshold + 1, // Fetch one more to confirm threshold is met
			}

			result, err := searcher.Search(ctx, searchParams)
			if err != nil {
				slog.Error("failed to execute search for alert rule", "rule_id", r.ID, "error", err)
				return
			}

			if len(result.Logs) >= r.Threshold {
				slog.Warn("Alert triggered", "rule_id", r.ID, "rule_name", r.Name, "threshold", r.Threshold, "count", len(result.Logs))
				if err := notifier.Notify(ctx, r, len(result.Logs)); err != nil {
					slog.Error("failed to send notification", "rule_id", r.ID, "error", err)
				}
			}
		}(rule)
	}
}

