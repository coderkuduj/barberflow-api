# Functional and Non-Functional Requirements

## Functional requirements

### Authentication and authorization
- FR-AUTH-01: Support registration, login, JWT access and refresh token issuance, logout, and token rotation.
- FR-AUTH-02: Reject unexpected JWT algorithm, issuer, audience, and expiry.
- FR-AUTH-03: Enforce refresh token revocation and atomic rotation; at most one refresh succeeds under concurrency.
- FR-AUTH-04: Bind password reset to expiring single-use tokens without account disclosure.
- FR-RBAC-01: Enforce roles: platform administrator, shop owner, staff, customer.
- FR-RBAC-02: Deny suspended tenants and untrusted tenant switches immediately.
- FR-RBAC-03: Restrict tenant status changes, catalog writes, and reporting to approved roles.

### Tenant and shop management
- FR-TENANT-01: Represent tenant states: active and suspended.
- FR-TENANT-02: Reject duplicate tenant keys and invalid roles at the database level.
- FR-SHOP-01: Scope shops to a tenant with operating hours, timezone, and overnight opening behavior.
- FR-SHOP-02: Reject orphan shops and cross-tenant shop references.

### Staff and barber
- FR-STAFF-01: Support staff invitations with digest storage, expiry, and single-use acceptance.
- FR-STAFF-02: Reject expired, replayed, and unauthorized invitations.
- FR-BARBER-01: Scope barber profiles and availability to tenant and shop.
- FR-BARBER-02: Define schedule and availability states; reject off-shift and unavailable barbers.

### Service catalog
- FR-CATALOG-01: Constrain service duration to positive integers and pricing to integer minor units.
- FR-CATALOG-02: Include explicit currency and active status.
- FR-CATALOG-03: Scope catalog reads and writes to the shop.

### Customer
- FR-CUSTOMER-01: Enforce tenant-local customer uniqueness (e.g., contact within tenant).
- FR-CUSTOMER-02: Bound page size and order ties consistently for search and pagination.

### Queue
- FR-QUEUE-01: Implement the documented queue state transition matrix exactly.
- FR-QUEUE-02: Capture service price and duration at entry time.
- FR-QUEUE-03: Prevent duplicate active entries per customer/shop via constraint.
- FR-QUEUE-04: Provide FIFO ordering with a deterministic timestamp tie-breaker.
- FR-QUEUE-05: Exclude terminal entries from active queue results.
- FR-QUEUE-06: Support cancellation and requeue with permitted transitions and requeue ordering.
- FR-QUEUE-07: Issue scoped expiring public check-in and status tokens; bound public attempts.
- FR-QUEUE-08: Separate staff and customer response fields.

### Assignment and service execution
- FR-ASSIGN-01: Prevent incompatible overlapping active service sessions per barber/shop.
- FR-ASSIGN-02: Exclude off-shift, busy, and foreign staff from eligibility.
- FR-ASSIGN-03: Transactional next-customer assignment with exactly one winner under contention.
- FR-ASSIGN-04: Start only a called entry with an eligible barber.
- FR-ASSIGN-05: Atomically finish session and release barber on completion.
- FR-ASSIGN-06: No-show handling releases capacity without creating completed history.

### Real-time and notifications
- FR-SSE-01: Authenticated SSE queue streams; prevent cross-tenant subscriptions.
- FR-SSE-02: Support reconnect and state resynchronization from authoritative state.
- FR-OUTBOX-01: Persist queue events in a transactional outbox; roll back the event with its queue mutation.
- FR-OUTBOX-02: Recover unpublished events after worker restart.
- FR-NOTIFY-01: Background notification jobs with retry, deduplication, and bounded attempts.
- FR-NOTIFY-02: Enqueue only committed events for authorized recipients.

### Analytics and audit
- FR-ANALYTICS-01: Daily queue statistics and barber performance metrics, tenant-scoped.
- FR-ANALYTICS-02: Exclude unfinished sessions from duration metrics.
- FR-AUDIT-01: Record actor, action, resource, and time safely; protect audit records from ordinary update paths.
- FR-AUDIT-02: Expose audit history only to approved roles within the tenant.

### Security and operations
- FR-SEC-01: Redis-backed rate limiting across API instances.
- FR-SEC-02: Configure CORS and security headers.
- FR-SEC-03: Enforce request validation and pagination limits; reject oversized bodies.
- FR-OBS-01: Liveness endpoint returns success without contacting dependencies.
- FR-OBS-02: Readiness checks distinguish DB outage from liveness.
- FR-OBS-03: Graceful shutdown drains in-flight work within a bounded period.
- FR-OBS-04: Prometheus metrics with bounded labels, no customer identifiers.

## Non-functional requirements

### Performance
- NF-PERF-01: Liveness and readiness checks respond without blocking on dependencies.
- NF-PERF-02: HTTP request timeouts bound all handler work.
- NF-PERF-03: Page size is bounded; excessive page sizes are rejected.
- NF-PERF-04: Active queue lookup and reporting queries complete within measured p95 baselines.

### Reliability
- NF-REL-01: Startup timeouts for database and Redis pools; bounded reconnect and disconnect cleanup.
- NF-REL-02: Queue mutations and outbox events commit atomically.
- NF-REL-03: Unpublished outbox events are recovered after worker restart.
- NF-REL-04: Graceful shutdown drains in-flight work within a bounded shutdown window.
- NF-REL-05: Migrations tested on fresh and populated disposable databases; upgrades verified.

### Security
- NF-SEC-01: Passwords hashed with adaptive hashing (Argon2id) and bounded parameters.
- NF-SEC-02: Secrets never logged, printed, or included in response bodies.
- NF-SEC-03: Generic error messages externally; stable codes without stack traces or SQL.
- NF-SEC-04: Cross-tenant access denied by default, tested with two tenants.
- NF-SEC-05: Rate limiting enforced across instances and during Redis failure.

### Maintainability
- NF-MAINT-01: OpenAPI contract versioned with a prefix; error examples documented.
- NF-MAINT-02: Structured application logging with redaction of sensitive fields.
- NF-MAINT-03: Migrations and queries kept in `db/migrations` and `db/queries`; generated output in `db/sqlc`.

### Retention and recovery
- NF-RET-01: Refresh tokens and reset tokens are single-use and expiring.
- NF-RET-02: Invitation tokens are single-use and expiring.
- NF-RET-03: Audit records are append-only and protected from ordinary update paths.
- NF-REC-01: Measurable recovery target: outbox redelivery recovers unpublished events after restart.
- NF-REC-02: Backup and restore verified against a disposable database with record comparison.
- NF-REC-03: Rollback path available for failed migrations and deployments.

### Load assumptions
- NF-LOAD-01: Concurrent customer check-ins handled against real PostgreSQL with deterministic ordering.
- NF-LOAD-02: Concurrent barber assignment races resolve to one active allocation.
- NF-LOAD-03: Rate limiting tested across two API instances.
