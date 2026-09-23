"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { buildQuery, useData, useList } from "@/lib/hooks";
import { DAFTAR_BULAN, namaBulan, rupiah, tahunPilihan, tanggalSingkat } from "@/lib/format";
import type { FundingSource, Outlet, PayrollRow, StaffOption } from "@/lib/types";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, EmptyState, KpiTile, Label, Modal, MoneyInput, SectionTitle, Select, StatusPill, Textarea, Toggle } from "@/components/ui";

type Summary = { total_month: number; total_year: number; paid_count: number; pending_count: number };
type BalancesResponse = { funding_sources: FundingSource[] };

export default function PenggajianPage() {
  const { me } = useAuth();
  const boleh = me ? me.user.role === "owner" || me.user.role === "supervisor" : true;
  const now = new Date();
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(15);
  const [year, setYear] = useState(now.getFullYear());
  const [month, setMonth] = useState(now.getMonth() + 1);
  const [outletId, setOutletId] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [editRow, setEditRow] = useState<PayrollRow | null>(null);
  const [payTarget, setPayTarget] = useState<PayrollRow | null>(null);
  const [notice, setNotice] = useState("");

  const summary = useData<Summary>(boleh ? `/payrolls/summary${buildQuery({ year, month })}` : null);
  const list = useList<PayrollRow[]>(boleh ? `/payrolls${buildQuery({ page, per_page: perPage, year, month, outlet_id: outletId })}` : null);
  const outlets = useData<Outlet[]>("/outlets");

  function refresh() {
    void list.mutate();
    void summary.mutate();
  }

  async function ubahStatus(row: PayrollRow, status: "paid" | "pending", fundingSourceId?: number) {
    try {
      await api(`/payrolls/${row.id}/status`, {
        method: "PATCH",
        body: { status, funding_source_id: fundingSourceId ?? null },
      });
      setNotice(status === "paid" ? "Gaji ditandai dibayar dan saldo terpotong." : "Status dikembalikan ke pending, saldo dikembalikan.");
      refresh();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal mengubah status");
    }
  }

  const columns: Column<PayrollRow>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{(page - 1) * perPage + i + 1}</span>, width: "56px" },
    {
      header: "Pegawai",
      cell: (row) => (
        <div>
          <p className="text-sm font-medium">{row.user_name}</p>
          <p className="text-sm text-faint">{row.outlet_name}</p>
        </div>
      ),
    },
    { header: "Periode", cell: (row) => <span className="text-sm">{namaBulan(row.period_month)} {row.period_year}</span> },
    { header: "Gaji pokok", align: "right", cell: (row) => <span className="num text-sm">{rupiah(row.base_salary)}</span> },
    { header: "Tunjangan", align: "right", cell: (row) => <span className="num text-sm text-dim">{rupiah(row.allowance)}</span> },
    { header: "Potongan", align: "right", cell: (row) => <span className="num text-sm text-dim">{rupiah(row.deduction)}</span> },
    { header: "Total gaji", align: "right", cell: (row) => <span className="num text-sm font-semibold">{rupiah(row.total_salary)}</span> },
    { header: "Tanggal bayar", cell: (row) => <span className="text-sm text-dim">{row.paid_at ? tanggalSingkat(row.paid_at) : "-"}</span> },
    {
      header: "Status",
      cell: (row) => <StatusPill tone={row.status === "paid" ? "ok" : "warn"}>{row.status === "paid" ? "Dibayar" : "Pending"}</StatusPill>,
    },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => (
        <div className="flex flex-wrap justify-center gap-1.5">
          {row.status === "pending" ? (
            <Button variant="primary" className="px-2.5 py-1 text-sm" onClick={() => setPayTarget(row)}>Bayar</Button>
          ) : (
            <Button variant="ghost" className="px-2.5 py-1 text-sm" onClick={() => void ubahStatus(row, "pending")}>Batalkan</Button>
          )}
          {row.status === "pending" ? (
            <Button variant="ghost" className="px-2.5 py-1 text-sm" onClick={() => { setEditRow(row); setFormOpen(true); }}>Edit</Button>
          ) : null}
          <Button
            variant="danger"
            className="px-2.5 py-1 text-sm"
            onClick={async () => {
              if (!window.confirm("Hapus data penggajian ini?")) return;
              try {
                await api(`/payrolls/${row.id}`, { method: "DELETE" });
                setNotice("Penggajian dihapus.");
                refresh();
              } catch (err) {
                setNotice(err instanceof Error ? err.message : "Gagal menghapus");
              }
            }}
          >
            Hapus
          </Button>
        </div>
      ),
    },
  ];

  if (!boleh) {
    return (
      <div className="space-y-5">
        <SectionTitle title="Penggajian Karyawan" description="Kelola gaji pegawai seluruh cabang." />
        <Card>
          <EmptyState
            title="Kamu tidak punya akses ke penggajian"
            description="Data gaji hanya bisa dilihat pemilik usaha dan supervisor. Hubungi pemilik usaha bila kamu memang perlu mengaksesnya."
          />
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-5">
      <SectionTitle
        title="Penggajian Karyawan"
        description="Kelola gaji pegawai seluruh cabang."
        action={<Button variant="primary" onClick={() => setFormOpen(true)}>+ Tambah penggajian</Button>}
      />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <KpiTile label="Total gaji bulan ini" value={rupiah(summary.data?.total_month ?? 0)} />
        <KpiTile label="Total gaji tahun ini" value={rupiah(summary.data?.total_year ?? 0)} />
        <KpiTile label="Pegawai dibayar" value={(summary.data?.paid_count ?? 0).toLocaleString("id-ID")} tone="profit" />
        <KpiTile label="Pegawai pending" value={(summary.data?.pending_count ?? 0).toLocaleString("id-ID")} tone="loss" />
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
        <label className="block">
          <Label>Toko</Label>
          <Select className="w-48" value={outletId} onChange={(e) => { setOutletId(e.target.value); setPage(1); }}>
            <option value="">Semua toko</option>
            {(outlets.data ?? []).map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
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
        emptyTitle="Belum ada data penggajian"
      />

      <PayrollForm
        open={formOpen}
        edit={editRow}
        onClose={() => { setFormOpen(false); setEditRow(null); }}
        onSaved={() => { refresh(); setNotice(editRow ? "Penggajian diperbarui." : "Penggajian tersimpan."); }}
      />
      <PayModal target={payTarget} onClose={() => setPayTarget(null)} onConfirm={(fundingId) => { if (payTarget) void ubahStatus(payTarget, "paid", fundingId); setPayTarget(null); }} />
    </div>
  );
}

function PayrollForm({
  open, edit, onClose, onSaved,
}: {
  open: boolean;
  edit: PayrollRow | null;
  onClose: () => void;
  onSaved: () => void;
}) {
  const now = new Date();
  const outlets = useData<Outlet[]>("/outlets");
  const [outletId, setOutletId] = useState("");
  const [userId, setUserId] = useState("");
  const [periodYear, setPeriodYear] = useState(now.getFullYear());
  const [periodMonth, setPeriodMonth] = useState(now.getMonth() + 1);
  const [baseSalary, setBaseSalary] = useState(0);
  const [allowance, setAllowance] = useState(0);
  const [deduction, setDeduction] = useState(0);
  const [recordAsExpense, setRecordAsExpense] = useState(true);
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const staff = useData<StaffOption[]>(outletId ? `/outlets/${outletId}/users` : null);

  useEffect(() => {
    if (!open) return;
    setError("");
    if (edit) {
      setOutletId(String(edit.outlet_id));
      setUserId(String(edit.user_id));
      setPeriodYear(edit.period_year);
      setPeriodMonth(edit.period_month);
      setBaseSalary(edit.base_salary);
      setAllowance(edit.allowance);
      setDeduction(edit.deduction);
      setRecordAsExpense(edit.record_as_expense);
      setNote(edit.note ?? "");
      return;
    }
    setOutletId("");
    setUserId("");
    setBaseSalary(0);
    setAllowance(0);
    setDeduction(0);
    setRecordAsExpense(true);
    setNote("");
  }, [open, edit]);

  async function submit() {
    setError("");
    if (!outletId || !userId) return setError("Toko dan pegawai wajib dipilih.");
    if (baseSalary + allowance - deduction <= 0) return setError("Total gaji harus lebih dari nol.");

    setSaving(true);
    try {
      await api(edit ? `/payrolls/${edit.id}` : "/payrolls", {
        method: edit ? "PUT" : "POST",
        body: {
          outlet_id: Number(outletId),
          user_id: Number(userId),
          period_year: periodYear,
          period_month: periodMonth,
          base_salary: baseSalary,
          allowance,
          deduction,
          record_as_expense: recordAsExpense,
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

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={edit ? "Edit penggajian" : "Tambah penggajian"}
      description="Gaji dicatat sebagai pending dulu, lalu ditandai dibayar saat uang benar-benar keluar."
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
          <Label>Toko</Label>
          <Select value={outletId} onChange={(e) => { setOutletId(e.target.value); setUserId(""); }}>
            <option value="">Pilih toko</option>
            {(outlets.data ?? []).map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </Select>
        </label>
        <label className="block">
          <Label>Pegawai</Label>
          <Select value={userId} onChange={(e) => setUserId(e.target.value)} disabled={!outletId}>
            <option value="">Pilih pegawai</option>
            {(staff.data ?? []).map((s) => <option key={s.id} value={s.id}>{s.full_name}</option>)}
          </Select>
        </label>
        <label className="block">
          <Label>Bulan periode</Label>
          <Select value={periodMonth} onChange={(e) => setPeriodMonth(Number(e.target.value))}>
            {DAFTAR_BULAN.map((m) => <option key={m.value} value={m.value}>{m.label}</option>)}
          </Select>
        </label>
        <label className="block">
          <Label>Tahun periode</Label>
          <Select value={periodYear} onChange={(e) => setPeriodYear(Number(e.target.value))}>
            {tahunPilihan().map((y) => <option key={y} value={y}>{y}</option>)}
          </Select>
        </label>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <label className="block">
          <Label>Gaji pokok</Label>
          <MoneyInput value={baseSalary} onValueChange={setBaseSalary} />
        </label>
        <label className="block">
          <Label>Tunjangan</Label>
          <MoneyInput value={allowance} onValueChange={setAllowance} />
        </label>
        <label className="block">
          <Label>Potongan</Label>
          <MoneyInput value={deduction} onValueChange={setDeduction} />
        </label>
      </div>

      <div className="rounded-[14px] border border-white/10 px-3.5 py-3">
        <div className="flex items-baseline justify-between">
          <span className="text-sm text-dim">Total gaji</span>
          <span className="num text-lg font-semibold">{rupiah(baseSalary + allowance - deduction)}</span>
        </div>
      </div>

      <div className="flex items-center justify-between gap-3 rounded-[14px] border border-white/10 px-3.5 py-3">
        <div>
          <p className="text-sm">Catat sebagai pengeluaran</p>
          <p className="text-sm text-faint">Saat ditandai dibayar, saldo akan terpotong dan masuk buku kas.</p>
        </div>
        <Toggle checked={recordAsExpense} onChange={setRecordAsExpense} label="Catat sebagai pengeluaran" />
      </div>

      <label className="block">
        <Label hint="opsional">Keterangan</Label>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} />
      </label>
    </Modal>
  );
}

function PayModal({ target, onClose, onConfirm }: { target: PayrollRow | null; onClose: () => void; onConfirm: (fundingId?: number) => void }) {
  const [fundingId, setFundingId] = useState("");
  const balances = useData<BalancesResponse>(target ? `/outlets/${target.outlet_id}/balances` : null);

  useEffect(() => {
    if (!target) return;
    const cash = balances.data?.funding_sources.find((f) => f.kind === "cash_drawer");
    setFundingId(cash ? String(cash.id) : "");
  }, [target, balances.data]);

  return (
    <Modal
      open={target !== null}
      onClose={onClose}
      title="Tandai gaji dibayar"
      description={target ? `${target.user_name} · ${namaBulan(target.period_month)} ${target.period_year}` : undefined}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => onConfirm(fundingId ? Number(fundingId) : undefined)}>Konfirmasi bayar</Button>
        </>
      }
    >
      <div className="rounded-[14px] border border-white/10 px-3.5 py-3">
        <div className="flex items-baseline justify-between">
          <span className="text-sm text-dim">Total dibayar</span>
          <span className="num text-lg font-semibold">{rupiah(target?.total_salary ?? 0)}</span>
        </div>
      </div>

      {target?.record_as_expense ? (
        <label className="block">
          <Label>Diambil dari</Label>
          <Select value={fundingId} onChange={(e) => setFundingId(e.target.value)}>
            {(balances.data?.funding_sources ?? []).map((f) => (
              <option key={f.id} value={f.id}>{f.name} — {rupiah(f.balance)}</option>
            ))}
          </Select>
        </label>
      ) : (
        <Alert tone="info">Penggajian ini tidak dicatat sebagai pengeluaran, jadi saldo tidak terpotong.</Alert>
      )}
    </Modal>
  );
}
