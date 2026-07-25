CREATE TABLE IF NOT EXISTS funding_sources (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    kind VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    opening_balance BIGINT NOT NULL DEFAULT 0,
    opening_balance_at TIMESTAMPTZ,
    sort_order INTEGER NOT NULL DEFAULT 0,
    note TEXT,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT funding_sources_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT funding_sources_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT funding_sources_kind_check
        CHECK (kind IN ('cash_drawer', 'bank', 'ewallet', 'pulsa_server', 'other')),
    CONSTRAINT funding_sources_opening_balance_check CHECK (opening_balance >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS funding_sources_outlet_name_uidx
    ON funding_sources (tenant_id, outlet_id, lower(name)) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS funding_sources_outlet_order_idx
    ON funding_sources (tenant_id, outlet_id, sort_order) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS funding_sources_outlet_idx ON funding_sources (outlet_id);

CREATE INDEX IF NOT EXISTS funding_sources_kind_idx
    ON funding_sources (tenant_id, outlet_id, kind) WHERE deleted_at IS NULL;
