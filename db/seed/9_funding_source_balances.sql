INSERT INTO funding_source_balances (funding_source_id, tenant_id, outlet_id, balance, updated_at)
SELECT fs.id, fs.tenant_id, fs.outlet_id, 0, now()
FROM funding_sources fs;
