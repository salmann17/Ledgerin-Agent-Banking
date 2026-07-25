CREATE TABLE IF NOT EXISTS bank_accounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    bank_name VARCHAR(80) NOT NULL,
    account_holder VARCHAR(150) NOT NULL,
    account_number VARCHAR(40) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT bank_accounts_tenant_bank_number_key UNIQUE (tenant_id, bank_name, account_number)
);

CREATE INDEX IF NOT EXISTS bank_accounts_tenant_idx ON bank_accounts (tenant_id);

CREATE INDEX IF NOT EXISTS bank_accounts_search_idx
    ON bank_accounts (tenant_id, lower(bank_name), account_number);
