INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by, note)
SELECT
    fs.tenant_id,
    fs.outlet_id,
    'OPN-' || lpad(row_number() OVER (PARTITION BY fs.tenant_id ORDER BY fs.id)::text, 4, '0'),
    'opening_balance',
    fs.opening_balance_at,
    (SELECT u.id FROM users u WHERE u.tenant_id = fs.tenant_id AND u.role = 'owner' LIMIT 1),
    'Saldo awal ' || fs.name
FROM funding_sources fs;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), o AS (
    SELECT id, row_number() OVER (ORDER BY id) AS rn
    FROM outlets WHERE tenant_id = (SELECT id FROM t)
), u AS (
    SELECT
        us.id,
        us.outlet_id,
        row_number() OVER (PARTITION BY us.outlet_id ORDER BY us.id) AS rn,
        count(*) OVER (PARTITION BY us.outlet_id) AS total
    FROM users us
    WHERE us.tenant_id = (SELECT id FROM t) AND us.outlet_id IS NOT NULL AND us.is_active
), grid AS (
    SELECT
        gs.n,
        (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '39 days')
            + (((gs.n - 1) / 210) * INTERVAL '1 day')
            + INTERVAL '7 hours'
            + (((gs.n - 1) % 210) * INTERVAL '240 seconds') AS ts
    FROM generate_series(1, 8400) AS gs(n)
), g AS (
    SELECT row_number() OVER (ORDER BY grid.ts, grid.n) AS n, grid.ts
    FROM grid
    WHERE grid.ts <= now()
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by)
SELECT
    (SELECT id FROM t),
    o.id,
    'TRX-' || lpad(g.n::text, 6, '0'),
    'transaction',
    g.ts,
    u.id
FROM g
JOIN o ON o.rn = (g.n % 3) + 1
JOIN u ON u.outlet_id = o.id AND u.rn = ((g.n / 3)::int % u.total) + 1;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Berkah Digital'
), o AS (
    SELECT id FROM outlets WHERE tenant_id = (SELECT id FROM t) LIMIT 1
), u AS (
    SELECT id FROM users
    WHERE tenant_id = (SELECT id FROM t) AND email = 'joko@berkahdigital.id'
), grid AS (
    SELECT
        gs.n,
        (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '39 days')
            + (((gs.n - 1) / 6) * INTERVAL '1 day')
            + INTERVAL '8 hours'
            + (((gs.n - 1) % 6) * INTERVAL '8400 seconds') AS ts
    FROM generate_series(1, 240) AS gs(n)
), g AS (
    SELECT row_number() OVER (ORDER BY grid.ts, grid.n) AS n, grid.ts
    FROM grid
    WHERE grid.ts <= now()
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by)
SELECT
    (SELECT id FROM t),
    (SELECT id FROM o),
    'TRX-' || lpad(g.n::text, 6, '0'),
    'transaction',
    g.ts,
    (SELECT id FROM u)
FROM g;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), o AS (
    SELECT id, name, row_number() OVER (ORDER BY id) AS rn
    FROM outlets WHERE tenant_id = (SELECT id FROM t)
), owner_user AS (
    SELECT id FROM users WHERE tenant_id = (SELECT id FROM t) AND role = 'owner'
)
INSERT INTO ledger_documents (
    tenant_id, outlet_id, counterpart_outlet_id, doc_no, doc_type, occurred_at, created_by, note
)
SELECT
    (SELECT id FROM t),
    src.id,
    dst.id,
    'PDS-' || lpad(v.seq::text, 4, '0'),
    'balance_transfer',
    ((date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '44 days') + INTERVAL '7 days 22 hours') + (v.seq * INTERVAL '30 hours'),
    (SELECT id FROM owner_user),
    v.note
FROM (VALUES
    (1,  1, NULL, 'Isi ulang saldo bank dari laci cash'),
    (2,  1, NULL, 'Isi ulang saldo bank dari laci cash'),
    (3,  2, NULL, 'Isi ulang saldo bank dari laci cash'),
    (4,  1, 2,    'Dropping saldo antar cabang'),
    (5,  3, NULL, 'Isi ulang saldo bank dari laci cash'),
    (6,  2, NULL, 'Isi ulang saldo bank dari laci cash'),
    (7,  1, 3,    'Dropping saldo antar cabang'),
    (8,  2, NULL, 'Isi ulang saldo bank dari laci cash'),
    (9,  3, NULL, 'Isi ulang saldo bank dari laci cash'),
    (10, 2, 1,    'Dropping saldo antar cabang'),
    (11, 1, NULL, 'Isi ulang saldo bank dari laci cash'),
    (12, 3, 1,    'Dropping saldo antar cabang')
) AS v(seq, from_rn, to_rn, note)
JOIN o src ON src.rn = v.from_rn
LEFT JOIN o dst ON dst.rn = v.to_rn;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), o AS (
    SELECT id, row_number() OVER (ORDER BY id) AS rn
    FROM outlets WHERE tenant_id = (SELECT id FROM t)
), u AS (
    SELECT
        us.id,
        us.outlet_id,
        row_number() OVER (PARTITION BY us.outlet_id ORDER BY us.id) AS rn,
        count(*) OVER (PARTITION BY us.outlet_id) AS total
    FROM users us
    WHERE us.tenant_id = (SELECT id FROM t) AND us.outlet_id IS NOT NULL AND us.is_active
), g AS (
    SELECT generate_series(1, 15) AS n
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by)
SELECT
    (SELECT id FROM t),
    o.id,
    'ADJ-' || lpad(g.n::text, 4, '0'),
    'balance_adjustment',
    ((date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '44 days') + INTERVAL '12 days 19 hours') + (g.n * INTERVAL '2 days'),
    u.id
