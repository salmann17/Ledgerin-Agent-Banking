"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import { LABEL_TIPE_TRANSFER, rupiah } from "@/lib/format";
import type { AutoAdminRule, Outlet } from "@/lib/types";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Label, Modal, MoneyInput, SectionTitle, Select, StatusPill, Toggle } from "@/components/ui";

type RulesResponse = { auto_admin_enabled: boolean; rules: AutoAdminRule[] };

export default function AdminOtomatisPage() {
  const outlets = useData<Outlet[]>("/outlets");
  const [outletId, setOutletId] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [notice, setNotice] = useState("");

  useEffect(() => {
    if (!outletId && outlets.data?.length) setOutletId(String(outlets.data[0].id));
  }, [outlets.data, outletId]);

  const rules = useData<RulesResponse>(outletId ? `/outlets/${outletId}/auto-admin-rules` : null);

  async function toggleAktif(enabled: boolean) {
    try {
      await api(`/outlets/${outletId}/auto-admin`, { method: "PATCH", body: { enabled } });
      setNotice(enabled ? "Admin otomatis diaktifkan." : "Admin otomatis dinonaktifkan.");
      void rules.mutate();
      void outlets.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal memperbarui");
    }
  }

  async function hapus(id: number) {
    if (!window.confirm("Hapus aturan ini?")) return;
    try {
      await api(`/auto-admin-rules/${id}`, { method: "DELETE" });
      setNotice("Aturan dihapus.");
      void rules.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  const tarikTunai = (rules.data?.rules ?? []).filter((r) => r.tx_type === "cash_withdrawal");
  const transfer = (rules.data?.rules ?? []).filter((r) => r.tx_type === "transfer");

  const kolomTarikTunai: Column<AutoAdminRule>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{i + 1}</span>, width: "56px" },
    { header: "Nominal dari", align: "right", cell: (r) => <span className="num text-sm">{rupiah(r.amount_from)}</span> },
    { header: "Nominal sampai", align: "right", cell: (r) => <span className="num text-sm">{rupiah(r.amount_to)}</span> },
    { header: "Admin", align: "right", cell: (r) => <span className="num text-sm font-semibold">{rupiah(r.admin_amount)}</span> },
    { header: "Tipe", cell: (r) => <StatusPill tone="muted">{r.admin_type === "in" ? "Dalam" : "Luar"}</StatusPill> },
    { header: "Status", cell: (r) => <StatusPill tone={r.is_active ? "ok" : "muted"}>{r.is_active ? "Aktif" : "Nonaktif"}</StatusPill> },
    { header: "Aksi", align: "center", cell: (r) => <Button variant="danger" className="px-2.5 py-1 text-sm" onClick={() => void hapus(r.id)}>Hapus</Button> },
  ];

  const kolomTransfer: Column<AutoAdminRule>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{i + 1}</span>, width: "56px" },
    { header: "Tipe transfer", cell: (r) => <span className="text-sm">{r.transfer_kind ? LABEL_TIPE_TRANSFER[r.transfer_kind] : "-"}</span> },
    { header: "Nominal dari", align: "right", cell: (r) => <span className="num text-sm">{rupiah(r.amount_from)}</span> },
    { header: "Nominal sampai", align: "right", cell: (r) => <span className="num text-sm">{rupiah(r.amount_to)}</span> },
    { header: "Admin loket", align: "right", cell: (r) => <span className="num text-sm font-semibold">{rupiah(r.admin_amount)}</span> },
    { header: "Status", cell: (r) => <StatusPill tone={r.is_active ? "ok" : "muted"}>{r.is_active ? "Aktif" : "Nonaktif"}</StatusPill> },
    { header: "Aksi", align: "center", cell: (r) => <Button variant="danger" className="px-2.5 py-1 text-sm" onClick={() => void hapus(r.id)}>Hapus</Button> },
  ];

  return (
    <div className="space-y-5">
      <SectionTitle
        title="Admin Otomatis"
        description="Nominal admin terisi sendiri saat pegawai mengetik nominal transaksi."
        action={<Button variant="primary" onClick={() => setFormOpen(true)}>+ Tambah aturan</Button>}
      />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <Card soft className="flex flex-wrap items-end justify-between gap-4">
        <label className="block">
          <Label>Pilih toko</Label>
          <Select className="w-56" value={outletId} onChange={(e) => setOutletId(e.target.value)}>
            {(outlets.data ?? []).map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </Select>
        </label>
        <div className="flex items-center gap-3">
          <div className="text-right">
            <p className="text-sm">Status admin otomatis</p>
            <p className="text-sm text-faint">{rules.data?.auto_admin_enabled ? "Aktif untuk toko ini" : "Nonaktif"}</p>
          </div>
          <Toggle checked={rules.data?.auto_admin_enabled ?? false} onChange={(v) => void toggleAktif(v)} label="Status admin otomatis" />
        </div>
      </Card>

      <div>
        <h2 className="mb-2 text-sm font-semibold uppercase tracking-wide text-faint">Aturan tarik tunai</h2>
        <DataTable columns={kolomTarikTunai} rows={tarikTunai} loading={rules.loading} error={rules.error} emptyTitle="Belum ada aturan tarik tunai" />
      </div>

      <div>
        <h2 className="mb-2 text-sm font-semibold uppercase tracking-wide text-faint">Aturan transfer</h2>
        <DataTable columns={kolomTransfer} rows={transfer} loading={rules.loading} error={rules.error} emptyTitle="Belum ada aturan transfer" />
      </div>

      <Card soft>
        <p className="text-sm text-dim">
          <strong className="text-white/80">Cara kerja:</strong> saat pegawai input nominal transaksi, sistem otomatis mengisi admin
          berdasarkan rentang nominal yang sudah diatur. Proses instan tanpa loading karena dikerjakan di browser.
        </p>
      </Card>

      <RuleForm
        open={formOpen}
        outletId={Number(outletId)}
        onClose={() => setFormOpen(false)}
        onSaved={() => { void rules.mutate(); setNotice("Aturan tersimpan."); }}
      />
    </div>
  );
}

