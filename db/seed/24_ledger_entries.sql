WITH raw AS (
    SELECT
        d.tenant_id,
        d.id AS document_id,
        fs.id AS funding_source_id,
        fs.opening_balance AS delta,
        d.occurred_at
    FROM ledger_documents d
    JOIN funding_sources fs
        ON fs.tenant_id = d.tenant_id
       AND fs.outlet_id = d.outlet_id
       AND d.note = 'Saldo awal ' || fs.name
    WHERE d.doc_type = 'opening_balance'

    UNION ALL

    SELECT
        d.tenant_id,
        d.id,
        tx.source_funding_id,
        CASE tx.tx_type
            WHEN 'cash_withdrawal' THEN -tx.amount + tx.admin_out
            WHEN 'transfer' THEN -tx.amount - tx.admin_bank
            WHEN 'pulsa' THEN -tx.cost_price
            WHEN 'digital_payment' THEN -tx.cost_price
            WHEN 'operational' THEN -tx.amount
            ELSE 0
        END,
        d.occurred_at
    FROM transactions tx
    JOIN ledger_documents d ON d.id = tx.document_id
    WHERE tx.source_funding_id IS NOT NULL

    UNION ALL

    SELECT
        d.tenant_id,
        d.id,
        tx.destination_funding_id,
        CASE tx.tx_type
            WHEN 'cash_withdrawal' THEN tx.amount + tx.admin_in - tx.admin_bank
            WHEN 'transfer' THEN tx.amount + tx.admin_counter
            WHEN 'transfer_service' THEN tx.admin_counter
            WHEN 'pulsa' THEN tx.sell_price
            WHEN 'agent_fee' THEN tx.amount
            WHEN 'digital_payment' THEN tx.sell_price
            ELSE 0
        END,
        d.occurred_at
    FROM transactions tx
    JOIN ledger_documents d ON d.id = tx.document_id
    WHERE tx.destination_funding_id IS NOT NULL

    UNION ALL

    SELECT
        d.tenant_id,
        d.id,
        bt.from_funding_id,
        -(bt.amount + CASE WHEN bt.operational_borne_by = 'sender' THEN bt.admin_amount ELSE 0 END),
        d.occurred_at
    FROM balance_transfers bt
    JOIN ledger_documents d ON d.id = bt.document_id

    UNION ALL

    SELECT
        d.tenant_id,
        d.id,
        bt.to_funding_id,
        bt.amount - CASE WHEN bt.operational_borne_by = 'receiver' THEN bt.admin_amount ELSE 0 END,
        d.occurred_at
    FROM balance_transfers bt
    JOIN ledger_documents d ON d.id = bt.document_id

    UNION ALL

    SELECT
        d.tenant_id,
        d.id,
        ba.funding_source_id,
        CASE ba.kind
            WHEN 'deposit' THEN ba.amount
            ELSE -(ba.amount + ba.admin_amount)
        END,
        d.occurred_at
    FROM balance_adjustments ba
    JOIN ledger_documents d ON d.id = ba.document_id

    UNION ALL

    SELECT d.tenant_id, d.id, dbt.funding_source_id, -dbt.amount, d.occurred_at
    FROM debts dbt
    JOIN ledger_documents d ON d.id = dbt.document_id

    UNION ALL

    SELECT d.tenant_id, d.id, dp.funding_source_id, dp.amount, d.occurred_at
    FROM debt_payments dp
    JOIN ledger_documents d ON d.id = dp.document_id

    UNION ALL

    SELECT d.tenant_id, d.id, e.funding_source_id, -e.amount, d.occurred_at
    FROM expenses e
    JOIN ledger_documents d ON d.id = e.document_id
    WHERE e.source = 'manual' AND e.status = 'posted'

    UNION ALL

    SELECT d.tenant_id, d.id, p.funding_source_id, -p.total_salary, d.occurred_at
    FROM payrolls p
    JOIN ledger_documents d ON d.id = p.document_id
    WHERE p.document_id IS NOT NULL
), ordered AS (
    SELECT
        raw.tenant_id,
        raw.document_id,
        fs.outlet_id,
        raw.funding_source_id,
        raw.delta,
        raw.occurred_at,
        sum(raw.delta) OVER (
            PARTITION BY raw.funding_source_id
            ORDER BY raw.occurred_at, raw.document_id
            ROWS UNBOUNDED PRECEDING
        ) AS running_balance
    FROM raw
    JOIN funding_sources fs ON fs.id = raw.funding_source_id
)
INSERT INTO ledger_entries (
    tenant_id, document_id, outlet_id, funding_source_id,
    delta, balance_before, balance_after, occurred_at
)
SELECT
    tenant_id,
    document_id,
    outlet_id,
    funding_source_id,
    delta,
    running_balance - delta,
    running_balance,
    occurred_at
FROM ordered
ORDER BY occurred_at, document_id, funding_source_id;

UPDATE funding_source_balances b
SET balance = COALESCE(agg.total, 0),
    updated_at = now()
FROM (
    SELECT fs.id AS funding_source_id, sum(e.delta) AS total
    FROM funding_sources fs
    LEFT JOIN ledger_entries e ON e.funding_source_id = fs.id
    GROUP BY fs.id
) agg
WHERE agg.funding_source_id = b.funding_source_id;
