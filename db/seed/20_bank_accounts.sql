INSERT INTO bank_accounts (tenant_id, bank_name, account_holder, account_number)
SELECT t.id, v.bank_name, v.account_holder, v.account_number
FROM tenants t
JOIN (VALUES
    ('Agen Jaya Makmur', 'BRI',     'Budi Santoso',   '338201004567530'),
    ('Agen Jaya Makmur', 'BRI',     'Agen Jaya Gresik', '338201004567531'),
    ('Agen Jaya Makmur', 'Mandiri', 'Budi Santoso',   '1400012345678'),
    ('Agen Jaya Makmur', 'BCA',     'Budi Santoso',   '0881234567'),
    ('Agen Jaya Makmur', 'BNI',     'Budi Santoso',   '0123456789'),
    ('Berkah Digital',   'BRI',     'Hartono Wijaya', '338201009876543'),
    ('Berkah Digital',   'BCA',     'Hartono Wijaya', '0889876543')
) AS v(tenant_name, bank_name, account_holder, account_number) ON v.tenant_name = t.name;
