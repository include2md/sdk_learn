# Inbox SDK MVP Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a runnable Go SDK MVP for Inbox async send using NATS Core + JetStream + MongoDB, with public and internal usage paths plus integration tests.

**Architecture:** Public SDK APIs live in `client/` and never expose raw broker clients. Internal behavior lives behind `internal/bus`, `internal/transport`, and Mongo repositories. `cmd/inbox-worker` demonstrates internal handler usage and drives operation/message lifecycle.

**Tech Stack:** Go 1.23+, `nats.go` (Core + JetStream), MongoDB Go driver, Docker Compose, Go testing package.

---

### Task 1: Bootstrap module and skeleton

**Files:**
- Create: `go.mod`
- Create: `go.sum`
- Create: `client/client.go`
- Create: `errors/errors.go`
- Create: `internal/subject/inbox.go`

**Step 1: Write the failing test**
Create `client/client_test.go` with constructor validation test.

**Step 2: Run test to verify it fails**
Run: `go test ./client -run TestNewClientValidation -v`
Expected: FAIL (missing implementation).

**Step 3: Write minimal implementation**
Implement config struct, `New`, and basic error types.

**Step 4: Run test to verify it passes**
Run: `go test ./client -run TestNewClientValidation -v`
Expected: PASS.

### Task 2: Define contracts and envelope

**Files:**
- Create: `contracts/common/operation.go`
- Create: `contracts/common/envelope.go`
- Create: `contracts/public/inbox/requests.go`
- Create: `contracts/public/inbox/responses.go`
- Create: `contracts/internal/inbox/command.go`
- Create: `contracts/internal/inbox/event.go`

**Step 1: Write the failing test**
Create `contracts/common/operation_test.go` asserting status constants and terminal-state helper.

**Step 2: Run test to verify it fails**
Run: `go test ./contracts/common -run TestOperationStatusTerminal -v`
Expected: FAIL.

**Step 3: Write minimal implementation**
Add operation models, envelope metadata fields, and inbox command/event DTOs.

**Step 4: Run test to verify it passes**
Run: `go test ./contracts/common -run TestOperationStatusTerminal -v`
Expected: PASS.

### Task 3: Mongo repositories for operation/message state

**Files:**
- Create: `internal/repository/mongo_operation.go`
- Create: `internal/repository/mongo_message.go`
- Create: `internal/repository/models.go`
- Create: `internal/repository/repository_test.go`

**Step 1: Write the failing test**
Write repository round-trip tests with `t.Skip` when `MONGO_URI` is missing.

**Step 2: Run test to verify it fails**
Run: `go test ./internal/repository -run TestOperationRepositoryUpsertAndGet -v`
Expected: FAIL or SKIP (if env missing).

**Step 3: Write minimal implementation**
Implement upsert/get operations and message persistence.

**Step 4: Run test to verify it passes**
Run: `go test ./internal/repository -run TestOperationRepositoryUpsertAndGet -v`
Expected: PASS or SKIP.

### Task 4: NATS transports and internal bus

**Files:**
- Create: `internal/transport/nats_core.go`
- Create: `internal/transport/jetstream.go`
- Create: `internal/bus/bus.go`
- Create: `internal/bus/types.go`
- Create: `internal/bus/bus_test.go`

**Step 1: Write the failing test**
Add bus behavior tests for handler registration and publish/subscribe wiring.

**Step 2: Run test to verify it fails**
Run: `go test ./internal/bus -run TestBus -v`
Expected: FAIL.

**Step 3: Write minimal implementation**
Implement command send/handle and event publish/subscribe adapters.

**Step 4: Run test to verify it passes**
Run: `go test ./internal/bus -run TestBus -v`
Expected: PASS.

### Task 5: Public Inbox and Operations clients

**Files:**
- Create: `client/inbox.go`
- Create: `client/operations.go`
- Create: `client/inbox_test.go`
- Create: `client/operations_test.go`

**Step 1: Write the failing test**
Test `SendMessageAsync` returns accepted operation and `Wait` polls until terminal status.

**Step 2: Run test to verify it fails**
Run: `go test ./client -run 'TestSendMessageAsync|TestOperationsWait' -v`
Expected: FAIL.

**Step 3: Write minimal implementation**
Map public requests to internal command/query subjects and repository-backed wait logic.

**Step 4: Run test to verify it passes**
Run: `go test ./client -run 'TestSendMessageAsync|TestOperationsWait' -v`
Expected: PASS.

### Task 6: Internal worker scenario

**Files:**
- Create: `cmd/inbox-worker/main.go`
- Create: `cmd/inbox-worker/worker.go`
- Create: `cmd/inbox-worker/worker_test.go`

**Step 1: Write the failing test**
Test command handling updates operation/message and emits final events.

**Step 2: Run test to verify it fails**
Run: `go test ./cmd/inbox-worker -run TestHandleSendCommand -v`
Expected: FAIL.

**Step 3: Write minimal implementation**
Implement command handler and simulated delivery flow.

**Step 4: Run test to verify it passes**
Run: `go test ./cmd/inbox-worker -run TestHandleSendCommand -v`
Expected: PASS.

### Task 7: Compose and integration test

**Files:**
- Create: `deploy/docker-compose.yml`
- Create: `tests/integration/inbox_e2e_test.go`
- Create: `tests/integration/testenv.go`
- Modify: `README.md`

**Step 1: Write the failing test**
Create E2E test requiring `NATS_URL` and `MONGO_URI` env.

**Step 2: Run test to verify it fails**
Run: `go test ./tests/integration -run TestInboxE2E -v`
Expected: FAIL (before implementation) or SKIP (if env missing).

**Step 3: Write minimal implementation**
Add compose file and test wiring instructions.

**Step 4: Run test to verify it passes**
Run:
- `docker compose -f deploy/docker-compose.yml up -d`
- `go test ./tests/integration -run TestInboxE2E -v`
Expected: PASS.

### Task 8: Full verification

**Files:**
- Modify: `README.md`

**Step 1: Run complete test suite**
Run: `go test ./... -v`
Expected: unit tests pass; integration passes when dependencies are up.

**Step 2: Verify formatted code**
Run: `gofmt -w $(find . -name '*.go' -not -path './vendor/*')`
Then: `go test ./...`
Expected: PASS.

**Step 3: Summarize evidence**
Capture exact commands and outcomes in final report.
