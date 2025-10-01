# Log Monitoring & Observability Platform - Design Decisions

This document records the key design decisions and their rationale.

## 1. Architecture: Clean Architecture

-   **Decision**: Adopt a Clean Architecture approach, separating the application into `domain`, `app` (use cases), `api` (delivery), and `infrastructure` layers.
-   **Rationale**:
    -   **Testability**: Business logic (`app` layer) is decoupled from external concerns like databases or frameworks, making it easy to unit test with mocks.
    -   **Maintainability**: The separation of concerns makes the codebase easier to understand, modify, and extend. Infrastructure components (e.g., switching from PostgreSQL to another database) can be swapped out with minimal impact on the core business logic.
    -   **Scalability**: Clear boundaries help in identifying and scaling individual components independently.

## 2. Core Language: Go

-   **Decision**: Use Go as the primary language for all backend services.
-   **Rationale**:
    -   **Concurrency**: Go's built-in support for goroutines and channels is ideal for handling high-throughput I/O operations like log ingestion and real-time streaming.
    -   **Performance**: Go compiles to a single, statically-linked binary with performance close to C/C++, which is crucial for a data-intensive platform.
    -   **Simplicity & Tooling**: The language is simple, has a strong standard library, and excellent tooling for building, testing, and deployment, leading to high developer productivity.

## 3. Storage: Tiered (PostgreSQL + S3)

-   **Decision**: Implement a two-tiered storage strategy: PostgreSQL for recent "hot" data and S3 for older "cold" data.
-   **Rationale**:
    -   **Cost-Efficiency**: Storing massive amounts of historical log data in a high-performance database like PostgreSQL is expensive. S3 provides a much cheaper alternative for long-term archival.
    -   **Performance**: Keeping recent, frequently-queried data in an indexed PostgreSQL database ensures fast query performance.
    -   **Lazy Rehydration**: Instead of pre-indexing all cold data, we rehydrate it on-demand. This saves significant compute and storage costs, aligning with the USP of being a cost-efficient platform. Metadata in PostgreSQL (e.g., time ranges, bloom filters) helps minimize the amount of data scanned from S3.

## 4. Messaging & Durability: Kafka

-   **Decision**: Use Kafka as the message broker between the ingestion API and the log processor.
-   **Rationale**:
    -   **Durability**: Kafka provides at-least-once delivery guarantees and persists messages to disk, ensuring that no logs are lost even if the processing service is down.
    -   **Scalability & Throughput**: Kafka is designed for extremely high throughput and can be scaled horizontally to handle millions of messages per second.
    -   **Decoupling (Buffering)**: It acts as a buffer, absorbing ingestion spikes and allowing the `API Server` to respond quickly to clients while the `Log Processor` consumes messages at its own pace.

## 5. Real-Time Tailing: Redis Pub/Sub + SSE

-   **Decision**: Use Redis Pub/Sub for broadcasting new logs and Server-Sent Events (SSE) for streaming to the client.
-   **Rationale**:
    -   **Low Latency**: Redis Pub/Sub is extremely fast and well-suited for real-time, fire-and-forget messaging required for tailing. It's simpler and lower overhead than using Kafka for this specific use case.
    -   **Simplicity**: SSE is a simple, browser-native protocol for unidirectional server-to-client streaming over a standard HTTP connection, avoiding the complexity of WebSockets where bidirectional communication is not needed.

## 6. Frontend: Vanilla JS + Tailwind CSS (CDN)

-   **Decision**: Build a minimal frontend using Vanilla JavaScript and include Tailwind CSS via a CDN, served directly by the Go backend.
-   **Rationale**:
    -   **Simplicity & Speed**: Avoids the complexity of a modern frontend framework (React, Vue) and its associated build toolchain. This is sufficient for a feature-focused, internal-style tool.
    -   **Zero Build Step**: Serving static files and using a CDN for CSS simplifies the development and deployment pipeline.
    -   **Backend-Hosted**: The Go server can render initial HTML templates, which are then enhanced by JavaScript. This keeps the entire application within a single deployable binary.

## 7. Observability: Prometheus & OpenTelemetry

-   **Decision**: Use Prometheus for metrics and OpenTelemetry for distributed tracing.
-   **Rationale**:
    -   **Industry Standard**: Prometheus is the de-facto standard for metrics and alerting in cloud-native environments.
    -   **Vendor Agnostic Tracing**: OpenTelemetry provides a standardized way to instrument code for tracing, allowing us to send trace data to various backends (Jaeger, Datadog, etc.) without changing the code.
    -   **Holistic View**: Combining metrics (the "what") and traces (the "why") provides a comprehensive view of system health and performance.

