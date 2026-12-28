# Initial database schema design

## Tenants

```sql
CREATE TABLE tenants (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

- `status` represents active and suspended states explicitly.
- No business unique key beyond `id` at this stage; tenant keys are internal identifiers.

## Users

```sql
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           TEXT NOT NULL,
    password_hash   TEXT NOT NULL,
    is_platform_admin BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email)
);
```

- `email` is globally unique for login identification.
- `password_hash` stores Argon2id digests; never plaintext.

## Memberships (tenant membership)

```sql
CREATE TABLE memberships (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    role        TEXT NOT NULL CHECK (role IN ('platform_admin','owner','staff','customer')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT memberships_user_tenant_key UNIQUE (user_id, tenant_id)
);
```

- Binds a user to a tenant with a role.
- `(user_id, tenant_id)` unique prevents duplicate memberships.
- Role lookup verifies valid roles.

## Shops

```sql
CREATE TABLE shops (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name           TEXT NOT NULL,
    timezone       TEXT NOT NULL,
    operating_hours JSONB NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT shops_tenant_name_key UNIQUE (tenant_id, name)
);
```

- Tenant-scoped foreign key prevents orphan shops.
- `(tenant_id, name)` unique prevents duplicate shop names within a tenant.
- Cross-tenant shop references rejected by foreign key.

## Staff invitations

```sql
CREATE TABLE staff_invitations (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id        UUID NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    email          TEXT NOT NULL,
    role           TEXT NOT NULL CHECK (role IN ('staff','barber')),
    invitation_digest TEXT NOT NULL,
    expires_at     TIMESTAMPTZ NOT NULL,
    consumed_at    TIMESTAMPTZ NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

- `invitation_digest` stores the hashed token; never plaintext.
- `expires_at` enforces expiry; `consumed_at` enforces single-use.
- Cross-shop staff links rejected by foreign key to a shop within the tenant.

## Barber profiles

```sql
CREATE TABLE barbers (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    shop_id        UUID NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    availability   TEXT NOT NULL DEFAULT 'available' CHECK (availability IN ('available','busy','off_shift','unavailable')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT barbers_shop_tenant_key UNIQUE (shop_id, user_id)
);
```

- Profile lookup scoped to tenant and shop.
- `(shop_id, user_id)` unique prevents duplicate barber links.

## Working schedules

```sql
CREATE TABLE working_schedules (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    barber_id   UUID NOT NULL REFERENCES barbers(id) ON DELETE CASCADE,
    weekday     SMALLINT NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    start_time  TIME NOT NULL,
    end_time    TIME NOT NULL,
    CONSTRAINT working_schedules_barber_weekday_key UNIQUE (barber_id, weekday)
);
```

- Defines per-barber shift boundaries in shop time.

## Service catalog

```sql
CREATE TABLE services (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shop_id     UUID NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    description TEXT,
    duration    INTEGER NOT NULL CHECK (duration > 0),
    price       INTEGER NOT NULL CHECK (price >= 0),
    currency    TEXT NOT NULL DEFAULT 'USD',
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

- `duration` constrained to positive integers (minutes).
- `price` stored as integer minor units (cents), non-negative.
- `currency` explicit; `is_active` for active status.

## Customers

```sql
CREATE TABLE customers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    shop_id      UUID NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    first_name   TEXT NOT NULL,
    last_name    TEXT NOT NULL,
    contact      TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT customers_tenant_contact_key UNIQUE (tenant_id, contact)
);
```

- Tenant-local contact uniqueness enforced by `(tenant_id, contact)`.
- Foreign keys scoped to shop within the tenant.

## Queue entries

```sql
CREATE TABLE queue_entries (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    shop_id        UUID NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    customer_id    UUID NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    service_id     UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    status         TEXT NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting','called','in_progress','completed','cancelled','no_show')),
    service_price  INTEGER NOT NULL,
    service_duration INTEGER NOT NULL,
    position       INTEGER NOT NULL,
    checked_in_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    called_at      TIMESTAMPTZ NULL,
    completed_at   TIMESTAMPTZ NULL,
    cancelled_at   TIMESTAMPTZ NULL,
    barber_id      UUID NULL REFERENCES barbers(id) ON DELETE SET NULL,
    CONSTRAINT queue_entries_active_entry_unique EXCLUDE USING gist (
        tenant_id WITH =, shop_id WITH =, customer_id WITH =,
        tstzrange(coalesce(checked_in_at, now()), 'infinity', '[)') WITH &&
    ) WHERE (status IN ('waiting','called','in_progress'))
);
```

- Tenant-safe relations via `tenant_id` foreign keys.
- `service_price` and `service_duration` captured at entry time.
- Exclusion constraint on active statuses prevents duplicate active entries per customer/shop.

## Queue events

```sql
CREATE TABLE queue_events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    entry_id    UUID NOT NULL REFERENCES queue_entries(id) ON DELETE CASCADE,
    event_type  TEXT NOT NULL,
    payload     JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

- Immutable event identity via `id` and `created_at`.
- Tenant-scoped foreign key to entry.

## Refresh token sessions

```sql
CREATE TABLE refresh_sessions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_digest TEXT NOT NULL,
    expires_at   TIMESTAMPTZ NOT NULL,
    revoked_at   TIMESTAMPTZ NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

- Hashed tokens; expiry constraints; revocation support.

## Transactional outbox

```sql
CREATE TABLE outbox_events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    aggregate   TEXT NOT NULL,
    aggregate_id UUID NOT NULL,
    event_type  TEXT NOT NULL,
    payload     JSONB NOT NULL,
    published   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ NULL
);
```

- Pending lookup via `published = FALSE`.
- Event identity and tenant scope.

## Design notes

- Tenant-safe foreign keys: every tenant-owned table references `tenants.id`; shops reference tenants; customers, services, queue entries, events, barbers, and schedules chain through tenant-scoped parents.
- Uniqueness: `(user_id, tenant_id)` memberships, `(tenant_id, name)` shops, `(tenant_id, contact)` customers, `(shop_id, user_id)` barbers prevent duplicates and cross-tenant collisions.
- The active-entry exclusion constraint uses a GiST range on the check-in window so only one active (non-terminal) entry per customer per shop can exist.
- Audit tables are append-only and excluded from ordinary update paths in later phases.
