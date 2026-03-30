# Inbox SDK Design (MVP)

## Goal
Build a Go SDK that exposes productized public APIs for Inbox async sending while keeping internal messaging APIs for microservices, backed by NATS Core + JetStream + MongoDB.

## Scope
- Public APIs:
  - `Inbox.SendMessageAsync`
  - `Inbox.GetMessage`
  - `Operations.Get`
  - `Operations.Wait`
- Internal APIs:
  - `Bus.SendCommand`
  - `Bus.PublishEvent`
  - `Bus.HandleCommand`
  - `Bus.SubscribeEvent`
- Environment and verification:
  - `docker-compose` for MongoDB + NATS (with JetStream)
  - Integration tests run via `go test` after manual `docker compose up -d`

## Architecture
- Public client layer in `client/` for stable external SDK contracts.
- Internal bus/transport/repository in `internal/` for service-to-service behavior.
- Contract split:
  - `contracts/public/*` for external stability.
  - `contracts/internal/*` for internal evolution.
- MongoDB stores operation and message state as the source of truth for query/wait.

## Package Layout
- `cmd/inbox-worker`: internal command/event handlers.
- `client/`: SDK entry and domain APIs.
- `contracts/common`: shared operation/envelope metadata.
- `contracts/public/inbox`: public request/response models.
- `contracts/internal/inbox`: command/event models.
- `internal/bus`: internal messaging abstraction.
- `internal/transport`: NATS Core and JetStream wrappers.
- `internal/repository`: MongoDB repositories.
- `internal/subject`: subject constants.
- `deploy/docker-compose.yml`: local dependencies.
- `tests/integration`: end-to-end scenarios.

## Data Flow
1. `SendMessageAsync` sends `cmd.inbox.send` via NATS request-reply.
2. Worker handles command, persists accepted state, publishes `evt.inbox.accepted`.
3. Worker finishes delivery and updates MongoDB as `delivered` or `failed`.
4. Worker publishes final event (`evt.inbox.delivered` / `evt.inbox.failed`).
5. `Operations.Get/Wait` reads operation status from MongoDB.
6. `Inbox.GetMessage` reads message status/payload from MongoDB.

## Why This Design
- Separates accepted vs completed semantics for async correctness.
- Keeps broker details internal while exposing stable product APIs.
- Demonstrates internal bus usage without mixing business handlers into SDK public surface.
- Enables deterministic integration tests against real infrastructure.

## Compose and Testing Strategy
- User runs: `docker compose -f deploy/docker-compose.yml up -d`.
- Integration tests detect missing env/dependencies and skip with actionable message.
- Test asserts both public API outcomes and internal event publication.
