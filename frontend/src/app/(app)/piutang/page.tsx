"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { buildQuery, useData, useList } from "@/lib/hooks";
import { rupiah, tanggalInput, tanggalSingkat } from "@/lib/format";
import { useAuth } from "@/lib/auth";
import type { Customer, DebtRow, FundingSource, Outlet } from "@/lib/types";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Input, KpiTile, Label, Modal, MoneyInput, SectionTitle, Select, StatusPill, Textarea, Toggle } from "@/components/ui";

type BalancesResponse = { funding_sources: FundingSource[] };

export default function PiutangPage() {
  const { can } = useAuth();
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(15);
  const [status, setStatus] = useState("");
  const [outletId, setOutletId] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [payTarget, setPayTarget] = useState<DebtRow | null>(null);
  const [notice, setNotice] = useState("");

  const list = useList<DebtRow[]>(`/debts${buildQuery({ page, per_page: perPage, status, outlet_id: outletId })}`);
  const outlets = useData<Outlet[]>("/outlets");
  const totalUnpaid = Number(list.extra?.total_unpaid ?? 0);

  const columns: Column<DebtRow>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{(page - 1) * perPage + i + 1}</span>, width: "56px" },
    {
      header: "Status",
      cell: (row) => <StatusPill tone={row.status === "paid" ? "ok" : "warn"}>{row.status === "paid" ? "Lunas" : "Belum lunas"}</StatusPill>,
    },
    {
      header: "Pelanggan",
      cell: (row) => (
        <div>
          <p className="text-sm font-medium">{row.customer_name}</p>
          <p className="text-sm text-faint">{row.outlet_name} · {tanggalSingkat(row.borrowed_at)}</p>
        </div>
      ),
    },
    { header: "Keterangan", cell: (row) => <span className="text-sm text-dim">{row.description ?? "-"}</span> },
    {
      header: "Catat pengeluaran",
      align: "center",
      cell: (row) => <span className="text-sm text-dim">{row.record_as_expense ? "Ya" : "Tidak"}</span>,
    },
    { header: "Rekening", cell: (row) => <span className="text-sm">{row.funding_name}</span> },
    {
      header: "Saldo awal",
      align: "right",
      cell: (row) => <span className="num text-sm text-dim">{(row.entries[0]?.balance_before ?? 0).toLocaleString("id-ID")}</span>,
    },
    {
      header: "Saldo akhir",
      align: "right",
      cell: (row) => <span className="num text-sm text-dim">{(row.entries[0]?.balance_after ?? 0).toLocaleString("id-ID")}</span>,
    },
    { header: "Nominal", align: "right", cell: (row) => <span className="num text-sm font-semibold">{rupiah(row.amount)}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => (
        <div className="flex flex-wrap justify-center gap-1.5">
          {row.status === "unpaid" && can("debt.update_status") ? (
            <Button variant="primary" className="px-2.5 py-1 text-sm" onClick={() => setPayTarget(row)}>Lunasi</Button>
          ) : null}
          {can("debt.wa_reminder") && row.customer_whatsapp ? (
            <Button
              variant="ghost"
              className="px-2.5 py-1 text-sm"
              onClick={() => {
                const pesan = `Halo ${row.customer_name}, mengingatkan hutang sebesar ${rupiah(row.amount)} tertanggal ${tanggalSingkat(row.borrowed_at)}. Terima kasih.`;
                window.open(`https://wa.me/${row.customer_whatsapp!.replace(/\D/g, "")}?text=${encodeURIComponent(pesan)}`, "_blank");
              }}
            >
              Tagih WA
            </Button>
          ) : null}
        </div>
      ),
    },
  ];

  return (
    <div className="space-y-5">
      <SectionTitle
        title="Catat Hutang"
        description="Hutang pelanggan memotong saldo saat dicatat, dan mengembalikannya saat lunas."
        action={can("debt.create") ? <Button variant="primary" onClick={() => setFormOpen(true)}>+ Hutang baru</Button> : undefined}
      />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <div className="grid gap-3 sm:grid-cols-2">
        <KpiTile label="Total Hutang Belum Lunas" value={rupiah(totalUnpaid)} tone="loss" />
        <KpiTile label="Jumlah Catatan" value={(list.meta?.total ?? 0).toLocaleString("id-ID")} />
      </div>

      <Card soft className="flex flex-wrap items-end gap-3">
        <label className="block">
          <Label>Cabang</Label>
          <Select className="w-48" value={outletId} onChange={(e) => { setOutletId(e.target.value); setPage(1); }}>
            <option value="">Semua cabang</option>
            {(outlets.data ?? []).map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </Select>
        </label>
        <label className="block">
          <Label>Status</Label>
          <Select className="w-44" value={status} onChange={(e) => { setStatus(e.target.value); setPage(1); }}>
            <option value="">Semua status</option>
            <option value="unpaid">Belum lunas</option>
            <option value="paid">Sudah lunas</option>
          </Select>
        </label>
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
        emptyTitle="Belum ada catatan hutang"
      />

      <DebtForm open={formOpen} onClose={() => setFormOpen(false)} onSaved={() => { void list.mutate(); setNotice("Hutang tercatat dan saldo terpotong."); }} />

      <PayDebtModal
        target={payTarget}
        onClose={() => setPayTarget(null)}
        onSaved={() => { void list.mutate(); setPayTarget(null); setNotice("Hutang lunas, saldo dikembalikan."); }}
      />
    </div>
  );
}

