-- Password semua user seed: password123 (bcrypt cost 10)
INSERT INTO users (
    tenant_id, outlet_id, email, username, password_hash,
    full_name, first_name, last_name, whatsapp, role, is_active
)
SELECT
    t.id,
    o.id,
    v.email,
    v.username,
    '$2a$10$OgwaHKsUihtiooHyOx6zI.9v6BvQ/FrNVC5KvzeKFimS.yY59TVXy',
    v.full_name,
    v.first_name,
    v.last_name,
    v.whatsapp,
    v.role,
    v.is_active
FROM tenants t
JOIN (VALUES
    ('Agen Jaya Makmur', NULL,           'budi@agenjaya.id',   'budi',   'Budi Santoso',    'Budi',   'Santoso',   '081234567001', 'owner',      TRUE),
    ('Agen Jaya Makmur', NULL,           'siti@agenjaya.id',   'siti',   'Siti Rahmawati',  'Siti',   'Rahmawati', '081234567002', 'supervisor', TRUE),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'andi@agenjaya.id',   'andi',   'Andi Prasetyo',   'Andi',   'Prasetyo',  '081234567003', 'admin',      TRUE),
    ('Agen Jaya Makmur', 'Gresik Kota',  'rina@agenjaya.id',   'rina',   'Rina Kartika',    'Rina',   'Kartika',   '081234567004', 'admin',      TRUE),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'dewi@agenjaya.id',   'dewi',   'Dewi Lestari',    'Dewi',   'Lestari',   '081234567005', 'staff',      TRUE),
    ('Agen Jaya Makmur', 'Gresik Pusat', 'eko@agenjaya.id',    'eko',    'Eko Nugroho',     'Eko',    'Nugroho',   '081234567006', 'staff',      TRUE),
    ('Agen Jaya Makmur', 'Gresik Kota',  'fitri@agenjaya.id',  'fitri',  'Fitri Handayani', 'Fitri',  'Handayani', '081234567007', 'staff',      TRUE),
    ('Agen Jaya Makmur', 'Lamongan',     'gilang@agenjaya.id', 'gilang', 'Gilang Ramadhan', 'Gilang', 'Ramadhan',  '081234567008', 'staff',      TRUE),
    ('Agen Jaya Makmur', 'Lamongan',     'hesti@agenjaya.id',  'hesti',  'Hesti Puspita',   'Hesti',  'Puspita',   '081234567009', 'staff',      FALSE),
    ('Berkah Digital',   NULL,               'hartono@berkahdigital.id', 'hartono', 'Hartono Wijaya', 'Hartono', 'Wijaya', '081234567010', 'owner',      TRUE),
    ('Berkah Digital',   'Surabaya Rungkut', 'yuni@berkahdigital.id',    'yuni',    'Yuni Astuti',    'Yuni',    'Astuti', '081234567011', 'supervisor', TRUE),
    ('Berkah Digital',   'Surabaya Rungkut', 'joko@berkahdigital.id',    'joko',    'Joko Susilo',    'Joko',    'Susilo', '081234567012', 'staff',      TRUE)
) AS v(tenant_name, outlet_name, email, username, full_name, first_name, last_name, whatsapp, role, is_active)
    ON v.tenant_name = t.name
LEFT JOIN outlets o ON o.tenant_id = t.id AND o.name = v.outlet_name;
