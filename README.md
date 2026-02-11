# c2-beacon-anomaly-engine

Command-and-control beacon anomaly scoring service.

## What it does

Analyzes beacon-like telemetry narratives and returns prioritized anomaly findings.

## Architecture

```mermaid
flowchart LR
  Events["Input Events"] --> Core["Analysis Core"]
  Core --> API["HTTP API"]
  Core --> Findings["Risk Findings"]
```

## Quickstart

```bash
go test ./...
go run ./cmd/server
```

Endpoint: `POST /v1/beacon/analyze`
