CREATE TABLE IF NOT EXISTS users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants (id) ON DELETE RESTRICT,
    outlet_id BIGINT,
    email VARCHAR(255) NOT NULL,
    username VARCHAR(60) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(150) NOT NULL,
    first_name VARCHAR(80),
    last_name VARCHAR(80),
    whatsapp VARCHAR(25),
    role VARCHAR(20) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT users_outlet_fk FOREIGN KEY (tenant_id, outlet_id)
        REFERENCES outlets (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT users_role_check CHECK (role IN ('owner', 'supervisor', 'admin', 'staff')),
    CONSTRAINT users_outlet_scope_check CHECK (role IN ('owner', 'supervisor') OR outlet_id IS NOT NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_uidx
    ON users (lower(email)) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS users_tenant_username_uidx
    ON users (tenant_id, lower(username)) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS users_tenant_outlet_idx
    ON users (tenant_id, outlet_id) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS users_outlet_idx ON users (outlet_id);
