# ADR 001 — Adopt modular monolith architecture

## Status

Accepted

## Context

BarberFlow API is a Go backend for multi-tenant queue management. The initial release must deliver tenants, shops, staff, customers, services, queue, assignment, real-time streams, notifications, analytics, and audit as a single deployable service. A distributed microservices design would introduce operational complexity (service discovery, inter-service networking, distributed transactions, deployment orchestration) before the team has validated demand or load characteristics. A single monolithic repository with a single binary is simpler to develop, test, deploy, and observe.

## Decision

Adopt a **modular monolith** architecture:

- One Go module: `github.com/swalihu/barberflow-api`
- Three entry points wire internal domain packages:
  - `cmd/api` — HTTP API server
  - `cmd/worker` — background job processor (notifications, outbox dispatch)
  - `cmd/admin` — administrative tooling
- Internal domain packages, one per bounded context: `tenant`, `shop`, `staff`, `barber`, `customer`, `service`, `queue`, `auth`, `notification`, `analytics`, `audit`
- Schema and queries live in `db/migrations` and `db/queries`; generated output in `db/sqlc`
- API contract in `api/openapi.yaml`
- Cross-module tests in `tests/`; workflows in `.github/workflows`; runbooks in `docs/runbooks`

Module ownership is explicit: each domain package owns its model, repository, service, and errors. Cross-module access goes through exported service interfaces, never direct package-internal state.

## Consequences

### Positive
- Simple deployment: one binary, one database, one Redis instance.
- Atomic transactions across domains (e.g., registration creates owner, tenant, and membership in one transaction; queue mutation and outbox event commit together).
- Straightforward testing: in-process unit and integration tests, no service virtualization.
- Shared code and types reduce duplication.

### Negative / trade-offs
- All domains share one process and one database; a failure or noisy neighbor in one domain can affect others. Mitigated by bounded timeouts, connection pools, rate limiting, and tenant-scoped queries.
- No independent scaling of hot domains (e.g., queue vs. analytics). Acceptable for v1.0.0; extraction to services can be revisited after load data exists.
- Tighter coupling risk: domain packages must not import each other's internals. Enforced by code review and interface boundaries.
- Eventually, outbox dispatch couples the API database to Redis; this is deliberate and isolated to the notification/write path.

## Review

Revisit before Phase 16 if load profiling shows a single domain contending for shared resources. Do not extract services speculatively.
