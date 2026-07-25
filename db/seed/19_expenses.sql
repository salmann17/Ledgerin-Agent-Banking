WITH doc AS (
    SELECT
        d.id, d.tenant_id, d.outlet_id, d.occurred_at, d.created_by,
        substring(d.doc_no FROM 5)::int AS n
    FROM ledger_documents d
    WHERE d.doc_type = 'expense'
), cash AS (
    SELECT id, outlet_id FROM funding_sources WHERE kind = 'cash_drawer'
), labels AS (
    SELECT * FROM (VALUES
        (0, 'Listrik & air loket'),
        (1, 'Bensin operasional'),
        (2, 'ATK & kertas struk'),
        (3, 'Konsumsi pegawai'),
        (4, 'Servis printer thermal'),
        (5, 'Pulsa & internet loket'),
        (6, 'Kebersihan & keamanan')
    ) AS l(idx, label)
)
INSERT INTO expenses (
    tenant_id, outlet_id, source, document_id, funding_source_id,
    expense_date, amount, note, status, created_by
)
SELECT
    doc.tenant_id,
    doc.outlet_id,
    'manual',
    doc.id,
    cash.id,
    (doc.occurred_at AT TIME ZONE 'Asia/Jakarta')::date,
    50000 + (doc.n % 10) * 25000,
    labels.label,
    'posted',
    doc.created_by
FROM doc
JOIN cash ON cash.outlet_id = doc.outlet_id
JOIN labels ON labels.idx = doc.n % 7;

INSERT INTO expenses (
    tenant_id, outlet_id, source, debt_id,
    expense_date, amount, note, status, voided_at, created_by
)
SELECT
    d.tenant_id,
    d.outlet_id,
    'debt',
    d.id,
    (d.borrowed_at AT TIME ZONE 'Asia/Jakarta')::date,
    d.amount,
    'Hutang pelanggan dicatat sebagai pengeluaran',
    CASE WHEN d.status = 'paid' THEN 'void' ELSE 'posted' END,
    CASE WHEN d.status = 'paid' THEN d.paid_at ELSE NULL END,
    d.created_by
FROM debts d
WHERE d.record_as_expense;

INSERT INTO expenses (
    tenant_id, outlet_id, source, payroll_id,
    expense_date, amount, note, status, created_by
)
SELECT
    p.tenant_id,
    p.outlet_id,
    'payroll',
    p.id,
    (p.paid_at AT TIME ZONE 'Asia/Jakarta')::date,
    p.total_salary,
    'Penggajian ' || p.period_year || '-' || lpad(p.period_month::text, 2, '0'),
    'posted',
    p.created_by
FROM payrolls p
WHERE p.status = 'paid' AND p.record_as_expense;
