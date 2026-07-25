WITH doc AS (
    SELECT
        d.id, d.tenant_id, d.outlet_id, d.counterpart_outlet_id, d.created_by,
        substring(d.doc_no FROM 5)::int AS n
    FROM ledger_documents d
    WHERE d.doc_type = 'balance_transfer'
), cash AS (
    SELECT id, outlet_id FROM funding_sources WHERE kind = 'cash_drawer'
), bank AS (
    SELECT id, outlet_id
    FROM (
        SELECT id, outlet_id, row_number() OVER (PARTITION BY outlet_id ORDER BY sort_order) AS rn
        FROM funding_sources WHERE kind = 'bank'
    ) b WHERE b.rn = 1
)
INSERT INTO balance_transfers (
    document_id, tenant_id, from_outlet_id, to_outlet_id,
    from_funding_id, to_funding_id, moved_by_user_id,
    amount, admin_amount, operational_borne_by
)
SELECT
    doc.id,
    doc.tenant_id,
    doc.outlet_id,
    COALESCE(doc.counterpart_outlet_id, doc.outlet_id),
    CASE WHEN doc.counterpart_outlet_id IS NULL THEN cash_from.id ELSE bank_from.id END,
    bank_to.id,
    doc.created_by,
    1000000 + (doc.n % 5) * 500000,
    CASE WHEN doc.n % 3 = 0 THEN 0 ELSE 6500 END,
    CASE doc.n % 3 WHEN 0 THEN 'none' WHEN 1 THEN 'sender' ELSE 'receiver' END
FROM doc
JOIN cash cash_from ON cash_from.outlet_id = doc.outlet_id
JOIN bank bank_from ON bank_from.outlet_id = doc.outlet_id
JOIN bank bank_to ON bank_to.outlet_id = COALESCE(doc.counterpart_outlet_id, doc.outlet_id);
