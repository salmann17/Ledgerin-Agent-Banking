CREATE TABLE IF NOT EXISTS expenses (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    source VARCHAR(10) NOT NULL DEFAULT 'manual',
    document_id BIGINT,
    funding_source_id BIGINT,
    debt_id BIGINT,
    payroll_id BIGINT,
    expense_date DATE NOT NULL,
    amount BIGINT NOT NULL,
    note TEXT,
    status VARCHAR(10) NOT NULL DEFAULT 'posted',
    voided_at TIMESTAMPTZ,
    created_by BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT expenses_document_key UNIQUE (document_id),
    CONSTRAINT expenses_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT expenses_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT expenses_funding_fk FOREIGN KEY (tenant_id, funding_source_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT expenses_debt_fk FOREIGN KEY (tenant_id, debt_id)
        REFERENCES debts (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT expenses_payroll_fk FOREIGN KEY (tenant_id, payroll_id)
        REFERENCES payrolls (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT expenses_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT expenses_amount_check CHECK (amount > 0),
    CONSTRAINT expenses_source_check CHECK (source IN ('manual', 'debt', 'payroll')),
    CONSTRAINT expenses_status_check CHECK (status IN ('posted', 'void')),
    CONSTRAINT expenses_void_state_check CHECK ((status = 'void') = (voided_at IS NOT NULL)),
    CONSTRAINT expenses_manual_shape_check CHECK (
        source <> 'manual' OR (document_id IS NOT NULL AND funding_source_id IS NOT NULL
            AND debt_id IS NULL AND payroll_id IS NULL)),
    CONSTRAINT expenses_debt_shape_check CHECK (
        source <> 'debt' OR (document_id IS NULL AND funding_source_id IS NULL
            AND debt_id IS NOT NULL AND payroll_id IS NULL)),
    CONSTRAINT expenses_payroll_shape_check CHECK (
        source <> 'payroll' OR (document_id IS NULL AND funding_source_id IS NULL
            AND payroll_id IS NOT NULL AND debt_id IS NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS expenses_debt_uidx
    ON expenses (debt_id) WHERE debt_id IS NOT NULL AND status = 'posted';

CREATE UNIQUE INDEX IF NOT EXISTS expenses_payroll_uidx
    ON expenses (payroll_id) WHERE payroll_id IS NOT NULL AND status = 'posted';

CREATE INDEX IF NOT EXISTS expenses_outlet_date_idx
    ON expenses (tenant_id, outlet_id, expense_date DESC) WHERE status = 'posted';

CREATE INDEX IF NOT EXISTS expenses_tenant_date_idx
    ON expenses (tenant_id, expense_date DESC) WHERE status = 'posted';

CREATE INDEX IF NOT EXISTS expenses_tenant_source_idx ON expenses (tenant_id, source);

CREATE INDEX IF NOT EXISTS expenses_outlet_idx ON expenses (outlet_id);

CREATE INDEX IF NOT EXISTS expenses_funding_idx ON expenses (funding_source_id);

CREATE INDEX IF NOT EXISTS expenses_created_by_idx ON expenses (created_by);
