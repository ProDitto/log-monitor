# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /log-server ./cmd/server

# Final stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /log-server .
EXPOSE 8080
CMD ["./log-server"]

