CREATE TABLE IF NOT EXISTS receipts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    receipt_no VARCHAR(32) NOT NULL,
    sender_bank_name VARCHAR(80),
    sender_account_holder VARCHAR(150),
    sender_account_number VARCHAR(40),
    receiver_bank_name VARCHAR(80) NOT NULL,
    receiver_account_holder VARCHAR(150) NOT NULL,
    receiver_account_number VARCHAR(40) NOT NULL,
    transferred_at TIMESTAMPTZ NOT NULL,
    amount BIGINT NOT NULL,
    admin_bank BIGINT NOT NULL DEFAULT 0,
    admin_counter BIGINT NOT NULL DEFAULT 0,
    total_paid BIGINT GENERATED ALWAYS AS (amount + admin_bank + admin_counter) STORED,
    footer_text TEXT,
    document_id BIGINT,
    created_by BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT receipts_tenant_no_key UNIQUE (tenant_id, receipt_no),
    CONSTRAINT receipts_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT receipts_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT receipts_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT receipts_amount_check CHECK (amount > 0),
    CONSTRAINT receipts_admin_check CHECK (admin_bank >= 0 AND admin_counter >= 0)
);

CREATE INDEX IF NOT EXISTS receipts_outlet_time_idx
    ON receipts (tenant_id, outlet_id, created_at DESC);

CREATE INDEX IF NOT EXISTS receipts_document_idx ON receipts (document_id);

CREATE INDEX IF NOT EXISTS receipts_outlet_idx ON receipts (outlet_id);

CREATE INDEX IF NOT EXISTS receipts_created_by_idx ON receipts (created_by);
