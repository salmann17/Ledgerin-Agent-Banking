WITH doc AS (
    SELECT
        d.id, d.tenant_id, d.outlet_id, d.occurred_at, d.created_by,
        substring(d.doc_no FROM 5)::int AS n
    FROM ledger_documents d
    WHERE d.doc_type = 'debt'
), cash AS (
    SELECT id, outlet_id FROM funding_sources WHERE kind = 'cash_drawer'
), cust AS (
    SELECT
        id, tenant_id,
        row_number() OVER (PARTITION BY tenant_id ORDER BY id) AS rn,
        count(*) OVER (PARTITION BY tenant_id) AS total
    FROM customers
), payment_doc AS (
    SELECT
        d.occurred_at,
        substring(d.doc_no FROM 5)::int AS n,
        d.tenant_id
    FROM ledger_documents d
    WHERE d.doc_type = 'debt_payment'
)
INSERT INTO debts (
    tenant_id, outlet_id, customer_id, document_id, funding_source_id,
    borrowed_at, amount, description, record_as_expense, status, paid_at, created_by
)
SELECT
    doc.tenant_id,
    doc.outlet_id,
    cust.id,
    doc.id,
    cash.id,
    doc.occurred_at,
    250000 + (doc.n % 6) * 150000,
    'Pinjaman pelanggan ' || cust.rn,
    doc.n % 2 = 0,
    CASE WHEN pd.n IS NULL THEN 'unpaid' ELSE 'paid' END,
    pd.occurred_at,
    doc.created_by
FROM doc
JOIN cash ON cash.outlet_id = doc.outlet_id
JOIN cust ON cust.tenant_id = doc.tenant_id AND cust.rn = (doc.n % cust.total) + 1
LEFT JOIN payment_doc pd ON pd.tenant_id = doc.tenant_id AND pd.n = doc.n;
