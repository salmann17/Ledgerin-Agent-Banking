CREATE TABLE IF NOT EXISTS ledger_documents (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    counterpart_outlet_id BIGINT,
    doc_no VARCHAR(32) NOT NULL,
    doc_type VARCHAR(24) NOT NULL,
    status VARCHAR(10) NOT NULL DEFAULT 'posted',
    occurred_at TIMESTAMPTZ NOT NULL,
    created_by BIGINT,
    void_of_document_id BIGINT,
    replaces_document_id BIGINT,
    voided_at TIMESTAMPTZ,
    voided_by BIGINT,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT ledger_documents_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT ledger_documents_tenant_doc_no_key UNIQUE (tenant_id, doc_no),
    CONSTRAINT ledger_documents_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_documents_counterpart_outlet_fk FOREIGN KEY (tenant_id, counterpart_outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_documents_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_documents_voided_by_fk FOREIGN KEY (tenant_id, voided_by)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_documents_void_of_fk FOREIGN KEY (tenant_id, void_of_document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_documents_replaces_fk FOREIGN KEY (tenant_id, replaces_document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_documents_doc_type_check CHECK (doc_type IN (
        'opening_balance', 'transaction', 'balance_transfer', 'balance_adjustment',
        'debt', 'debt_payment', 'expense', 'payroll')),
    CONSTRAINT ledger_documents_status_check CHECK (status IN ('posted', 'void')),
    CONSTRAINT ledger_documents_void_state_check
        CHECK ((status = 'void') = (voided_at IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS ledger_documents_outlet_time_idx
    ON ledger_documents (tenant_id, outlet_id, occurred_at DESC, id DESC)
    WHERE status = 'posted';

CREATE INDEX IF NOT EXISTS ledger_documents_outlet_type_time_idx
    ON ledger_documents (tenant_id, outlet_id, doc_type, occurred_at DESC)
    WHERE status = 'posted';

CREATE INDEX IF NOT EXISTS ledger_documents_creator_time_idx
    ON ledger_documents (tenant_id, created_by, occurred_at DESC)
    WHERE status = 'posted';

CREATE INDEX IF NOT EXISTS ledger_documents_counterpart_time_idx
    ON ledger_documents (tenant_id, counterpart_outlet_id, occurred_at DESC)
    WHERE counterpart_outlet_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS ledger_documents_type_time_idx
    ON ledger_documents (tenant_id, doc_type, occurred_at DESC)
    WHERE status = 'posted';

CREATE INDEX IF NOT EXISTS ledger_documents_void_of_idx ON ledger_documents (void_of_document_id);

CREATE INDEX IF NOT EXISTS ledger_documents_replaces_idx ON ledger_documents (replaces_document_id);

CREATE INDEX IF NOT EXISTS ledger_documents_created_by_idx ON ledger_documents (created_by);

CREATE INDEX IF NOT EXISTS ledger_documents_outlet_idx ON ledger_documents (outlet_id);

CREATE INDEX IF NOT EXISTS ledger_documents_counterpart_outlet_idx
    ON ledger_documents (counterpart_outlet_id);

CREATE INDEX IF NOT EXISTS ledger_documents_voided_by_idx ON ledger_documents (voided_by);
