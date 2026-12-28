# Product Requirements and MVP Scope

## Overview

BarberFlow API is a Go backend for multi-tenant queue management in barbershops.
Each barbershop is a tenant. Staff, customers, services, appointments, and queue
entries all belong to exactly one tenant, and data must never leak across tenants.

## Actors

| Actor | Description | Trust boundary |
|-------|-------------|----------------|
| Platform administrator | Provisions tenants and platform-level users; operates across all tenants | Global |
| Shop owner | Manages one barbershop tenant: shops, staff, services, customers, queue | Tenant-scoped |
| Shop staff | Barbers and receptionists working within a shop; check customers in, assign barbers, start and complete services | Tenant + shop-scoped |
| Customer | Joins a shop's public queue, checks in, and views their own queue position and service history | Tenant-scoped, self |
| Public queue viewer | Views a shop's public queue status and wait estimate without an account | No tenant identity |

## MVP scope (in scope)

- Multi-tenant tenant provisioning and suspension
- Shop owner registration tied to a tenant and membership
- User authentication (registration, login, JWT access and refresh tokens, logout, rotation)
- Role-based access control: platform administrator, shop owner, staff, customer
- Tenant-scoped shop management with operating hours
- Staff invitation and barber profile / availability management
- Service catalog: definitions, pricing, duration, active status
- Customer management with tenant-local uniqueness and search/pagination
- Core queue engine: check-in, state transitions, ordering and position, cancellation and requeue, duplicate active-entry prevention
- Barber assignment: eligibility rules, next-customer assignment, manual assignment, service start/completion, no-show handling
- Completed service history for customers
- Estimated waiting time calculation included in queue responses
- Authenticated SSE queue streams with reconnect and resynchronization
- Transactional outbox for queue events published to Redis
- Background notification jobs (SMTP email) for queue and staff-invitation events
- Daily queue statistics and barber performance analytics
- Audit logging for sensitive business and security operations
- Redis-backed rate limiting, CORS and security headers
- Password reset workflow with expiring single-use tokens
- Health monitoring (liveness, readiness, database and worker health)
- Prometheus application metrics
- OpenAPI contract at `api/openapi.yaml`

## MVP exclusions (out of scope for v1.0.0)

- SMS or push notification providers (email only)
- Recurring appointment / subscription billing
- Payment processing
- Multi-location shop chains beyond a single shop per tenant
- Advanced reporting exports (PDF/CSV)
- Social login / OAuth delegation (password-based auth only)
- Mobile or web client applications (API only)
- Client-side caching or offline support

## Tenant boundaries

- Every write and read is scoped to an authenticated tenant context.
- Tenant context is derived from the subject's membership, never from request parameters alone.
- Cross-tenant reads, writes, caches, jobs, events, and exports are denied by default.
- Staff may only operate within shops belonging to their tenant.
- Customers may only access their own records within their tenant.
- Platform administrators are the only actors permitted to act across tenants, and such actions are audit logged.
- Suspended tenants lose all access immediately; revoked membership loses access on the next authenticated request.
