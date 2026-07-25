CREATE TABLE IF NOT EXISTS debt_payments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    debt_id BIGINT NOT NULL,
    document_id BIGINT NOT NULL,
    funding_source_id BIGINT NOT NULL,
    amount BIGINT NOT NULL,
    paid_at TIMESTAMPTZ NOT NULL,
    created_by BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT debt_payments_document_key UNIQUE (document_id),
    CONSTRAINT debt_payments_debt_fk FOREIGN KEY (tenant_id, debt_id)
        REFERENCES debts (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debt_payments_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debt_payments_funding_fk FOREIGN KEY (tenant_id, funding_source_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debt_payments_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debt_payments_amount_check CHECK (amount > 0)
);

CREATE INDEX IF NOT EXISTS debt_payments_debt_idx ON debt_payments (debt_id);

CREATE INDEX IF NOT EXISTS debt_payments_tenant_time_idx ON debt_payments (tenant_id, paid_at DESC);

CREATE INDEX IF NOT EXISTS debt_payments_funding_idx ON debt_payments (funding_source_id);

CREATE INDEX IF NOT EXISTS debt_payments_created_by_idx ON debt_payments (created_by);