FROM g
JOIN o ON o.rn = (g.n % 3) + 1
JOIN u ON u.outlet_id = o.id AND u.rn = ((g.n / 3)::int % u.total) + 1;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), o AS (
    SELECT id, row_number() OVER (ORDER BY id) AS rn
    FROM outlets WHERE tenant_id = (SELECT id FROM t)
), u AS (
    SELECT
        us.id,
        us.outlet_id,
        row_number() OVER (PARTITION BY us.outlet_id ORDER BY us.id) AS rn,
        count(*) OVER (PARTITION BY us.outlet_id) AS total
    FROM users us
    WHERE us.tenant_id = (SELECT id FROM t) AND us.outlet_id IS NOT NULL AND us.is_active
), g AS (
    SELECT generate_series(1, 8) AS n
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by)
SELECT
    (SELECT id FROM t),
    o.id,
    'HTG-' || lpad(g.n::text, 4, '0'),
    'debt',
    ((date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '44 days') + INTERVAL '14 days 12 hours 30 minutes') + (g.n * INTERVAL '3 days'),
    u.id
FROM g
JOIN o ON o.rn = (g.n % 3) + 1
JOIN u ON u.outlet_id = o.id AND u.rn = ((g.n / 3)::int % u.total) + 1;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), o AS (
    SELECT id, row_number() OVER (ORDER BY id) AS rn
    FROM outlets WHERE tenant_id = (SELECT id FROM t)
), u AS (
    SELECT
        us.id,
        us.outlet_id,
        row_number() OVER (PARTITION BY us.outlet_id ORDER BY us.id) AS rn,
        count(*) OVER (PARTITION BY us.outlet_id) AS total
    FROM users us
    WHERE us.tenant_id = (SELECT id FROM t) AND us.outlet_id IS NOT NULL AND us.is_active
), g AS (
    SELECT generate_series(1, 4) AS n
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by)
SELECT
    (SELECT id FROM t),
    o.id,
    'HTB-' || lpad(g.n::text, 4, '0'),
    'debt_payment',
    ((date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '44 days') + INTERVAL '32 days 19 hours') + (g.n * INTERVAL '2 days'),
    u.id
FROM g
JOIN o ON o.rn = (g.n % 3) + 1
JOIN u ON u.outlet_id = o.id AND u.rn = ((g.n / 3)::int % u.total) + 1;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), o AS (
    SELECT id, row_number() OVER (ORDER BY id) AS rn
    FROM outlets WHERE tenant_id = (SELECT id FROM t)
), u AS (
    SELECT
        us.id,
        us.outlet_id,
        row_number() OVER (PARTITION BY us.outlet_id ORDER BY us.id) AS rn,
        count(*) OVER (PARTITION BY us.outlet_id) AS total
    FROM users us
    WHERE us.tenant_id = (SELECT id FROM t) AND us.outlet_id IS NOT NULL AND us.is_active
), g AS (
    SELECT generate_series(1, 20) AS n
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by)
SELECT
    (SELECT id FROM t),
    o.id,
    'EXP-' || lpad(g.n::text, 4, '0'),
    'expense',
    ((date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '44 days') + INTERVAL '10 days 1 hour') + (g.n * INTERVAL '36 hours'),
    u.id
FROM g
JOIN o ON o.rn = (g.n % 3) + 1
JOIN u ON u.outlet_id = o.id AND u.rn = ((g.n / 3)::int % u.total) + 1;

WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), staff_list AS (
    SELECT
        us.id,
        us.outlet_id,
        row_number() OVER (ORDER BY us.id) AS rn
    FROM users us
    WHERE us.tenant_id = (SELECT id FROM t)
      AND us.role IN ('admin', 'staff')
      AND us.is_active
), owner_user AS (
    SELECT id FROM users WHERE tenant_id = (SELECT id FROM t) AND role = 'owner'
), pay AS (
    SELECT CASE
        WHEN date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') + INTERVAL '4 days 10 hours'
             <= (now() AT TIME ZONE 'Asia/Jakarta')
        THEN date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') + INTERVAL '4 days 10 hours'
        ELSE date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month' + INTERVAL '4 days 10 hours'
    END AS paid_local
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by, note)
SELECT
    (SELECT id FROM t),
    s.outlet_id,
    'GAJ-' || lpad(s.rn::text, 4, '0'),
    'payroll',
    pay.paid_local AT TIME ZONE 'Asia/Jakarta',
    (SELECT id FROM owner_user),
    'Penggajian periode ' || to_char(date_trunc('month', pay.paid_local) - INTERVAL '1 month', 'YYYY-MM')
FROM staff_list s
CROSS JOIN pay;

WITH target AS (
    SELECT fs.id, fs.tenant_id, fs.outlet_id, fs.name
    FROM funding_sources fs
    WHERE fs.kind IN ('pulsa_server', 'ewallet')
), owner_user AS (
    SELECT DISTINCT ON (tenant_id) tenant_id, id
    FROM users WHERE role = 'owner'
    ORDER BY tenant_id, id
), g AS (
    SELECT generate_series(0, 19) AS k
)
INSERT INTO ledger_documents (tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by, note)
SELECT
    target.tenant_id,
    target.outlet_id,
    'TOP-' || lpad((row_number() OVER (
        PARTITION BY target.tenant_id ORDER BY g.k, target.outlet_id, target.id
    ))::text, 4, '0'),
    'balance_transfer',
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '39 days')
        + (g.k * INTERVAL '2 days') + INTERVAL '8 hours',
    owner_user.id,
    'Top up ' || target.name
FROM target
CROSS JOIN g
JOIN owner_user ON owner_user.tenant_id = target.tenant_id;
