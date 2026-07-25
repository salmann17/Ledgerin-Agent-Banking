WITH doc AS (
    SELECT
        d.id, d.tenant_id, d.occurred_at, d.created_by,
        substring(d.doc_no FROM 5)::int AS n
    FROM ledger_documents d
    WHERE d.doc_type = 'debt_payment'
)
INSERT INTO debt_payments (
    tenant_id, debt_id, document_id, funding_source_id, amount, paid_at, created_by
)
SELECT
    doc.tenant_id,
    dbt.id,
    doc.id,
    dbt.funding_source_id,
    dbt.amount,
    doc.occurred_at,
    doc.created_by
FROM doc
JOIN ledger_documents dd
    ON dd.tenant_id = doc.tenant_id
   AND dd.doc_type = 'debt'
   AND substring(dd.doc_no FROM 5)::int = doc.n
JOIN debts dbt ON dbt.document_id = dd.id;
