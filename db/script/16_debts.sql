CREATE TABLE IF NOT EXISTS debts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    customer_id BIGINT NOT NULL,
    document_id BIGINT NOT NULL,
    funding_source_id BIGINT NOT NULL,
    borrowed_at TIMESTAMPTZ NOT NULL,
    amount BIGINT NOT NULL,
    description TEXT,
    record_as_expense BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(10) NOT NULL DEFAULT 'unpaid',
    paid_at TIMESTAMPTZ,
    created_by BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT debts_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT debts_document_key UNIQUE (document_id),
    CONSTRAINT debts_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debts_customer_fk FOREIGN KEY (tenant_id, customer_id)
        REFERENCES customers (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debts_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debts_funding_fk FOREIGN KEY (tenant_id, funding_source_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debts_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT debts_amount_check CHECK (amount > 0),
    CONSTRAINT debts_status_check CHECK (status IN ('unpaid', 'paid')),
    CONSTRAINT debts_paid_state_check CHECK ((status = 'paid') = (paid_at IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS debts_outlet_status_idx
    ON debts (tenant_id, outlet_id, status, borrowed_at DESC);

CREATE INDEX IF NOT EXISTS debts_tenant_status_idx ON debts (tenant_id, status, borrowed_at DESC);

CREATE INDEX IF NOT EXISTS debts_customer_idx ON debts (customer_id);

CREATE INDEX IF NOT EXISTS debts_funding_idx ON debts (funding_source_id);

CREATE INDEX IF NOT EXISTS debts_outlet_idx ON debts (outlet_id);

CREATE INDEX IF NOT EXISTS debts_created_by_idx ON debts (created_by);
