CREATE TABLE IF NOT EXISTS supervisor_assignments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    user_id BIGINT NOT NULL,
    outlet_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT supervisor_assignments_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT supervisor_assignments_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT supervisor_assignments_tenant_outlet_key UNIQUE (tenant_id, outlet_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS supervisor_assignments_central_uidx
    ON supervisor_assignments (tenant_id) WHERE outlet_id IS NULL;

CREATE INDEX IF NOT EXISTS supervisor_assignments_user_idx ON supervisor_assignments (user_id);

CREATE INDEX IF NOT EXISTS supervisor_assignments_outlet_idx ON supervisor_assignments (outlet_id);
