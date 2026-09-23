WITH t AS (
    SELECT id FROM tenants WHERE name = 'Agen Jaya Makmur'
), staff_list AS (
    SELECT
        us.id, us.outlet_id, us.tenant_id,
        row_number() OVER (ORDER BY us.id) AS rn
    FROM users us
    WHERE us.tenant_id = (SELECT id FROM t)
      AND us.role IN ('admin', 'staff')
      AND us.is_active
), cash AS (
    SELECT id, outlet_id FROM funding_sources WHERE kind = 'cash_drawer'
), owner_user AS (
    SELECT id FROM users WHERE tenant_id = (SELECT id FROM t) AND role = 'owner'
), paid_doc AS (
    SELECT id, occurred_at, substring(doc_no FROM 5)::int AS n
    FROM ledger_documents
    WHERE doc_type = 'payroll' AND tenant_id = (SELECT id FROM t)
)
INSERT INTO payrolls (
    tenant_id, outlet_id, user_id, period_year, period_month,
    base_salary, allowance, deduction, status, paid_at,
    record_as_expense, funding_source_id, document_id, note, created_by
)
SELECT
    s.tenant_id, s.outlet_id, s.id,
    EXTRACT(YEAR FROM date_trunc('month', pd.occurred_at AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month')::int,
    EXTRACT(MONTH FROM date_trunc('month', pd.occurred_at AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month')::int,
    2500000 + s.rn * 100000,
    300000,
    (s.rn % 3) * 50000,
    'paid',
    pd.occurred_at,
    TRUE,
    cash.id,
    pd.id,
    'Gaji ' || to_char(date_trunc('month', pd.occurred_at AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month', 'MM-YYYY'),
    (SELECT id FROM owner_user)
FROM staff_list s
JOIN cash ON cash.outlet_id = s.outlet_id
JOIN paid_doc pd ON pd.n = s.rn
UNION ALL
SELECT
    s.tenant_id, s.outlet_id, s.id,
    EXTRACT(YEAR FROM now() AT TIME ZONE 'Asia/Jakarta')::int,
    EXTRACT(MONTH FROM now() AT TIME ZONE 'Asia/Jakarta')::int,
    2500000 + s.rn * 100000,
    300000,
    (s.rn % 3) * 50000,
    'pending',
    NULL,
    TRUE,
    NULL,
    NULL,
    'Gaji ' || to_char(now() AT TIME ZONE 'Asia/Jakarta', 'MM-YYYY'),
    (SELECT id FROM owner_user)
FROM staff_list s;
