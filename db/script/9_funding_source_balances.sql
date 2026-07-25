CREATE TABLE IF NOT EXISTS funding_source_balances (
    funding_source_id BIGINT PRIMARY KEY REFERENCES funding_sources (id) ON DELETE RESTRICT,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT funding_source_balances_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS funding_source_balances_outlet_idx
    ON funding_source_balances (tenant_id, outlet_id);
