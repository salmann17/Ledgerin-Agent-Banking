"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import { useAuth } from "@/lib/auth";
import type { Customer } from "@/lib/types";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Input, Label, Modal, SectionTitle, Textarea } from "@/components/ui";

export default function PelangganPage() {
  const { can } = useAuth();
  const [search, setSearch] = useState("");
  const [editing, setEditing] = useState<Customer | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [notice, setNotice] = useState("");

  const list = useData<Customer[]>(`/customers${search ? `?search=${encodeURIComponent(search)}` : ""}`);

  async function hapus(id: number) {
    if (!window.confirm("Hapus pelanggan ini?")) return;
    try {
      await api(`/customers/${id}`, { method: "DELETE" });
      setNotice("Pelanggan dihapus.");
      void list.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  const columns: Column<Customer>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{i + 1}</span>, width: "56px" },
    { header: "Nama lengkap", cell: (row) => <span className="text-sm font-medium">{row.name}</span> },
    { header: "No WhatsApp", cell: (row) => <span className="num text-sm text-dim">{row.whatsapp ?? "-"}</span> },
    { header: "Alamat", cell: (row) => <span className="text-sm text-dim">{row.address ?? "-"}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => (
        <div className="flex justify-center gap-1.5">
          {can("customer.edit") ? (
            <Button variant="ghost" className="px-2.5 py-1 text-sm" onClick={() => { setEditing(row); setFormOpen(true); }}>Edit</Button>
          ) : null}
          {can("customer.delete") ? (
            <Button variant="danger" className="px-2.5 py-1 text-sm" onClick={() => void hapus(row.id)}>Hapus</Button>
          ) : null}
        </div>
      ),
    },
  ];

  return (
    <div className="space-y-5">
      <SectionTitle
        title="Pelanggan"
        description="Data pelanggan dipakai saat mencatat hutang dan menagih via WhatsApp."
        action={can("customer.create") ? <Button variant="primary" onClick={() => { setEditing(null); setFormOpen(true); }}>+ Tambah pelanggan</Button> : undefined}
      />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <Card soft className="flex flex-wrap items-end gap-3">
        <label className="block flex-1 min-w-[220px]">
          <Label>Cari pelanggan</Label>
          <Input placeholder="nama atau nomor WhatsApp" value={search} onChange={(e) => setSearch(e.target.value)} />
        </label>
        <Button variant="ghost" onClick={() => setSearch("")}>Clear</Button>
      </Card>

      <DataTable
        columns={columns}
        rows={list.data}
        loading={list.loading}
        error={list.error}
        onRetry={() => void list.mutate()}
        emptyTitle="Belum ada pelanggan"
      />

      <CustomerForm
        open={formOpen}
        customer={editing}
        onClose={() => setFormOpen(false)}
        onSaved={() => { void list.mutate(); setNotice("Data pelanggan tersimpan."); }}
      />
    </div>
  );
}

function CustomerForm({ open, customer, onClose, onSaved }: { open: boolean; customer: Customer | null; onClose: () => void; onSaved: () => void }) {
  const [name, setName] = useState("");
  const [whatsapp, setWhatsapp] = useState("");
  const [address, setAddress] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    setName(customer?.name ?? "");
    setWhatsapp(customer?.whatsapp ?? "");
    setAddress(customer?.address ?? "");
  }, [open, customer]);

  async function submit() {
    setError("");
    if (!name.trim()) return setError("Nama pelanggan wajib diisi.");
    setSaving(true);
    try {
      const body = { name: name.trim(), whatsapp: whatsapp || null, address: address || null };
      if (customer) await api(`/customers/${customer.id}`, { method: "PUT", body });
      else await api("/customers", { method: "POST", body });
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
      title={customer ? "Edit pelanggan" : "Tambah pelanggan"}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}
      <label className="block">
        <Label>Nama pelanggan</Label>
        <Input value={name} onChange={(e) => setName(e.target.value)} />
      </label>
      <label className="block">
        <Label>No WhatsApp</Label>
        <Input value={whatsapp} onChange={(e) => setWhatsapp(e.target.value)} placeholder="0812xxxxxxx" />
      </label>
      <label className="block">
        <Label hint="opsional">Alamat</Label>
        <Textarea value={address} onChange={(e) => setAddress(e.target.value)} />
      </label>
    </Modal>
  );
}
