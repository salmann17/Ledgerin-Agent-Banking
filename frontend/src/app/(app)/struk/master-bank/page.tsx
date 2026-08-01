"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import type { BankAccount } from "@/lib/types";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Input, Label, Modal, SectionTitle } from "@/components/ui";

export default function MasterBankPage() {
  const [search, setSearch] = useState("");
  const [editing, setEditing] = useState<BankAccount | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [notice, setNotice] = useState("");

  const list = useData<BankAccount[]>(`/bank-accounts${search ? `?search=${encodeURIComponent(search)}` : ""}`);

  async function hapus(id: number) {
    if (!window.confirm("Hapus rekening ini?")) return;
    try {
      await api(`/bank-accounts/${id}`, { method: "DELETE" });
      setNotice("Rekening dihapus.");
      void list.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  const columns: Column<BankAccount>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{i + 1}</span>, width: "56px" },
    { header: "Nama bank", cell: (row) => <span className="text-sm font-medium">{row.bank_name}</span> },
    { header: "Pemilik rekening", cell: (row) => <span className="text-sm">{row.account_holder}</span> },
    { header: "No rekening", cell: (row) => <span className="num text-sm text-dim">{row.account_number}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => (
        <div className="flex justify-center gap-1.5">
          <Button variant="ghost" className="px-2.5 py-1 text-sm" onClick={() => { setEditing(row); setFormOpen(true); }}>Edit</Button>
          <Button variant="danger" className="px-2.5 py-1 text-sm" onClick={() => void hapus(row.id)}>Hapus</Button>
        </div>
      ),
    },
  ];

  return (
    <div className="space-y-5">
      <SectionTitle
        title="Master Bank"
        description="Rekening yang tersimpan di sini mengisi form cetak struk secara otomatis."
        action={<Button variant="primary" onClick={() => { setEditing(null); setFormOpen(true); }}>+ Tambah bank</Button>}
      />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <Card soft className="flex flex-wrap items-end gap-3">
        <label className="block flex-1 min-w-[220px]">
          <Label>Cari bank / rekening</Label>
          <Input placeholder="BRI, nomor rekening, atau nama pemilik" value={search} onChange={(e) => setSearch(e.target.value)} />
        </label>
        <Button variant="ghost" onClick={() => setSearch("")}>Clear</Button>
      </Card>

      <DataTable
        columns={columns}
        rows={list.data}
        loading={list.loading}
        error={list.error}
        onRetry={() => void list.mutate()}
        emptyTitle="Belum ada rekening tersimpan"
      />

      <BankForm
        open={formOpen}
        account={editing}
        onClose={() => setFormOpen(false)}
        onSaved={() => { void list.mutate(); setNotice("Rekening tersimpan."); }}
      />
    </div>
  );
}

function BankForm({ open, account, onClose, onSaved }: { open: boolean; account: BankAccount | null; onClose: () => void; onSaved: () => void }) {
  const [bankName, setBankName] = useState("");
  const [holder, setHolder] = useState("");
  const [number, setNumber] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    setBankName(account?.bank_name ?? "");
    setHolder(account?.account_holder ?? "");
    setNumber(account?.account_number ?? "");
  }, [open, account]);

  async function submit() {
    setError("");
    if (!bankName.trim() || !holder.trim() || !number.trim()) return setError("Semua field wajib diisi.");
    setSaving(true);
    try {
      const body = { bank_name: bankName.trim(), account_holder: holder.trim(), account_number: number.trim() };
      if (account) await api(`/bank-accounts/${account.id}`, { method: "PUT", body });
      else await api("/bank-accounts", { method: "POST", body });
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
      title={account ? "Edit rekening" : "Tambah bank"}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}
      <label className="block">
        <Label>Nama bank</Label>
        <Input value={bankName} onChange={(e) => setBankName(e.target.value)} placeholder="BRI" />
      </label>
      <label className="block">
        <Label>Nama pemilik rekening</Label>
        <Input value={holder} onChange={(e) => setHolder(e.target.value)} />
      </label>
      <label className="block">
        <Label>Nomor rekening</Label>
        <Input value={number} onChange={(e) => setNumber(e.target.value)} className="num" />
      </label>
    </Modal>
  );
}
