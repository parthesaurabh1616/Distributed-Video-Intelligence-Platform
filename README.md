# Distributed Video Intelligence Platform

Real-time edge AI platform that processes concurrent camera streams, runs inference on each frame, and publishes threat events to Kafka — all within a sub-50ms latency budget.

## Architecture

```
Camera Streams (mock RTSP)
        │
        ▼
  Stream Simulator ──► Frame Channel (buffered)
        │
        ▼
  Worker Pool (Go goroutines)
        │
        ├──► AI Service (FastAPI) ──► Inference (~5ms)
        │
        ├──► Redis ──► Camera state (30s TTL)
        │
        └──► Kafka ──► threat-events topic
```

| Component      | Tech                        | Role                                  |
|----------------|-----------------------------|---------------------------------------|
| Processor      | Golang, goroutine pool      | Ingests frames, orchestrates pipeline |
| AI Service     | Python, FastAPI             | Frame inference, threat detection     |
| Event Bus      | Apache Kafka                | Durable threat event stream           |
| State Store    | Redis                       | Live camera status (hot path)         |
| Observability  | Prometheus `/metrics`       | Latency, throughput, error counters   |
| Orchestration  | Kubernetes + HPA            | Auto 2–20 processor pods              |

## Running Locally

**Requirements:** Docker, Docker Compose  
> If building natively (without Docker), run `go mod tidy` first to generate `go.sum`.

```bash
# Start everything
make up

# Stream logs from the processor
make logs

# Metrics (Prometheus format)
curl http://localhost:9090/metrics

# AI service health
curl http://localhost:8000/health

# Tear down
make down
```

## Configuration

| Env Variable      | Default         | Description                        |
|-------------------|-----------------|------------------------------------|
| `KAFKA_BROKERS`   | localhost:9092  | Comma-separated Kafka broker list  |
| `KAFKA_TOPIC`     | threat-events   | Topic for threat event publication |
| `REDIS_ADDR`      | localhost:6379  | Redis address                      |
| `AI_SERVICE_ADDR` | localhost:8000  | Python inference service address   |
| `WORKER_COUNT`    | 20              | Goroutine pool size                |
| `CAMERA_COUNT`    | 50              | Number of simulated camera streams |
| `METRICS_PORT`    | :9090           | Prometheus metrics port            |

## Key Design Decisions

- **Bounded worker pool** — goroutines are capped at `WORKER_COUNT`; frames are dropped under backpressure rather than letting the channel grow unbounded
- **45ms inference timeout** — each AI call has a hard context deadline to protect the latency SLO
- **Kafka key = camera ID** — ensures per-camera ordering of threat events without global ordering overhead
- **Redis TTL = 30s** — camera state expires automatically; no cleanup needed

## Kubernetes

```bash
kubectl apply -f k8s/
```

HPA scales processor pods from 2 → 20 on CPU, and AI service pods from 2 → 10.

## Metrics

| Metric                        | Type      | Description                        |
|-------------------------------|-----------|------------------------------------|
| `dvip_frames_processed_total` | Counter   | Total frames through the pool      |
| `dvip_threats_detected_total` | Counter   | Total threats published to Kafka   |
| `dvip_inference_errors_total` | Counter   | AI service call failures           |
| `dvip_inference_latency_ms`   | Histogram | End-to-end latency per frame (ms)  |

## Stack

`Golang` · `Apache Kafka` · `Redis` · `Python` · `FastAPI` · `Docker` · `Kubernetes` · `Prometheus`
