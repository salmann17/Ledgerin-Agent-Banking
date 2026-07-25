INSERT INTO customers (tenant_id, name, whatsapp, address)
SELECT t.id, v.name, v.whatsapp, v.address
FROM tenants t
JOIN (VALUES
    ('Agen Jaya Makmur', 'Sukarno Hatta',    '081298765001', 'Jl. Kartini No. 3, Gresik'),
    ('Agen Jaya Makmur', 'Ny. Marlina',      '081298765002', 'Jl. Melati No. 17, Gresik'),
    ('Agen Jaya Makmur', 'Pak Slamet',       '081298765003', 'Jl. Anggrek No. 9, Gresik'),
    ('Agen Jaya Makmur', 'Bu Endang',        '081298765004', 'Jl. Mawar No. 21, Gresik'),
    ('Agen Jaya Makmur', 'Wahyu Kurniawan',  '081298765005', 'Jl. Diponegoro No. 45, Gresik'),
    ('Agen Jaya Makmur', 'Ny. Sri Wahyuni',  '081298765006', 'Jl. Sudirman No. 8, Lamongan'),
    ('Agen Jaya Makmur', 'Pak Hendro',       '081298765007', 'Jl. Ahmad Yani No. 33, Lamongan'),
    ('Agen Jaya Makmur', 'Bu Ratna',         '081298765008', 'Jl. Pahlawan No. 12, Lamongan'),
    ('Agen Jaya Makmur', 'Agus Setiawan',    '081298765009', 'Jl. Gajah Mada No. 77, Gresik'),
    ('Agen Jaya Makmur', 'Ny. Kartini',      '081298765010', 'Jl. Imam Bonjol No. 5, Gresik'),
    ('Berkah Digital',   'Pak Darmawan',     '081298765011', 'Jl. Rungkut Madya No. 4, Surabaya'),
    ('Berkah Digital',   'Bu Novi',          '081298765012', 'Jl. Kedung Baruk No. 19, Surabaya'),
    ('Berkah Digital',   'Rizky Pratama',    '081298765013', 'Jl. Penjaringan No. 2, Surabaya')
) AS v(tenant_name, name, whatsapp, address) ON v.tenant_name = t.name;
