INSERT INTO auto_admin_rules (
    tenant_id, outlet_id, tx_type, transfer_kind,
    amount_from, amount_to, admin_amount, admin_type, is_active
)
SELECT o.tenant_id, o.id, v.tx_type, v.transfer_kind,
       v.amount_from, v.amount_to, v.admin_amount, v.admin_type, v.is_active
FROM outlets o
JOIN (VALUES
    ('Gresik Pusat', 'cash_withdrawal', NULL,        50000,   500000,  5000,  'out', TRUE),
    ('Gresik Pusat', 'cash_withdrawal', NULL,        500001,  1000000, 7500,  'out', TRUE),
    ('Gresik Pusat', 'cash_withdrawal', NULL,        1000001, 2500000, 10000, 'out', TRUE),
    ('Gresik Pusat', 'cash_withdrawal', NULL,        2500001, 5000000, 15000, 'in',  TRUE),
    ('Gresik Pusat', 'transfer',        'same_bank', 10000,   1000000, 3000,  'out', TRUE),
    ('Gresik Pusat', 'transfer',        'interbank', 10000,   1000000, 6500,  'out', TRUE),
    ('Gresik Pusat', 'transfer',        'ewallet',   10000,   1000000, 2500,  'out', TRUE),
    ('Gresik Kota',  'cash_withdrawal', NULL,        50000,   500000,  5000,  'out', TRUE),
    ('Gresik Kota',  'cash_withdrawal', NULL,        500001,  2000000, 8000,  'out', TRUE),
    ('Gresik Kota',  'transfer',        'interbank', 10000,   1000000, 6500,  'out', TRUE),
    ('Gresik Kota',  'transfer',        'same_bank', 10000,   1000000, 3000,  'out', FALSE)
) AS v(outlet_name, tx_type, transfer_kind, amount_from, amount_to, admin_amount, admin_type, is_active)
    ON v.outlet_name = o.name
JOIN tenants t ON t.id = o.tenant_id AND t.name = 'Agen Jaya Makmur';
