CREATE TABLE IF NOT EXISTS tenants (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    owner_name VARCHAR(150) NOT NULL,
    supervisor_mode VARCHAR(20) NOT NULL DEFAULT 'central',
    timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta',
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT tenants_supervisor_mode_check CHECK (supervisor_mode IN ('central', 'per_outlet')),
    CONSTRAINT tenants_status_check CHECK (status IN ('active', 'suspended'))
);
