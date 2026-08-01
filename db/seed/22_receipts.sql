WITH src AS (
    SELECT
        o.tenant_id,
        o.id AS outlet_id,
        o.name AS outlet_name,
        row_number() OVER (PARTITION BY o.tenant_id ORDER BY o.id) AS outlet_rn
    FROM outlets o
), owner_user AS (
    SELECT id, tenant_id FROM users WHERE role = 'owner'
)
INSERT INTO receipts (
    tenant_id, outlet_id, receipt_no,
    sender_bank_name, sender_account_holder, sender_account_number,
    receiver_bank_name, receiver_account_holder, receiver_account_number,
    transferred_at, amount, admin_bank, admin_counter, footer_text, created_by
)
SELECT
    src.tenant_id,
    src.outlet_id,
    'STR-' || lpad((row_number() OVER (PARTITION BY src.tenant_id ORDER BY src.outlet_id, v.seq))::text, 4, '0'),
    v.sender_bank,
    v.sender_holder,
    v.sender_account,
    v.receiver_bank,
    v.receiver_holder,
    v.receiver_account,
    ((date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '44 days') + INTERVAL '36 days 2 hours') + (v.seq * INTERVAL '30 hours'),
    v.amount,
    v.admin_bank,
    v.admin_counter,
    'Terima kasih telah bertransaksi.',
    ou.id
FROM src
JOIN owner_user ou ON ou.tenant_id = src.tenant_id
JOIN (VALUES
    (1, 'BRI',     'Budi Santoso',   '338201004567530', 'Mandiri', 'Ny. Marlina',     '1400098765432', 1500000, 6500, 5000),
    (2, 'BRI',     'Budi Santoso',   '338201004567530', 'BCA',     'Pak Slamet',      '0887654321',    2500000, 6500, 5000),
    (3, 'Mandiri', 'Budi Santoso',   '1400012345678',   'BRI',     'Wahyu Kurniawan', '338201009999888', 750000, 6500, 3000)
) AS v(seq, sender_bank, sender_holder, sender_account, receiver_bank, receiver_holder, receiver_account, amount, admin_bank, admin_counter)
    ON src.outlet_rn <= 2;
