INSERT INTO supervisor_assignments (tenant_id, user_id, outlet_id)
SELECT t.id, u.id, o.id
FROM tenants t
JOIN (VALUES
    ('Agen Jaya Makmur', 'siti@agenjaya.id',      NULL),
    ('Berkah Digital',   'yuni@berkahdigital.id', 'Surabaya Rungkut')
) AS v(tenant_name, email, outlet_name) ON v.tenant_name = t.name
JOIN users u ON u.tenant_id = t.id AND u.email = v.email
LEFT JOIN outlets o ON o.tenant_id = t.id AND o.name = v.outlet_name;
