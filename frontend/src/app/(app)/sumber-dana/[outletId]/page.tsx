"use client";

import { use, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import { LABEL_JENIS_SALDO, rupiah, tanggalSingkat } from "@/lib/format";
import { useAuth } from "@/lib/auth";
import type { FundingSource } from "@/lib/types";
import { OutletSwitcher } from "@/components/OutletNav";
import { Alert, Button, Card, EmptyState, Input, Label, LoadingBlock, Modal, MoneyInput, Select, Toggle, Textarea } from "@/components/ui";

export default function SumberDanaOutletPage({ params }: { params: Promise<{ outletId: string }> }) {
  const { outletId } = use(params);
  const id = Number(outletId);
  const { can } = useAuth();

  const [search, setSearch] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [editRow, setEditRow] = useState<FundingSource | null>(null);
  const [ordering, setOrdering] = useState(false);
  const [order, setOrder] = useState<number[]>([]);
  const [notice, setNotice] = useState("");

  const list = useData<FundingSource[]>(`/outlets/${id}/funding-sources${search ? `?search=${encodeURIComponent(search)}` : ""}`);

  useEffect(() => {
    if (list.data) setOrder(list.data.map((f) => f.id));
  }, [list.data]);

  const sorted = ordering && list.data ? order.map((oid) => list.data!.find((f) => f.id === oid)!).filter(Boolean) : list.data ?? [];

  function geser(index: number, arah: -1 | 1) {
    const next = [...order];
    const target = index + arah;
    if (target < 0 || target >= next.length) return;
    [next[index], next[target]] = [next[target], next[index]];
    setOrder(next);
  }

  async function simpanUrutan() {
    try {
      await api(`/outlets/${id}/funding-sources/reorder`, { method: "PATCH", body: { ordered_ids: order } });
      setNotice("Urutan sumber dana disimpan.");
      setOrdering(false);
      void list.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menyimpan urutan");
    }
  }

  async function hapus(fundingId: number) {
    if (!window.confirm("Hapus sumber dana ini?")) return;
    try {
      await api(`/funding-sources/${fundingId}`, { method: "DELETE" });
      setNotice("Sumber dana dihapus.");
      void list.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  return (
    <div className="space-y-5">
      <OutletSwitcher basePath="/sumber-dana" outletId={id} />
      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <Card soft className="flex flex-wrap items-end gap-3">
        <label className="block flex-1 min-w-[220px]">
          <Label>Cari platform</Label>
          <Input placeholder="bank, e-wallet, server pulsa…" value={search} onChange={(e) => setSearch(e.target.value)} />
        </label>
        <Button variant="ghost" onClick={() => setSearch("")}>Clear</Button>
        <div className="ml-auto flex flex-wrap gap-2">
          {can("funding_source.edit") ? (
            ordering ? (
              <>
                <Button variant="primary" onClick={() => void simpanUrutan()}>Simpan urutan</Button>
                <Button variant="ghost" onClick={() => { setOrdering(false); setOrder(list.data?.map((f) => f.id) ?? []); }}>Batal</Button>
              </>
            ) : (
              <Button onClick={() => setOrdering(true)}>Atur urutan</Button>
            )
          ) : null}
          {can("funding_source.create") ? <Button variant="primary" onClick={() => setFormOpen(true)}>+ Tambah data</Button> : null}
        </div>
      </Card>

      {list.loading ? <LoadingBlock /> : null}
      {!list.loading && sorted.length === 0 ? (
        <Card><EmptyState title="Belum ada sumber dana" description="Tambahkan laci cash, rekening bank, atau e-wallet outlet ini." /></Card>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {sorted.map((funding, index) => (
          <Card key={funding.id} className="flex flex-col gap-3">
            <div className="flex items-start justify-between gap-3">
              <div>
                <p className="font-semibold">{funding.name}</p>
                <p className="text-sm text-faint">{LABEL_JENIS_SALDO[funding.kind]}</p>
              </div>
              {ordering ? (
                <div className="flex gap-1">
                  <Button variant="ghost" className="px-2 py-1 text-sm" onClick={() => geser(index, -1)}>↑</Button>
                  <Button variant="ghost" className="px-2 py-1 text-sm" onClick={() => geser(index, 1)}>↓</Button>
                </div>
              ) : null}
            </div>

            <div>
              <p className="text-sm text-faint">Saldo saat ini</p>
              <p className="num text-xl font-semibold">{rupiah(funding.balance)}</p>
            </div>

            <dl className="space-y-1 text-sm text-dim">
              <div className="flex justify-between"><dt>Saldo awal</dt><dd className="num">{rupiah(funding.opening_balance)}</dd></div>
              <div className="flex justify-between"><dt>Update</dt><dd>{tanggalSingkat(funding.updated_at)}</dd></div>
              {funding.note ? <div className="pt-1 text-faint">{funding.note}</div> : null}
            </dl>

            {!ordering && (can("funding_source.edit") || can("funding_source.delete")) ? (
              <div className="flex gap-2">
                {can("funding_source.edit") ? (
                  <Button variant="ghost" className="flex-1 py-1.5 text-sm" onClick={() => { setEditRow(funding); setFormOpen(true); }}>
                    Edit
                  </Button>
                ) : null}
                {can("funding_source.delete") ? (
                  <Button variant="danger" className="flex-1 py-1.5 text-sm" onClick={() => void hapus(funding.id)}>Hapus</Button>
                ) : null}
              </div>
            ) : null}
          </Card>
        ))}
      </div>

      <FundingForm
        open={formOpen}
        edit={editRow}
        outletId={id}
        onClose={() => { setFormOpen(false); setEditRow(null); }}
        onSaved={() => { void list.mutate(); setNotice(editRow ? "Sumber dana diperbarui." : "Sumber dana ditambahkan."); }}
      />
    </div>
  );
}

function FundingForm({
  open, edit, outletId, onClose, onSaved,
}: {
  open: boolean;
  edit: FundingSource | null;
  outletId: number;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [kind, setKind] = useState("bank");
  const [name, setName] = useState("");
  const [balance, setBalance] = useState(0);
  const [setAsOpening, setSetAsOpening] = useState(true);
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    if (edit) {
      setKind(edit.kind);
      setName(edit.name);
      setBalance(edit.balance);
      setSetAsOpening(true);
      setNote(edit.note ?? "");
      return;
    }
    setKind("bank");
    setName("");
    setBalance(0);
    setSetAsOpening(true);
    setNote("");
  }, [open, edit]);

  async function submit() {
    setError("");
    if (!name.trim()) return setError("Nama platform wajib diisi.");
    setSaving(true);
    try {
      if (edit) {
        await api(`/funding-sources/${edit.id}`, {
          method: "PUT",
          body: { kind, name: name.trim(), note: note || null },
        });
      } else {
        await api(`/outlets/${outletId}/funding-sources`, {
          method: "POST",
          body: { kind, name: name.trim(), balance, set_as_opening: setAsOpening, note: note || null },
        });
      }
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
      title={edit ? `Edit ${edit.name}` : "Tambah master bank / platform"}
      description={edit ? "Saldo tidak diubah dari sini — pakai menu Ambil & Tambah Saldo agar mutasinya tercatat." : "Platform baru langsung tersedia di seluruh dropdown sumber dana."}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}

      <div className="grid gap-4 sm:grid-cols-2">
        <label className="block">
          <Label>Jenis saldo</Label>
          <Select value={kind} onChange={(e) => setKind(e.target.value)}>
            {Object.entries(LABEL_JENIS_SALDO).map(([value, label]) => (
              <option key={value} value={value}>{label}</option>
            ))}
          </Select>
        </label>
        <label className="block">
          <Label>Nama platform</Label>
          <Input placeholder="BRI" value={name} onChange={(e) => setName(e.target.value)} />
        </label>
      </div>

      {edit ? null : (
        <>
          <label className="block">
            <Label>Saldo</Label>
            <MoneyInput value={balance} onValueChange={setBalance} />
          </label>

          <div className="flex items-center justify-between gap-3 rounded-[14px] border border-white/10 px-3.5 py-3">
            <div>
              <p className="text-sm">Jadikan saldo awal</p>
              <p className="text-sm text-faint">Saldo ini dicatat sebagai baseline pembukuan platform.</p>
            </div>
            <Toggle checked={setAsOpening} onChange={setSetAsOpening} label="Jadikan saldo awal" />
          </div>
        </>
      )}

      <label className="block">
        <Label hint="opsional">Keterangan</Label>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} />
      </label>
    </Modal>
  );
}