function DebtForm({ open, onClose, onSaved }: { open: boolean; onClose: () => void; onSaved: () => void }) {
  const outlets = useData<Outlet[]>("/outlets");
  const customers = useData<Customer[]>("/customers");
  const [outletId, setOutletId] = useState("");
  const [customerId, setCustomerId] = useState("");
  const [fundingId, setFundingId] = useState("");
  const [borrowedAt, setBorrowedAt] = useState(tanggalInput());
  const [amount, setAmount] = useState(0);
  const [description, setDescription] = useState("");
  const [recordAsExpense, setRecordAsExpense] = useState(false);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const balances = useData<BalancesResponse>(outletId ? `/outlets/${outletId}/balances` : null);

  useEffect(() => {
    if (!open) return;
    setError("");
    setOutletId("");
    setCustomerId("");
    setFundingId("");
    setAmount(0);
    setDescription("");
    setRecordAsExpense(false);
    setBorrowedAt(tanggalInput());
  }, [open]);

  useEffect(() => {
    const cash = balances.data?.funding_sources.find((f) => f.kind === "cash_drawer");
    setFundingId(cash ? String(cash.id) : "");
  }, [balances.data]);

  async function submit() {
    setError("");
    if (!outletId) return setError("Cabang wajib dipilih.");
    if (!customerId) return setError("Pelanggan wajib dipilih.");
    if (amount <= 0) return setError("Nominal wajib diisi.");

    setSaving(true);
    try {
      await api("/debts", {
        method: "POST",
        body: {
          outlet_id: Number(outletId),
          customer_id: Number(customerId),
          funding_source_id: fundingId ? Number(fundingId) : null,
          borrowed_at: borrowedAt,
          amount,
          description: description || null,
          record_as_expense: recordAsExpense,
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
      title="Hutang baru"
      description="Uang keluar dari sumber dana yang dipilih saat hutang dicatat."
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
          <Label>Cabang</Label>
          <Select value={outletId} onChange={(e) => setOutletId(e.target.value)}>
            <option value="">Pilih cabang</option>
            {(outlets.data ?? []).map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </Select>
        </label>
        <label className="block">
          <Label>Tanggal peminjaman</Label>
          <Input type="date" value={borrowedAt} onChange={(e) => setBorrowedAt(e.target.value)} />
        </label>
      </div>

      <label className="block">
        <Label>Pelanggan</Label>
        <Select value={customerId} onChange={(e) => setCustomerId(e.target.value)}>
          <option value="">Pilih pelanggan</option>
          {(customers.data ?? []).map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
        </Select>
      </label>

      <div className="grid gap-4 sm:grid-cols-2">
        <label className="block">
          <Label>Nominal</Label>
          <MoneyInput value={amount} onValueChange={setAmount} />
        </label>
        <label className="block">
          <Label>Diambil dari</Label>
          <Select value={fundingId} onChange={(e) => setFundingId(e.target.value)} disabled={!outletId}>
            {(balances.data?.funding_sources ?? []).map((f) => (
              <option key={f.id} value={f.id}>{f.name} — {rupiah(f.balance)}</option>
            ))}
          </Select>
        </label>
      </div>

      <label className="block">
        <Label hint="opsional">Deskripsi</Label>
        <Textarea value={description} onChange={(e) => setDescription(e.target.value)} />
      </label>

      <div className="flex items-center justify-between gap-3 rounded-[14px] border border-white/10 px-3.5 py-3">
        <div>
          <p className="text-sm">Catat sebagai pengeluaran di buku kas?</p>
          <p className="text-sm text-faint">Dianggap beban sampai hutang dilunasi.</p>
        </div>
        <Toggle checked={recordAsExpense} onChange={setRecordAsExpense} label="Catat sebagai pengeluaran" />
      </div>
    </Modal>
  );
}

function PayDebtModal({ target, onClose, onSaved }: { target: DebtRow | null; onClose: () => void; onSaved: () => void }) {
  const [fundingId, setFundingId] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const balances = useData<BalancesResponse>(target ? `/outlets/${target.outlet_id}/balances` : null);

  useEffect(() => {
    if (!target) return;
    setError("");
    const cash = balances.data?.funding_sources.find((f) => f.name === target.funding_name);
    setFundingId(cash ? String(cash.id) : "");
  }, [target, balances.data]);

  async function submit() {
    if (!target) return;
    setSaving(true);
    setError("");
    try {
      await api(`/debts/${target.id}/payment`, {
        method: "POST",
        body: { funding_source_id: fundingId ? Number(fundingId) : null },
      });
      onSaved();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal melunasi");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      open={target !== null}
      onClose={onClose}
      title="Lunasi hutang"
      description={target ? `${target.customer_name} · ${rupiah(target.amount)}` : undefined}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Tandai lunas</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}
      <label className="block">
        <Label hint="uang masuk ke platform ini">Diterima di</Label>
        <Select value={fundingId} onChange={(e) => setFundingId(e.target.value)}>
          {(balances.data?.funding_sources ?? []).map((f) => (
            <option key={f.id} value={f.id}>{f.name} — {rupiah(f.balance)}</option>
          ))}
        </Select>
      </label>
    </Modal>
  );
}
