CREATE TABLE IF NOT EXISTS payrolls (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    period_year SMALLINT NOT NULL,
    period_month SMALLINT NOT NULL,
    base_salary BIGINT NOT NULL DEFAULT 0,
    allowance BIGINT NOT NULL DEFAULT 0,
    deduction BIGINT NOT NULL DEFAULT 0,
    total_salary BIGINT GENERATED ALWAYS AS (base_salary + allowance - deduction) STORED,
    status VARCHAR(10) NOT NULL DEFAULT 'pending',
    paid_at TIMESTAMPTZ,
    record_as_expense BOOLEAN NOT NULL DEFAULT TRUE,
    funding_source_id BIGINT,
    document_id BIGINT,
    note TEXT,
    created_by BIGINT,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT payrolls_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT payrolls_document_key UNIQUE (document_id),
    CONSTRAINT payrolls_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT payrolls_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT payrolls_funding_fk FOREIGN KEY (tenant_id, funding_source_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT payrolls_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT payrolls_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT payrolls_period_year_check CHECK (period_year BETWEEN 2000 AND 2200),
    CONSTRAINT payrolls_period_month_check CHECK (period_month BETWEEN 1 AND 12),
    CONSTRAINT payrolls_amount_check CHECK (base_salary >= 0 AND allowance >= 0 AND deduction >= 0),
    CONSTRAINT payrolls_status_check CHECK (status IN ('pending', 'paid')),
    CONSTRAINT payrolls_paid_state_check CHECK ((status = 'paid') = (paid_at IS NOT NULL)),
    CONSTRAINT payrolls_expense_source_check
        CHECK (status = 'pending' OR record_as_expense = FALSE OR funding_source_id IS NOT NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS payrolls_user_period_uidx
    ON payrolls (tenant_id, user_id, period_year, period_month) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS payrolls_outlet_period_idx
    ON payrolls (tenant_id, outlet_id, period_year, period_month) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS payrolls_tenant_period_status_idx
    ON payrolls (tenant_id, period_year, period_month, status) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS payrolls_user_idx ON payrolls (user_id);

CREATE INDEX IF NOT EXISTS payrolls_outlet_idx ON payrolls (outlet_id);

CREATE INDEX IF NOT EXISTS payrolls_funding_idx ON payrolls (funding_source_id);

CREATE INDEX IF NOT EXISTS payrolls_created_by_idx ON payrolls (created_by);
