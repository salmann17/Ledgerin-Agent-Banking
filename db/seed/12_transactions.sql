WITH doc AS (
    SELECT
        d.id,
        d.tenant_id,
        d.outlet_id,
        substring(d.doc_no FROM 5)::int AS n
    FROM ledger_documents d
    WHERE d.doc_type = 'transaction'
), cash AS (
    SELECT id, tenant_id, outlet_id FROM funding_sources WHERE kind = 'cash_drawer'
), bank AS (
    SELECT
        id, tenant_id, outlet_id,
        row_number() OVER (PARTITION BY outlet_id ORDER BY sort_order) AS rn,
        count(*) OVER (PARTITION BY outlet_id) AS total
    FROM funding_sources WHERE kind = 'bank'
), pulsa AS (
    SELECT
        id, tenant_id, outlet_id,
        row_number() OVER (PARTITION BY outlet_id ORDER BY sort_order) AS rn,
        count(*) OVER (PARTITION BY outlet_id) AS total
    FROM funding_sources WHERE kind = 'pulsa_server'
), wallet AS (
    SELECT
        id, tenant_id, outlet_id,
        row_number() OVER (PARTITION BY outlet_id ORDER BY sort_order) AS rn,
        count(*) OVER (PARTITION BY outlet_id) AS total
    FROM funding_sources WHERE kind = 'ewallet'
), plan AS (
    SELECT
        doc.id AS document_id,
        doc.tenant_id,
        doc.n,
        CASE
            WHEN doc.n % 101 < 30 THEN 'cash_withdrawal'
            WHEN doc.n % 101 < 60 THEN 'transfer'
            WHEN doc.n % 101 < 75 THEN 'pulsa'
            WHEN doc.n % 101 < 85 THEN 'digital_payment'
            WHEN doc.n % 101 < 93 THEN 'transfer_service'
            WHEN doc.n % 101 < 100 THEN 'agent_fee'
            ELSE 'operational'
        END AS tx_type,
        cash.id AS cash_id,
        bank.id AS bank_id,
        pulsa.id AS pulsa_id,
        wallet.id AS wallet_id,
        50000 + (doc.n % 23) * 25000 AS base_amount
    FROM doc
    JOIN cash ON cash.outlet_id = doc.outlet_id
    JOIN bank ON bank.outlet_id = doc.outlet_id AND bank.rn = ((doc.n / 3) % bank.total) + 1
    JOIN pulsa ON pulsa.outlet_id = doc.outlet_id AND pulsa.rn = ((doc.n / 3) % pulsa.total) + 1
    JOIN wallet ON wallet.outlet_id = doc.outlet_id AND wallet.rn = ((doc.n / 3) % wallet.total) + 1
)
INSERT INTO transactions (
    document_id, tenant_id, tx_type, transfer_kind,
    source_funding_id, destination_funding_id,
    amount, admin_in, admin_out, admin_counter, admin_bank, cost_price, sell_price
)
SELECT
    p.document_id,
    p.tenant_id,
    p.tx_type,
    CASE p.tx_type
        WHEN 'transfer' THEN (ARRAY['same_bank', 'interbank', 'ewallet', 'bpjs', 'pdam', 'va', 'internet', 'other'])[(p.n % 8) + 1]
        WHEN 'digital_payment' THEN (ARRAY['bpjs', 'pdam', 'va', 'internet'])[(p.n % 4) + 1]
        ELSE NULL
    END,
    CASE p.tx_type
        WHEN 'cash_withdrawal' THEN p.cash_id
        WHEN 'transfer' THEN p.bank_id
        WHEN 'pulsa' THEN p.pulsa_id
        WHEN 'digital_payment' THEN p.wallet_id
        WHEN 'operational' THEN p.bank_id
        ELSE NULL
    END,
    CASE p.tx_type
        WHEN 'cash_withdrawal' THEN p.bank_id
        WHEN 'transfer' THEN p.cash_id
        WHEN 'pulsa' THEN p.cash_id
        WHEN 'agent_fee' THEN p.bank_id
        WHEN 'digital_payment' THEN p.cash_id
        WHEN 'transfer_service' THEN p.cash_id
        ELSE NULL
    END,
    CASE p.tx_type
        WHEN 'cash_withdrawal' THEN p.base_amount
        WHEN 'transfer' THEN p.base_amount
        WHEN 'agent_fee' THEN 5000 + (p.n % 7) * 2000
        WHEN 'operational' THEN 25000 + (p.n % 5) * 10000
        ELSE 0
    END,
    CASE WHEN p.tx_type = 'cash_withdrawal' AND p.n % 5 < 2 THEN 3000 ELSE 0 END,
    CASE WHEN p.tx_type = 'cash_withdrawal' AND p.n % 5 >= 2 THEN 5000 ELSE 0 END,
    CASE p.tx_type
        WHEN 'transfer' THEN 5000 + (p.n % 5) * 1500
        WHEN 'transfer_service' THEN 8000 + (p.n % 5) * 2000
        ELSE 0
    END,
    CASE p.tx_type
        WHEN 'transfer' THEN 1000
        WHEN 'cash_withdrawal' THEN 500
        ELSE 0
    END,
    CASE p.tx_type
        WHEN 'pulsa' THEN 20000 + (p.n % 10) * 5000
        WHEN 'digital_payment' THEN 100000 + (p.n % 8) * 15000
        ELSE 0
    END,
    CASE p.tx_type
        WHEN 'pulsa' THEN 23000 + (p.n % 10) * 5000
        WHEN 'digital_payment' THEN 103500 + (p.n % 8) * 15000
        ELSE 0
    END
FROM plan p;