function RuleForm({ open, outletId, onClose, onSaved }: { open: boolean; outletId: number; onClose: () => void; onSaved: () => void }) {
  const [txType, setTxType] = useState<"cash_withdrawal" | "transfer">("cash_withdrawal");
  const [transferKind, setTransferKind] = useState("same_bank");
  const [amountFrom, setAmountFrom] = useState(0);
  const [amountTo, setAmountTo] = useState(0);
  const [adminAmount, setAdminAmount] = useState(0);
  const [adminType, setAdminType] = useState<"in" | "out">("out");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    setAmountFrom(0);
    setAmountTo(0);
    setAdminAmount(0);
  }, [open]);

  async function submit() {
    setError("");
    if (amountTo < amountFrom) return setError("Nominal sampai harus lebih besar dari nominal dari.");
    if (adminAmount <= 0) return setError("Nominal admin wajib diisi.");

    setSaving(true);
    try {
      await api("/auto-admin-rules", {
        method: "POST",
        body: {
          outlet_id: outletId,
          tx_type: txType,
          transfer_kind: txType === "transfer" ? transferKind : null,
          amount_from: amountFrom,
          amount_to: amountTo,
          admin_amount: adminAmount,
          admin_type: adminType,
          is_active: true,
        },
      });
      onSaved();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Tambah aturan baru"
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}

      <label className="block">
        <Label>Jenis transaksi</Label>
        <Select value={txType} onChange={(e) => setTxType(e.target.value as typeof txType)}>
          <option value="cash_withdrawal">Tarik tunai</option>
          <option value="transfer">Transfer</option>
        </Select>
      </label>

      {txType === "transfer" ? (
        <label className="block">
          <Label>Tipe transfer</Label>
          <Select value={transferKind} onChange={(e) => setTransferKind(e.target.value)}>
            <option value="same_bank">Sesama bank</option>
            <option value="interbank">Antar bank</option>
            <option value="ewallet">E-wallet</option>
          </Select>
        </label>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2">
        <label className="block">
          <Label>Nominal dari</Label>
          <MoneyInput value={amountFrom} onValueChange={setAmountFrom} />
        </label>
        <label className="block">
          <Label>Nominal sampai</Label>
          <MoneyInput value={amountTo} onValueChange={setAmountTo} />
        </label>
        <label className="block">
          <Label>Nominal admin</Label>
          <MoneyInput value={adminAmount} onValueChange={setAdminAmount} />
        </label>
        <label className="block">
          <Label>{txType === "transfer" ? "Tipe admin loket" : "Tipe admin"}</Label>
          <Select value={adminType} onChange={(e) => setAdminType(e.target.value as typeof adminType)}>
            <option value="out">Luar (dibayar tunai)</option>
            <option value="in">Dalam (lewat sistem bank)</option>
          </Select>
        </label>
      </div>
    </Modal>
  );
}
