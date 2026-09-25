"use client";

import { use, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { buildQuery, useData, useList } from "@/lib/hooks";
import { jam, rupiah, tanggalSingkat } from "@/lib/format";
import { useAuth } from "@/lib/auth";
import type { AdjustmentRow, FundingSource } from "@/lib/types";
import { OutletSwitcher } from "@/components/OutletNav";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Input, KpiTile, Label, Modal, MoneyInput, Select, StatusPill, Textarea } from "@/components/ui";

type BalancesResponse = { funding_sources: FundingSource[] };

export default function AmbilSaldoOutletPage({ params }: { params: Promise<{ outletId: string }> }) {
  const { outletId } = use(params);
  const id = Number(outletId);
  const { can } = useAuth();

  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(15);
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [mode, setMode] = useState<"deposit" | "withdrawal" | null>(null);
  const [notice, setNotice] = useState("");

  const query = buildQuery({ page, per_page: perPage, date_from: dateFrom, date_to: dateTo });
  const list = useList<AdjustmentRow[]>(`/outlets/${id}/balance-adjustments${query}`);
  const balances = useData<BalancesResponse>(`/outlets/${id}/balances`);

  const totalDeposit = Number(list.extra?.total_deposit ?? 0);
  const totalWithdrawal = Number(list.extra?.total_withdrawal ?? 0);
  const balancing = Number(list.extra?.balancing ?? 0);

  const columns: Column<AdjustmentRow>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{(page - 1) * perPage + i + 1}</span>, width: "56px" },
    {
      header: "User",
      cell: (row) => (
        <div>
          <p className="text-sm font-medium">{row.created_by_name ?? "-"}</p>
          <p className="text-sm text-faint">{tanggalSingkat(row.occurred_at)} · {jam(row.occurred_at)}</p>
        </div>
      ),
    },
    { header: "Sumber dana", cell: (row) => <span className="text-sm">{row.funding_name}</span> },
    {
      header: "Jenis",
      cell: (row) => (
        <StatusPill tone={row.kind === "deposit" ? "ok" : "warn"}>
          {row.kind === "deposit" ? "Tambah saldo" : "Ambil saldo"}
        </StatusPill>
      ),
    },
    {
      header: "Saldo awal",
      align: "right",
      cell: (row) => <span className="num text-sm text-dim">{(row.entries[0]?.balance_before ?? 0).toLocaleString("id-ID")}</span>,
    },
    { header: "Nominal", align: "right", cell: (row) => <span className="num text-sm">{rupiah(row.amount)}</span> },
    { header: "Admin", align: "right", cell: (row) => <span className="num text-sm text-dim">{rupiah(row.admin_amount)}</span> },
    {
      header: "Saldo akhir",
      align: "right",
      cell: (row) => <span className="num text-sm">{(row.entries[0]?.balance_after ?? 0).toLocaleString("id-ID")}</span>,
    },
    { header: "Keterangan", cell: (row) => <span className="text-sm text-dim">{row.note ?? "-"}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) =>
        can("balance_adjustment.withdraw_delete") ? (
          <Button
            variant="danger"
            className="px-2.5 py-1 text-sm"
            onClick={async () => {
              if (!window.confirm("Batalkan pencatatan ini? Saldo akan dikembalikan.")) return;
              try {
                await api(`/balance-adjustments/${row.document_id}`, { method: "DELETE" });
                setNotice("Pencatatan dibatalkan.");
                void list.mutate();
                void balances.mutate();
              } catch (err) {
                setNotice(err instanceof Error ? err.message : "Gagal membatalkan");
              }
            }}
          >
            Hapus
          </Button>
        ) : <span className="text-sm text-faint">—</span>,
    },
  ];

  return (
    <div className="space-y-5">
      <OutletSwitcher basePath="/ambil-saldo" outletId={id} />
      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <div className="grid gap-3 sm:grid-cols-3">
        <KpiTile label="Total Penambahan" value={rupiah(totalDeposit)} tone="profit" />
        <KpiTile label="Total Pengurangan" value={rupiah(totalWithdrawal)} hint="Nominal + biaya admin" tone="loss" />
        <KpiTile label="Balancing" value={rupiah(balancing)} hint="Penambahan − pengurangan" tone={balancing >= 0 ? "profit" : "loss"} />
      </div>

      <Card soft className="flex flex-wrap items-end gap-3">
        <label className="block">
          <Label>Tanggal awal</Label>
          <Input type="date" className="w-44" value={dateFrom} onChange={(e) => { setDateFrom(e.target.value); setPage(1); }} />
        </label>
        <label className="block">
          <Label>Tanggal akhir</Label>
          <Input type="date" className="w-44" value={dateTo} onChange={(e) => { setDateTo(e.target.value); setPage(1); }} />
        </label>
        <Button variant="ghost" onClick={() => { setDateFrom(""); setDateTo(""); setPage(1); }}>Reset</Button>
        <div className="ml-auto flex gap-2">
          {can("balance_adjustment.deposit_create") ? <Button variant="primary" onClick={() => setMode("deposit")}>Tambah saldo</Button> : null}
          {can("balance_adjustment.withdraw_create") ? <Button onClick={() => setMode("withdrawal")}>Ambil saldo</Button> : null}
        </div>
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
        emptyTitle="Belum ada pencatatan saldo"
      />

      <AdjustmentModal
        mode={mode}
        outletId={id}
        fundingSources={balances.data?.funding_sources ?? []}
        onClose={() => setMode(null)}
        onSaved={() => { void list.mutate(); void balances.mutate(); setNotice("Pencatatan saldo tersimpan."); }}
      />
    </div>
  );
}

