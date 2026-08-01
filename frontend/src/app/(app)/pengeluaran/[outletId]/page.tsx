"use client";

import { use, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { buildQuery, useData, useList } from "@/lib/hooks";
import { DAFTAR_BULAN, rupiah, tahunPilihan, tanggalInput, tanggalSingkat } from "@/lib/format";
import { useAuth } from "@/lib/auth";
import type { ExpenseRow, FundingSource } from "@/lib/types";
import { OutletSwitcher } from "@/components/OutletNav";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Input, KpiTile, Label, Modal, MoneyInput, Select, StatusPill, Textarea } from "@/components/ui";

type BalancesResponse = { funding_sources: FundingSource[] };

export default function PengeluaranOutletPage({ params }: { params: Promise<{ outletId: string }> }) {
  const { outletId } = use(params);
  const id = Number(outletId);
  const { can } = useAuth();
  const now = new Date();

  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(15);
  const [month, setMonth] = useState(now.getMonth() + 1);
  const [year, setYear] = useState(now.getFullYear());
  const [formOpen, setFormOpen] = useState(false);
  const [editRow, setEditRow] = useState<ExpenseRow | null>(null);
  const [notice, setNotice] = useState("");

  const query = buildQuery({ page, per_page: perPage, month, year });
  const list = useList<ExpenseRow[]>(`/outlets/${id}/expenses${query}`);
  const balances = useData<BalancesResponse>(`/outlets/${id}/balances`);
  const total = Number(list.extra?.total_amount ?? 0);

  async function hapus(expenseId: number) {
    if (!window.confirm("Hapus pengeluaran ini? Saldo akan dikembalikan.")) return;
    try {
      await api(`/expenses/${expenseId}`, { method: "DELETE" });
      setNotice("Pengeluaran dibatalkan dan saldo dikembalikan.");
      void list.mutate();
      void balances.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  const columns: Column<ExpenseRow>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{(page - 1) * perPage + i + 1}</span>, width: "56px" },
    {
      header: "Keterangan",
      cell: (row) => (
        <div>
          <p className="text-sm font-medium">{row.note ?? "-"}</p>
          <p className="text-sm text-faint">{tanggalSingkat(row.expense_date)}</p>
        </div>
      ),
    },
    { header: "Sumber dana", cell: (row) => <span className="text-sm">{row.funding_name ?? "—"}</span> },
    {
      header: "Asal",
      cell: (row) => (
        <StatusPill tone={row.source === "manual" ? "muted" : "warn"}>
          {row.source === "manual" ? "Manual" : row.source === "debt" ? "Dari hutang" : "Dari gaji"}
        </StatusPill>
      ),
    },
    { header: "Nominal", align: "right", cell: (row) => <span className="num text-sm">{rupiah(row.amount)}</span> },
    { header: "Pembuat", cell: (row) => <span className="text-sm text-dim">{row.created_by_name ?? "-"}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => {
        if (row.source !== "manual") return <span className="text-sm text-faint">—</span>;
        const bolehEdit = can("expense.edit");
        const bolehHapus = can("expense.delete");
        if (!bolehEdit && !bolehHapus) return <span className="text-sm text-faint">—</span>;
        return (
          <div className="flex flex-wrap justify-center gap-2">
            {bolehEdit ? (
              <Button variant="ghost" className="px-2.5 py-1 text-sm" onClick={() => { setEditRow(row); setFormOpen(true); }}>Edit</Button>
            ) : null}
            {bolehHapus ? (
              <Button variant="danger" className="px-2.5 py-1 text-sm" onClick={() => void hapus(row.id)}>Hapus</Button>
            ) : null}
          </div>
        );
      },
    },
  ];

  return (
    <div className="space-y-5">
      <OutletSwitcher basePath="/pengeluaran" outletId={id} />
      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <div className="grid gap-3 sm:grid-cols-2">
        <KpiTile label="Total Pengeluaran" value={rupiah(total)} tone="loss" hint="Pada periode terpilih" />
        <KpiTile label="Jumlah Catatan" value={(list.meta?.total ?? 0).toLocaleString("id-ID")} />
      </div>

      <Card soft className="flex flex-wrap items-end gap-3">
        <label className="block">
          <Label>Bulan</Label>
          <Select className="w-40" value={month} onChange={(e) => { setMonth(Number(e.target.value)); setPage(1); }}>
            <option value={0}>Semua bulan</option>
            {DAFTAR_BULAN.map((m) => <option key={m.value} value={m.value}>{m.label}</option>)}
          </Select>
        </label>
        <label className="block">
          <Label>Tahun</Label>
          <Select className="w-32" value={year} onChange={(e) => { setYear(Number(e.target.value)); setPage(1); }}>
            {tahunPilihan().map((y) => <option key={y} value={y}>{y}</option>)}
          </Select>
        </label>
        {can("expense.create") ? (
          <Button variant="primary" className="ml-auto" onClick={() => { setEditRow(null); setFormOpen(true); }}>+ Tambah pengeluaran</Button>
        ) : null}
      </Card>

      <DataTable
        columns={columns}
        rows={list.items}
        loading={list.loading}
        error={list.error}
        meta={list.meta}
        onPageChange={setPage}
        onPerPageChange={(n) => { setPerPage(n); setPage(1); }}
        onRetry={() => void list.mutate()}
        emptyTitle="Belum ada pengeluaran"
      />

      <ExpenseForm
        open={formOpen}
        edit={editRow}
        outletId={id}
        fundingSources={balances.data?.funding_sources ?? []}
        onClose={() => { setFormOpen(false); setEditRow(null); }}
        onSaved={() => {
          void list.mutate();
          void balances.mutate();
          setNotice(editRow ? "Pengeluaran diperbarui, saldo ikut dikoreksi." : "Pengeluaran tersimpan dan saldo terpotong.");
        }}
      />
    </div>
  );
}

