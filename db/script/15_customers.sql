CREATE TABLE IF NOT EXISTS customers (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    name VARCHAR(150) NOT NULL,
    whatsapp VARCHAR(25),
    address TEXT,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT customers_tenant_id_id_key UNIQUE (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS customers_tenant_name_idx
    ON customers (tenant_id, lower(name)) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS customers_tenant_whatsapp_idx
    ON customers (tenant_id, whatsapp) WHERE deleted_at IS NULL;
