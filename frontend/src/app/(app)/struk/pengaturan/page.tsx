"use client";

import { useEffect, useState } from "react";
import { api, API_URL, uploadFile } from "@/lib/api";
import { useData } from "@/lib/hooks";
import type { Outlet, ReceiptSettings } from "@/lib/types";
import { Alert, Button, Card, Input, Label, SectionTitle, Select, Textarea } from "@/components/ui";

export default function PengaturanStrukPage() {
  const outlets = useData<Outlet[]>("/outlets");
  const [outletId, setOutletId] = useState("");
  const [storeName, setStoreName] = useState("");
  const [address, setAddress] = useState("");
  const [footerText, setFooterText] = useState("");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!outletId && outlets.data?.length) setOutletId(String(outlets.data[0].id));
  }, [outlets.data, outletId]);

  const settings = useData<ReceiptSettings>(outletId ? `/outlets/${outletId}/receipt-settings` : null);

  useEffect(() => {
    if (!settings.data) return;
    setStoreName(settings.data.store_name ?? "");
    setAddress(settings.data.address ?? "");
    setFooterText(settings.data.footer_text ?? "");
  }, [settings.data]);

  async function simpan() {
    setError("");
    setSaving(true);
    try {
      await api(`/outlets/${outletId}/receipt-settings`, {
        method: "PUT",
        body: { store_name: storeName || null, address: address || null, footer_text: footerText || null },
      });
      setNotice("Pengaturan struk disimpan.");
      void settings.mutate();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan");
    } finally {
      setSaving(false);
    }
  }

  async function unggahLogo(file: File) {
    setError("");
    if (file.size > 2 * 1024 * 1024) {
      setError("Ukuran logo maksimal 2 MB.");
      return;
    }
    try {
      await uploadFile(`/outlets/${outletId}/receipt-settings/logo`, "logo", file);
      setNotice("Logo diperbarui.");
      void settings.mutate();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal mengunggah logo");
    }
  }

  const logoUrl = settings.data?.logo_path ? `${API_URL.replace("/api/v1", "")}/uploads/${settings.data.logo_path}` : null;

  return (
    <div className="space-y-5">
      <SectionTitle title="Pengaturan Struk" description="Header dan footer yang tampil pada struk tiap toko." />

      {notice ? <Alert tone="success">{notice}</Alert> : null}
      {error ? <Alert tone="error">{error}</Alert> : null}

      <Card className="space-y-4">
        <label className="block">
          <Label>Toko</Label>
          <Select value={outletId} onChange={(e) => setOutletId(e.target.value)}>
            {(outlets.data ?? []).map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </Select>
        </label>

        <label className="block">
          <Label>Nama toko</Label>
          <Input value={storeName} onChange={(e) => setStoreName(e.target.value)} />
        </label>

        <label className="block">
          <Label>Alamat</Label>
          <Textarea value={address} onChange={(e) => setAddress(e.target.value)} />
        </label>

        <label className="block">
          <Label hint="tampil di bawah struk">Text footer</Label>
          <Textarea value={footerText} onChange={(e) => setFooterText(e.target.value)} />
        </label>

        <div>
          <Label hint="maks 2 MB">Logo struk</Label>
          <div className="flex flex-wrap items-center gap-3">
            {logoUrl ? (
              <img src={logoUrl} alt="Logo struk" className="h-14 w-14 rounded-[12px] border border-white/12 bg-white/90 object-contain p-1" />
            ) : (
              <div className="flex h-14 w-14 items-center justify-center rounded-[12px] border border-dashed border-white/20 text-sm text-faint">
                Kosong
              </div>
            )}
            <input
              type="file"
              accept="image/png,image/jpeg,image/webp"
              onChange={(e) => {
                const file = e.target.files?.[0];
                if (file) void unggahLogo(file);
              }}
              className="text-sm text-dim file:mr-3 file:rounded-[10px] file:border-0 file:bg-white/10 file:px-3 file:py-2 file:text-sm file:text-white"
            />
          </div>
        </div>

        <div className="border-t border-white/10 pt-4">
          <Button variant="primary" onClick={() => void simpan()} loading={saving}>Simpan pengaturan</Button>
        </div>
      </Card>
    </div>
  );
}
