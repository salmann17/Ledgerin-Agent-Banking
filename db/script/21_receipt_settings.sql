CREATE TABLE IF NOT EXISTS receipt_settings (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT NOT NULL,
    store_name VARCHAR(150),
    address TEXT,
    footer_text TEXT,
    logo_path VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT receipt_settings_outlet_key UNIQUE (outlet_id),
    CONSTRAINT receipt_settings_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS receipt_settings_tenant_idx ON receipt_settings (tenant_id);
