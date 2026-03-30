# SDK Upgrade Guide Template

> Use this template for every SDK release that requires consumer action.

---

## 1. Release Summary

- Release Version: `vX.Y.Z`
- Release Date: `YYYY-MM-DD`
- Upgrade Type: `MAJOR | MINOR | PATCH`
- Affected Audience:
  - `External SDK users`
  - `Internal microservices`
  - `Platform/Operations`

### Why this release exists

Briefly explain the business/technical reason for the release.

---

## 2. Compatibility Statement

### Backward compatibility

- [ ] Fully backward compatible
- [ ] Backward compatible with caveats
- [ ] Breaking changes included

### Supported from/to versions

- Minimum supported previous version: `vA.B.C`
- Recommended upgrade path: `vA.B.C -> vX.Y.Z`

### Breaking change overview (if any)

| Area | Change | Impact | Required Action |
|---|---|---|---|
| `client API` | `...` | `compile/runtime` | `...` |
| `contracts/public` | `...` | `consumer parsing` | `...` |
| `errors` | `...` | `error handling` | `...` |

---

## 3. What Changed

### Added

- `...`

### Changed

- `...`

### Deprecated

- `...`
- Deprecation deadline: `YYYY-MM-DD` (or release `vN+1`)

### Removed (MAJOR only)

- `...`

---

## 4. Public SDK Migration

### 4.1 Before

```go
// old usage
```

### 4.2 After

```go
// new usage
```

### 4.3 Migration checklist

- [ ] Update SDK dependency version.
- [ ] Replace deprecated API calls.
- [ ] Adjust request/response field mapping.
- [ ] Re-validate timeout/retry settings.
- [ ] Re-run integration tests.

---

## 5. Internal Service Migration

For services using `internal` contracts and bus patterns.

### Command/Event contract changes

| Contract | Old | New | Action |
|---|---|---|---|
| `cmd.*` | `...` | `...` | `...` |
| `evt.*` | `...` | `...` | `...` |

### Subject changes

- Added: `...`
- Deprecated: `...`
- Removed: `...`

### Internal rollout order

1. Deploy producer compatibility layer (if needed).
2. Deploy consumers that support both old/new contracts.
3. Switch producers to new format.
4. Remove old compatibility path after validation window.

---

## 6. Data and Operation Semantics

Document changes to operation lifecycle semantics.

- Accepted semantics changed? `Yes/No`
- Terminal status model changed? `Yes/No`
- Operation store schema changes? `Yes/No`

If yes, explain migration plan for persisted `operations/messages`.

---

## 7. Error Model Changes

| Error Code | Previous Behavior | New Behavior | Consumer Action |
|---|---|---|---|
| `...` | `...` | `...` | `...` |

---

## 8. Verification Plan

### Required commands

```bash
go test ./...
go test ./tests/integration -v
```

Add release-specific verification commands here:

```bash
# e.g. contract compatibility checks
```

### Acceptance criteria

- [ ] All unit tests pass.
- [ ] Integration tests pass against docker-compose dependencies.
- [ ] No unresolved deprecation warnings in target services.
- [ ] Observability dashboards/alerts remain healthy after rollout.

---

## 9. Rollout and Rollback Plan

### Rollout

1. Stage environment validation.
2. Canary on selected services.
3. Full rollout.

### Rollback trigger

- Define objective rollback conditions (error rate, timeout, failed operations, etc.).

### Rollback steps

1. Revert dependency to `vPrevious`.
2. Re-deploy affected services.
3. Verify recovery metrics.

---

## 10. Communication

### Release notes summary (copy-ready)

`<short summary for announcements>`

### Teams notified

- [ ] SDK consumers
- [ ] Internal microservice owners
- [ ] Platform/SRE
- [ ] QA

### Links

- Design doc: `doc/go-sdk-design-spec.md`
- Detailed explanation: `doc/explain.md`
- Changelog entry: `...`
- Tracking issue/ticket: `...`

---

## 11. Maintainer Sign-off

- Author: `...`
- Reviewer(s): `...`
- Approved date: `YYYY-MM-DD`
- Release tag: `vX.Y.Z`

