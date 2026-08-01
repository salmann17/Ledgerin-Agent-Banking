INSERT INTO funding_sources (
    tenant_id, outlet_id, kind, name, opening_balance, opening_balance_at, sort_order, note
)
SELECT
    o.tenant_id,
    o.id,
    v.kind,
    v.name,
    v.opening_balance,
    ((date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta' - INTERVAL '44 days') + INTERVAL '3 hours'),
    v.sort_order,
    v.note
FROM outlets o
JOIN tenants t ON t.id = o.tenant_id
JOIN (VALUES
    ('Agen Jaya Makmur', 'Gresik Pusat', 'cash_drawer',  'Laci Cash',   35000000, 1, 'Kas fisik loket'),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'bank',         'BRI',         40000000, 2, 'Rekening utama BRILink'),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'bank',         'Mandiri',     20000000, 3, NULL),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'bank',         'BCA',         15000000, 4, NULL),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'ewallet',      'QRIS',         8000000, 5, 'Settlement H+1'),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'pulsa_server', 'Radar Pulsa',  5000000, 6, NULL),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'pulsa_server', 'Digipos',      3000000, 7, NULL),
    ('Agen Jaya Makmur', 'Gresik Kota',  'cash_drawer',  'Laci Cash',   30000000, 1, 'Kas fisik loket'),
    ('Agen Jaya Makmur', 'Gresik Kota',  'bank',         'BRI',         30000000, 2, NULL),
    ('Agen Jaya Makmur', 'Gresik Kota',  'bank',         'Mandiri',     15000000, 3, NULL),
    ('Agen Jaya Makmur', 'Gresik Kota',  'bank',         'BCA',         10000000, 4, NULL),
    ('Agen Jaya Makmur', 'Gresik Kota',  'ewallet',      'QRIS',         6000000, 5, NULL),
    ('Agen Jaya Makmur', 'Gresik Kota',  'pulsa_server', 'Radar Pulsa',  4000000, 6, NULL),
    ('Agen Jaya Makmur', 'Gresik Kota',  'pulsa_server', 'Digipos',      2500000, 7, NULL),
    ('Agen Jaya Makmur', 'Lamongan',     'cash_drawer',  'Laci Cash',   20000000, 1, 'Kas fisik loket'),
    ('Agen Jaya Makmur', 'Lamongan',     'bank',         'BRI',         20000000, 2, NULL),
    ('Agen Jaya Makmur', 'Lamongan',     'bank',         'Mandiri',     12000000, 3, NULL),
    ('Agen Jaya Makmur', 'Lamongan',     'ewallet',      'QRIS',         5000000, 4, NULL),
    ('Agen Jaya Makmur', 'Lamongan',     'pulsa_server', 'Radar Pulsa',  3000000, 5, NULL),
    ('Berkah Digital',   'Surabaya Rungkut', 'cash_drawer',  'Laci Cash',  15000000, 1, 'Kas fisik loket'),
    ('Berkah Digital',   'Surabaya Rungkut', 'bank',         'BRI',        12000000, 2, NULL),
    ('Berkah Digital',   'Surabaya Rungkut', 'ewallet',      'DANA',        4000000, 3, NULL),
    ('Berkah Digital',   'Surabaya Rungkut', 'pulsa_server', 'Radar Pulsa', 2000000, 4, NULL)
) AS v(tenant_name, outlet_name, kind, name, opening_balance, sort_order, note)
    ON v.tenant_name = t.name AND v.outlet_name = o.name;