function ExpenseForm({
  open, edit, outletId, fundingSources, onClose, onSaved,
}: {
  open: boolean;
  edit: ExpenseRow | null;
  outletId: number;
  fundingSources: FundingSource[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const [fundingId, setFundingId] = useState("");
  const [expenseDate, setExpenseDate] = useState(tanggalInput());
  const [amount, setAmount] = useState(0);
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    if (edit) {
      setAmount(edit.amount);
      setNote(edit.note ?? "");
      setExpenseDate(tanggalInput(edit.expense_date));
      const dipakai = fundingSources.find((f) => f.name === edit.funding_name);
      setFundingId(dipakai ? String(dipakai.id) : "");
      return;
    }
    setAmount(0);
    setNote("");
    setExpenseDate(tanggalInput());
    const cash = fundingSources.find((f) => f.kind === "cash_drawer");
    setFundingId(cash ? String(cash.id) : "");
  }, [open, edit, fundingSources]);

  async function submit() {
    setError("");
    if (amount <= 0) return setError("Nominal wajib diisi.");
    setSaving(true);
    try {
      await api(edit ? `/expenses/${edit.id}` : "/expenses", {
        method: edit ? "PUT" : "POST",
        body: {
          outlet_id: outletId,
          funding_source_id: fundingId ? Number(fundingId) : null,
          expense_date: expenseDate,
          amount,
          note: note || null,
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

  const terpilih = fundingSources.find((f) => String(f.id) === fundingId);

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={edit ? "Edit pengeluaran" : "Tambah pengeluaran"}
      description="Pengeluaran memotong saldo platform yang dipilih."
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
          <Label>Tanggal pengeluaran</Label>
          <Input type="date" value={expenseDate} onChange={(e) => setExpenseDate(e.target.value)} />
        </label>
        <label className="block">
          <Label>Nominal</Label>
          <MoneyInput value={amount} onValueChange={setAmount} />
        </label>
      </div>

      <label className="block">
        <Label hint={terpilih ? `Saldo: ${terpilih.balance.toLocaleString("id-ID")}` : undefined}>Sumber dana</Label>
        <Select value={fundingId} onChange={(e) => setFundingId(e.target.value)}>
          {fundingSources.map((f) => (
            <option key={f.id} value={f.id}>{f.name}</option>
          ))}
        </Select>
      </label>

      <label className="block">
        <Label>Keterangan</Label>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} placeholder="Listrik, bensin, ATK…" />
      </label>
    </Modal>
  );
}
