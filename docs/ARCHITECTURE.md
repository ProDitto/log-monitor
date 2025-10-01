# Log Monitoring & Observability Platform - Architecture

## 1. Overview

This document outlines the high-level architecture of the Log Monitoring & Observability Platform. The system is designed as a scalable, multi-tenant, and cost-efficient solution for ingesting, storing, and querying large volumes of log data.

The architecture follows the principles of Clean Architecture, separating business logic from infrastructure concerns, and is built as a set of cooperating microservices.

## 2. System Components

The platform consists of three primary backend services and a frontend application, supported by several infrastructure components.

```
+-----------------+      +-----------------+      +-----------------+
|   API Clients   |----->|   Load Balancer |----->|   API Server    |
| (SDKs, Agents)  |      +-----------------+      |  (log-server)   |
+-----------------+                               +-------+---------+
                                                          |
                                                          v
                                                 +--------+--------+
                                                 |      Kafka      |
                                                 +--------+--------+
                                                          |
                                                          v
                                                 +--------+--------+
                                                 |  Log Processor  |
                                                 |   (processor)   |
                                                 +--------+--------+
                                                          |
                                     +--------------------+--------------------+
                                     |                    |                    |
                                     v                    v                    v
                              +------+------+    +--------+-------+    +-------+-------+
                              |  PostgreSQL |    |   Redis PubSub  |    |      S3       |
                              | (Hot Storage) |    |   (For Tailing) |    | (Cold Storage)|
                              +------+------+    +----------------+    +---------------+
                                     ^                    ^
                                     |                    |
                                     +--------------------+
                                     |
                             +-------+---------+
                             |   API Server    |
                             |  (Query/Tail)   |
                             +-----------------+
```

### 2.1. Services

-   **API Server (`cmd/server`)**: The primary public-facing service.
    -   **Responsibilities**: Handles all client interactions, including log ingestion, search queries, real-time tailing, and serving the web UI.
    -   **Interactions**: Authenticates users, validates incoming data, publishes valid logs to Kafka, queries hot storage (PostgreSQL) and cold storage (S3), and streams real-time logs via Redis Pub/Sub.

-   **Log Processor (`cmd/processor`)**: A background worker service.
    -   **Responsibilities**: Consumes raw log messages from Kafka, performs schema validation, enrichment, and batch-persists them into the appropriate storage tiers.
    -   **Interactions**: Subscribes to the Kafka `logs.ingest` topic, writes to PostgreSQL (hot storage), and archives to S3 (cold storage). It also publishes processed logs to Redis Pub/Sub for the tailing feature.

-   **Alerter (`cmd/alerter`)**: A background worker for monitoring and alerting.
    -   **Responsibilities**: Periodically fetches all enabled alert rules from PostgreSQL, executes the associated search query against the log data, and triggers notifications if thresholds are met.
    -   **Interactions**: Reads alert rules from PostgreSQL, uses the `SearchUseCase` to query logs, and sends notifications (initially to stdout).

### 2.2. Infrastructure

-   **Kafka**: Acts as a durable, high-throughput message bus. It decouples the ingestion endpoint from the processing and storage layers, providing resilience against backpressure and downstream failures.
-   **PostgreSQL**: Serves as the primary database for:
    -   **Hot Storage**: Stores recent log data (e.g., last 7 days) for fast querying.
    -   **Metadata**: Manages tenant/user information, alert rules, and metadata for cold storage chunks in S3.
-   **Redis**: Used for high-performance, low-latency tasks:
    -   **Rate Limiting & Deduplication**: Caches tenant quotas and event IDs at the ingestion edge.
    -   **Pub/Sub**: Powers the real-time log tailing feature by broadcasting newly ingested logs to subscribed clients.
-   **S3 (or compatible object store)**: Provides cost-effective, long-term storage for log data (cold storage). Logs are compressed and stored as NDJSON files.

## 3. Data Flow

### 3.1. Ingestion Flow

1.  A client sends a batch of JSON logs to the `POST /v1/ingest/bulk` endpoint on the **API Server**.
2.  The server authenticates the request via an API key (JWT).
3.  Rate limiting and optional deduplication are checked using **Redis**.
4.  The log batch is validated. Valid logs are marshaled and published as individual messages to a **Kafka** topic (`logs.ingest`).
5.  The **Log Processor** consumes messages from Kafka in batches.
6.  Each log is processed: timestamp normalization, schema validation, etc.
7.  The processed log is written to **PostgreSQL** for hot storage.
8.  The log is also published to a tenant-specific **Redis Pub/Sub** channel for live tailing.
9.  Periodically, the processor archives logs from the hot tier to compressed files in **S3** and writes metadata about the S3 chunk to PostgreSQL.

### 3.2. Query Flow

1.  A user initiates a search from the web UI, which calls the `GET /v1/search` endpoint on the **API Server**.
2.  The server determines the query's time range.
3.  **Hot Query**: For recent data, the server queries the indexed **PostgreSQL** `logs` table directly.
4.  **Cold Query**: For older data, the server first queries the `s3_chunks` metadata table in PostgreSQL to identify relevant S3 objects. It then fetches, decompresses, and filters these objects on-the-fly (rehydration).
5.  Results from both hot and cold storage are merged, sorted, and returned to the client.

### 3.3. Tailing Flow

1.  A user enables "Live Tail" in the UI, which opens a Server-Sent Events (SSE) connection to `GET /v1/tail`.
2.  The **API Server** subscribes to the tenant's specific channel in **Redis Pub/Sub**.
3.  As the **Log Processor** writes new logs, it also publishes them to the Redis channel.
4.  The API Server receives these messages from Redis and streams them immediately to the client over the SSE connection.

## 4. Multi-Tenancy

-   **Data Isolation**: All data (logs, users, rules) is partitioned by a `tenant_id`. API requests are authenticated and authorized to ensure a user can only access their tenant's data.
-   **Resource Isolation**: Quotas, rate limits, and connection limits are managed on a per-tenant basis using Redis.

## 5. Observability

-   **Metrics**: All services expose Prometheus metrics (e.g., request rates, latency, queue depth).
-   **Tracing**: Services are instrumented with OpenTelemetry for distributed tracing to debug performance issues.
-   **Logging**: Services use structured logging for easier parsing and analysis.