function AdjustmentModal({
  mode, outletId, fundingSources, onClose, onSaved,
}: {
  mode: "deposit" | "withdrawal" | null;
  outletId: number;
  fundingSources: FundingSource[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const [fundingId, setFundingId] = useState("");
  const [amount, setAmount] = useState(0);
  const [adminAmount, setAdminAmount] = useState(0);
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!mode) return;
    setError("");
    setFundingId("");
    setAmount(0);
    setAdminAmount(0);
    setNote("");
  }, [mode]);

  async function submit() {
    setError("");
    if (!fundingId) return setError("Platform wajib dipilih.");
    if (amount <= 0) return setError("Nominal wajib diisi.");

    setSaving(true);
    try {
      await api("/balance-adjustments", {
        method: "POST",
        body: {
          outlet_id: outletId,
          funding_source_id: Number(fundingId),
          kind: mode,
          amount,
          admin_amount: mode === "withdrawal" ? adminAmount : 0,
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
      open={mode !== null}
      onClose={onClose}
      title={mode === "deposit" ? "Tambah saldo" : "Ambil saldo"}
      description={mode === "deposit" ? "Menambah saldo pada satu platform." : "Mengurangi saldo pada satu platform."}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}

      <label className="block">
        <Label hint={terpilih ? `Saldo: ${terpilih.balance.toLocaleString("id-ID")}` : undefined}>Dari platform</Label>
        <Select value={fundingId} onChange={(e) => setFundingId(e.target.value)}>
          <option value="">Pilih platform</option>
          {fundingSources.map((f) => (
            <option key={f.id} value={f.id}>{f.name}</option>
          ))}
        </Select>
      </label>

      <label className="block">
        <Label>Nominal</Label>
        <MoneyInput value={amount} onValueChange={setAmount} />
      </label>

      {mode === "withdrawal" ? (
        <label className="block">
          <Label>Admin</Label>
          <MoneyInput value={adminAmount} onValueChange={setAdminAmount} />
        </label>
      ) : null}

      <label className="block">
        <Label hint="opsional">Keterangan</Label>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} />
      </label>
    </Modal>
  );
}
