INSERT INTO outlets (tenant_id, name, address, is_24h, auto_admin_enabled)
SELECT t.id, v.outlet_name, v.address, v.is_24h, v.auto_admin
FROM tenants t
JOIN (VALUES
    ('Agen Jaya Makmur', 'Gresik Pusat', 'Jl. Veteran No. 12, Gresik', TRUE, TRUE),
    ('Agen Jaya Makmur', 'Gresik Kota', 'Jl. Panglima Sudirman No. 88, Gresik', FALSE, TRUE),
    ('Agen Jaya Makmur', 'Lamongan', 'Jl. Basuki Rahmat No. 5, Lamongan', FALSE, FALSE),
    ('Berkah Digital', 'Surabaya Rungkut', 'Jl. Rungkut Asri No. 21, Surabaya', FALSE, FALSE)
) AS v(tenant_name, outlet_name, address, is_24h, auto_admin) ON v.tenant_name = t.name;
