CREATE TABLE IF NOT EXISTS transactions (
    document_id BIGINT PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    tx_type VARCHAR(24) NOT NULL,
    transfer_kind VARCHAR(20),
    source_funding_id BIGINT,
    destination_funding_id BIGINT,
    amount BIGINT NOT NULL DEFAULT 0,
    admin_in BIGINT NOT NULL DEFAULT 0,
    admin_out BIGINT NOT NULL DEFAULT 0,
    admin_counter BIGINT NOT NULL DEFAULT 0,
    admin_bank BIGINT NOT NULL DEFAULT 0,
    cost_price BIGINT NOT NULL DEFAULT 0,
    sell_price BIGINT NOT NULL DEFAULT 0,
    gross_profit BIGINT GENERATED ALWAYS AS (
        CASE tx_type
            WHEN 'cash_withdrawal' THEN admin_in + admin_out
            WHEN 'transfer' THEN admin_counter
            WHEN 'transfer_service' THEN admin_counter
            WHEN 'pulsa' THEN sell_price - cost_price
            WHEN 'agent_fee' THEN amount
            WHEN 'digital_payment' THEN sell_price - cost_price
            ELSE 0
        END
    ) STORED,
    CONSTRAINT transactions_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES ledger_documents (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT transactions_source_funding_fk FOREIGN KEY (tenant_id, source_funding_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT transactions_destination_funding_fk FOREIGN KEY (tenant_id, destination_funding_id)
        REFERENCES funding_sources (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT transactions_tx_type_check CHECK (tx_type IN (
        'cash_withdrawal', 'transfer', 'transfer_service', 'pulsa',
        'agent_fee', 'digital_payment', 'operational')),
    CONSTRAINT transactions_transfer_kind_check CHECK (transfer_kind IS NULL OR transfer_kind IN (
        'same_bank', 'interbank', 'ewallet', 'bpjs', 'pdam', 'va', 'internet', 'other')),
    CONSTRAINT transactions_amount_check CHECK (amount >= 0),
    CONSTRAINT transactions_admin_check CHECK (
        admin_in >= 0 AND admin_out >= 0 AND admin_counter >= 0 AND admin_bank >= 0),
    CONSTRAINT transactions_price_check CHECK (cost_price >= 0 AND sell_price >= 0),
    CONSTRAINT transactions_funding_presence_check CHECK (
        source_funding_id IS NOT NULL OR destination_funding_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS transactions_agg_idx
    ON transactions (document_id) INCLUDE (tx_type, amount, gross_profit, admin_bank);

CREATE INDEX IF NOT EXISTS transactions_tenant_type_idx ON transactions (tenant_id, tx_type);

CREATE INDEX IF NOT EXISTS transactions_source_funding_idx ON transactions (source_funding_id);

CREATE INDEX IF NOT EXISTS transactions_destination_funding_idx
    ON transactions (destination_funding_id);
