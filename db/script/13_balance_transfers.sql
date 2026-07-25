CREATE TABLE IF NOT EXISTS balance_transfers (
    document_id BIGINT PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    from_outlet_id BIGINT NOT NULL,
    to_outlet_id BIGINT NOT NULL,
    from_funding_id BIGINT NOT NULL,
    to_funding_id BIGINT NOT NULL,
    moved_by_user_id BIGINT,
    amount BIGINT NOT NULL,
    admin_amount BIGINT NOT NULL DEFAULT 0,
    operational_borne_by VARCHAR(10) NOT NULL DEFAULT 'none',
    is_cross_outlet BOOLEAN GENERATED ALWAYS AS (from_outlet_id <> to_outlet_id) STORED,
    CONSTRAINT balance_transfers_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_transfers_from_outlet_fk FOREIGN KEY (tenant_id, from_outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_transfers_to_outlet_fk FOREIGN KEY (tenant_id, to_outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_transfers_from_funding_fk FOREIGN KEY (tenant_id, from_funding_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_transfers_to_funding_fk FOREIGN KEY (tenant_id, to_funding_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_transfers_moved_by_fk FOREIGN KEY (tenant_id, moved_by_user_id)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_transfers_amount_check CHECK (amount > 0),
    CONSTRAINT balance_transfers_admin_check CHECK (admin_amount >= 0),
    CONSTRAINT balance_transfers_borne_by_check
        CHECK (operational_borne_by IN ('sender', 'receiver', 'none')),
    CONSTRAINT balance_transfers_no_charge_check
        CHECK (operational_borne_by <> 'none' OR admin_amount = 0),
    CONSTRAINT balance_transfers_distinct_funding_check CHECK (from_funding_id <> to_funding_id)
);

CREATE INDEX IF NOT EXISTS balance_transfers_from_outlet_idx
    ON balance_transfers (tenant_id, from_outlet_id);

CREATE INDEX IF NOT EXISTS balance_transfers_to_outlet_idx
    ON balance_transfers (tenant_id, to_outlet_id);

CREATE INDEX IF NOT EXISTS balance_transfers_cross_idx
    ON balance_transfers (tenant_id) WHERE is_cross_outlet;

CREATE INDEX IF NOT EXISTS balance_transfers_from_funding_idx
    ON balance_transfers (from_funding_id);

CREATE INDEX IF NOT EXISTS balance_transfers_to_funding_idx ON balance_transfers (to_funding_id);

CREATE INDEX IF NOT EXISTS balance_transfers_moved_by_idx ON balance_transfers (moved_by_user_id);
