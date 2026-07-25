CREATE TABLE IF NOT EXISTS auto_admin_rules (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    tx_type VARCHAR(20) NOT NULL,
    transfer_kind VARCHAR(20),
    amount_from BIGINT NOT NULL,
    amount_to BIGINT NOT NULL,
    admin_amount BIGINT NOT NULL,
    admin_type VARCHAR(10) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT auto_admin_rules_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT auto_admin_rules_tx_type_check CHECK (tx_type IN ('cash_withdrawal', 'transfer')),
    CONSTRAINT auto_admin_rules_transfer_kind_check
        CHECK (transfer_kind IS NULL OR transfer_kind IN ('same_bank', 'interbank', 'ewallet')),
    CONSTRAINT auto_admin_rules_kind_presence_check CHECK (
        (tx_type = 'transfer' AND transfer_kind IS NOT NULL)
        OR (tx_type = 'cash_withdrawal' AND transfer_kind IS NULL)),
    CONSTRAINT auto_admin_rules_admin_type_check CHECK (admin_type IN ('in', 'out')),
    CONSTRAINT auto_admin_rules_range_check CHECK (amount_from >= 0 AND amount_to >= amount_from),
    CONSTRAINT auto_admin_rules_admin_amount_check CHECK (admin_amount >= 0)
);

CREATE INDEX IF NOT EXISTS auto_admin_rules_outlet_type_idx
    ON auto_admin_rules (tenant_id, outlet_id, tx_type) WHERE is_active;

CREATE INDEX IF NOT EXISTS auto_admin_rules_outlet_idx ON auto_admin_rules (outlet_id);
