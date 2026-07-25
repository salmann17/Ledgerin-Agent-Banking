CREATE TABLE IF NOT EXISTS balance_adjustments (
    document_id BIGINT PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    funding_source_id BIGINT NOT NULL,
    kind VARCHAR(12) NOT NULL,
    amount BIGINT NOT NULL,
    admin_amount BIGINT NOT NULL DEFAULT 0,
    CONSTRAINT balance_adjustments_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_adjustments_funding_fk FOREIGN KEY (tenant_id, funding_source_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT balance_adjustments_kind_check CHECK (kind IN ('deposit', 'withdrawal')),
    CONSTRAINT balance_adjustments_amount_check CHECK (amount > 0),
    CONSTRAINT balance_adjustments_admin_check CHECK (admin_amount >= 0),
    CONSTRAINT balance_adjustments_deposit_admin_check
        CHECK (kind = 'withdrawal' OR admin_amount = 0)
);

CREATE INDEX IF NOT EXISTS balance_adjustments_funding_idx
    ON balance_adjustments (tenant_id, funding_source_id);

CREATE INDEX IF NOT EXISTS balance_adjustments_kind_idx ON balance_adjustments (tenant_id, kind);

CREATE INDEX IF NOT EXISTS balance_adjustments_funding_source_idx
    ON balance_adjustments (funding_source_id);
