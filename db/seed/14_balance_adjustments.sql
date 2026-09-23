WITH doc AS (
    SELECT
        d.id, d.tenant_id, d.outlet_id,
        substring(d.doc_no FROM 5)::int AS n
    FROM ledger_documents d
    WHERE d.doc_type = 'balance_adjustment'
), bank AS (
    SELECT
        id, outlet_id,
        row_number() OVER (PARTITION BY outlet_id ORDER BY sort_order) AS rn,
        count(*) OVER (PARTITION BY outlet_id) AS total
    FROM funding_sources WHERE kind = 'bank'
)
INSERT INTO balance_adjustments (document_id, tenant_id, funding_source_id, kind, amount, admin_amount)
SELECT
    doc.id,
    doc.tenant_id,
    bank.id,
    CASE WHEN doc.n % 2 = 0 THEN 'deposit' ELSE 'withdrawal' END,
    500000 + (doc.n % 8) * 250000,
    CASE WHEN doc.n % 2 = 0 THEN 0 ELSE 6500 END
FROM doc
JOIN bank ON bank.outlet_id = doc.outlet_id AND bank.rn = ((doc.n / 3) % bank.total) + 1;
