# ADR 002 — Multi-tenancy strategy

## Status

Accepted

## Context

BarberFlow serves many barbershops (tenants) from a single database and API. Every piece of data — tenants, shops, staff, customers, services, queue entries, sessions, events, notifications, audit records — belongs to exactly one tenant. The system must prevent any actor from reading or writing another tenant's data, while allowing platform administrators to operate across tenants under audit.

## Decision

Use **logical tenant isolation with row-level tenant scoping**:

1. **Single shared database**, one schema for all tenants. Each tenant-owned table carries a `tenant_id` column.
2. **Tenant context derived from membership**, never from request parameters. After authentication, the subject's tenant membership is resolved and bound to the request context.
3. **All tenant-scoped queries include `tenant_id`** in the WHERE clause and join conditions; repositories reject calls without a tenant context (fail closed).
4. **Foreign keys reference `tenant_id`** where applicable so orphaned or cross-tenant rows cannot be inserted by application error.
5. **Unique constraints include `tenant_id`** so tenant-local uniqueness (e.g., customer contact within a tenant) is enforced by the database.
6. **Membership checks** verify identity + current membership + action + object ownership on every request. Deny access by default.
7. **Privileged access:** platform administrators may act across tenants only for provisioning, suspension, and audit review; every such action is audit logged. Public self-promotion to platform roles is prevented.
8. **Threat scenarios and mitigations:**
   - *Cross-tenant ID guessing:* tenant-scoped lookups return "not found" generically, never confirming existence of another tenant's record.
   - *Unauthorized tenant switch:* membership binds the subject to their tenant; switching tenants requires a new authenticated session with valid membership in the target tenant.
   - *Suspended tenant:* all access is denied immediately on the next authenticated request; live tokens are invalidated for suspended tenants.
   - *Revoked membership:* membership lookup uses digests and supports revocation; revoked members lose access immediately.
   - *Cross-tenant cache/job/event leakage:* caches, jobs, events, and exports are scoped to the authorized tenant.
   - *Privileged escalation:* platform administrator actions require platform credentials and are audit logged; staff cannot elevate their own role.

9. **Testing:** negative cases are tested with two tenants (tenant A credentials must not read, write, cache, job, or stream tenant B resources).

## Consequences

### Positive
- Simple operations: one database to back up, migrate, and monitor.
- Strong consistency: cross-domain transactions span tenants only through explicit platform actions.
- Database-enforced tenant scoping via constraints reduces application-level leakage risk.

### Negative / trade-offs
- A schema migration affects all tenants simultaneously; backward-compatible changes are required (expansion, backfill, transition, removal).
- Noisy tenant could consume shared connection pool or CPU; mitigated by pools, rate limiting, and bounded timeouts.
- Logical isolation relies on correct application and query authoring; reviewed via code review and tested with two-tenant isolation tests.

## Review

Revisit before Phase 17 if cross-tenant authorization coverage needs expansion across every scoped module.
