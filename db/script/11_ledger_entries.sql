CREATE TABLE IF NOT EXISTS ledger_entries (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    document_id BIGINT NOT NULL,
    outlet_id BIGINT NOT NULL,
    funding_source_id BIGINT NOT NULL,
    delta BIGINT NOT NULL,
    balance_before BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT ledger_entries_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_entries_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_entries_funding_source_fk FOREIGN KEY (tenant_id, funding_source_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT ledger_entries_balance_check CHECK (balance_after = balance_before + delta)
);

CREATE INDEX IF NOT EXISTS ledger_entries_source_seq_idx
    ON ledger_entries (tenant_id, funding_source_id, id DESC);

CREATE INDEX IF NOT EXISTS ledger_entries_source_time_idx
    ON ledger_entries (tenant_id, funding_source_id, occurred_at);

CREATE INDEX IF NOT EXISTS ledger_entries_document_idx
    ON ledger_entries (document_id) INCLUDE (funding_source_id, delta, balance_before, balance_after);

CREATE INDEX IF NOT EXISTS ledger_entries_outlet_time_idx
    ON ledger_entries (tenant_id, outlet_id, occurred_at);

CREATE INDEX IF NOT EXISTS ledger_entries_funding_source_idx
    ON ledger_entries (funding_source_id);
