CREATE TABLE IF NOT EXISTS role_permissions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    role VARCHAR(20) NOT NULL,
    permission_key VARCHAR(80) NOT NULL,
    allowed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT role_permissions_role_check CHECK (role IN ('staff', 'supervisor')),
    CONSTRAINT role_permissions_tenant_role_key_key UNIQUE (tenant_id, role, permission_key)
);

CREATE INDEX IF NOT EXISTS role_permissions_tenant_role_idx
    ON role_permissions (tenant_id, role) WHERE allowed;
