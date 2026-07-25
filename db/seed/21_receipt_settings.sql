INSERT INTO receipt_settings (tenant_id, outlet_id, store_name, address, footer_text, logo_path)
SELECT
    o.tenant_id,
    o.id,
    o.name,
    o.address,
    'Terima kasih telah bertransaksi. Simpan struk ini sebagai bukti sah.',
    NULL
FROM outlets o;
