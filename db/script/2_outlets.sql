CREATE TABLE IF NOT EXISTS outlets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    name VARCHAR(150) NOT NULL,
    address TEXT,
    is_24h BOOLEAN NOT NULL DEFAULT FALSE,
    auto_admin_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT outlets_tenant_id_id_key UNIQUE (tenant_id, id)
);

CREATE UNIQUE INDEX IF NOT EXISTS outlets_tenant_name_uidx
    ON outlets (tenant_id, lower(name)) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS outlets_tenant_active_idx
    ON outlets (tenant_id) WHERE deleted_at IS NULL;
