-- Memberships table (binds a user to a tenant with a role).
-- (user_id, tenant_id) is unique to prevent duplicate memberships.
-- role is CHECK-constrained to valid roles.
CREATE TABLE memberships (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    role        TEXT NOT NULL CHECK (role IN ('platform_admin','owner','staff','customer')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT memberships_user_tenant_key UNIQUE (user_id, tenant_id)
);
