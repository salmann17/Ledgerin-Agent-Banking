"use client";

import { use, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { buildQuery, useData, useList } from "@/lib/hooks";
import { jam, rupiah, tanggalSingkat } from "@/lib/format";
import { useAuth } from "@/lib/auth";
import type { FundingSource, Outlet, TransferRow } from "@/lib/types";
import { OutletSwitcher } from "@/components/OutletNav";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Input, KpiTile, Label, Modal, MoneyInput, Select, StatusPill, Textarea } from "@/components/ui";

type BalancesResponse = { funding_sources: FundingSource[] };

export default function PindahSaldoOutletPage({ params }: { params: Promise<{ outletId: string }> }) {
  const { outletId } = use(params);
  const id = Number(outletId);
  const { can } = useAuth();

  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(15);
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [mode, setMode] = useState<"internal" | "cross" | null>(null);
  const [notice, setNotice] = useState("");

  const query = buildQuery({ page, per_page: perPage, date_from: dateFrom, date_to: dateTo });
  const list = useList<TransferRow[]>(`/outlets/${id}/balance-transfers${query}`);
  const balances = useData<BalancesResponse>(`/outlets/${id}/balances`);
  const totalAmount = Number(list.extra?.total_amount ?? 0);

  const columns: Column<TransferRow>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{(page - 1) * perPage + i + 1}</span>, width: "56px" },
    {
      header: "User pemindah",
      cell: (row) => (
        <div>
          <p className="text-sm font-medium">{row.moved_by_name ?? "-"}</p>
          <p className="text-sm text-faint">{tanggalSingkat(row.occurred_at)} · {jam(row.occurred_at)}</p>
        </div>
      ),
    },
    {
      header: "Lintas cabang",
      cell: (row) =>
        row.is_cross_outlet ? (
          <div>
            <StatusPill tone="warn">Lintas cabang</StatusPill>
            <p className="mt-1 text-sm text-faint">{row.from_outlet_name} → {row.to_outlet_name}</p>
          </div>
        ) : <StatusPill tone="muted">Internal</StatusPill>,
    },
    { header: "Platform", cell: (row) => <span className="text-sm">{row.from_funding_name} → {row.to_funding_name}</span> },
    {
      header: "Saldo pengirim",
      align: "right",
      cell: (row) => {
        const e = row.entries.find((x) => x.delta < 0);
        return e ? <span className="num text-sm text-dim">{e.balance_before.toLocaleString("id-ID")} → {e.balance_after.toLocaleString("id-ID")}</span> : <span className="text-sm">-</span>;
      },
    },
    {
      header: "Saldo penerima",
      align: "right",
      cell: (row) => {
        const e = row.entries.find((x) => x.delta > 0);
        return e ? <span className="num text-sm text-dim">{e.balance_before.toLocaleString("id-ID")} → {e.balance_after.toLocaleString("id-ID")}</span> : <span className="text-sm">-</span>;
      },
    },
    { header: "Nominal", align: "right", cell: (row) => <span className="num text-sm">{rupiah(row.amount)}</span> },
    {
      header: "Operasional",
      cell: (row) => (
        <span className="text-sm text-dim">
          {row.operational_borne_by === "none" ? "Tidak ada" : `${rupiah(row.admin_amount)} · ${row.operational_borne_by === "sender" ? "pengirim" : "penerima"}`}
        </span>
      ),
    },
    { header: "Keterangan", cell: (row) => <span className="text-sm text-dim">{row.note ?? "-"}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) =>
        can("balance_transfer.delete") ? (
          <Button
            variant="danger"
            className="px-2.5 py-1 text-sm"
            onClick={async () => {
              if (!window.confirm("Batalkan pemindahan ini? Saldo kedua platform dikembalikan.")) return;
              try {
                await api(`/balance-transfers/${row.document_id}`, { method: "DELETE" });
                setNotice("Pemindahan dibatalkan.");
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
      <OutletSwitcher basePath="/pindah-saldo" outletId={id} />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        <KpiTile label="Total Pemindahan" value={rupiah(totalAmount)} hint="Pada rentang filter aktif" />
        <KpiTile label="Jumlah Transaksi" value={(list.meta?.total ?? 0).toLocaleString("id-ID")} />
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
        <div className="ml-auto flex flex-wrap gap-2">
          {can("balance_transfer.create") ? <Button variant="primary" onClick={() => setMode("internal")}>Pemindahan internal</Button> : null}
          {can("balance_transfer.cross_outlet") ? <Button onClick={() => setMode("cross")}>Pemindahan lintas cabang</Button> : null}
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
        emptyTitle="Belum ada pemindahan saldo"
      />

      <TransferModal
        mode={mode}
        outletId={id}
        fundingSources={balances.data?.funding_sources ?? []}
        onClose={() => setMode(null)}
        onSaved={() => { void list.mutate(); void balances.mutate(); setNotice("Pemindahan saldo tersimpan."); }}
      />
    </div>
  );
}

function TransferModal({
  mode, outletId, fundingSources, onClose, onSaved,
}: {
  mode: "internal" | "cross" | null;
  outletId: number;
  fundingSources: FundingSource[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const { data: outlets } = useData<Outlet[]>("/outlets");
  const [toOutletId, setToOutletId] = useState<string>("");
  const [fromFundingId, setFromFundingId] = useState("");
  const [toFundingId, setToFundingId] = useState("");
  const [amount, setAmount] = useState(0);
  const [adminAmount, setAdminAmount] = useState(0);
  const [borneBy, setBorneBy] = useState<"none" | "sender" | "receiver">("none");
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const targetOutletId = mode === "cross" ? Number(toOutletId) : outletId;
  const { data: targetBalances } = useData<BalancesResponse>(
    mode === "cross" && toOutletId ? `/outlets/${toOutletId}/balances` : null,
  );
  const targetFunding = mode === "cross" ? targetBalances?.funding_sources ?? [] : fundingSources;

  useEffect(() => {
    if (!mode) return;
    setError("");
    setAmount(0);
    setAdminAmount(0);
    setBorneBy("none");
    setNote("");
    setFromFundingId("");
    setToFundingId("");
    setToOutletId("");
  }, [mode]);

  useEffect(() => {
    if (borneBy === "none") setAdminAmount(0);
  }, [borneBy]);

  async function submit() {
    setError("");
    if (mode === "cross" && !toOutletId) return setError("Toko penerima wajib dipilih.");
    if (!fromFundingId || !toFundingId) return setError("Platform asal dan tujuan wajib dipilih.");
    if (fromFundingId === toFundingId) return setError("Platform asal dan tujuan tidak boleh sama.");
    if (amount <= 0) return setError("Nominal wajib diisi.");

    setSaving(true);
    try {
      await api("/balance-transfers", {
        method: "POST",
        body: {
          from_outlet_id: outletId,
          to_outlet_id: targetOutletId,
          from_funding_id: Number(fromFundingId),
          to_funding_id: Number(toFundingId),
          amount,
          admin_amount: adminAmount,
          operational_borne_by: borneBy,
          note: note || null,
        },
      });
      onSaved();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan pemindahan");
    } finally {
      setSaving(false);
    }
  }

  const sumberSaldo = fundingSources.find((f) => String(f.id) === fromFundingId);

  return (
    <Modal
      open={mode !== null}
      onClose={onClose}
      title={mode === "cross" ? "Pemindahan lintas cabang" : "Pemindahan internal"}
      description={mode === "cross" ? "Memindahkan saldo ke toko lain dalam usaha yang sama." : "Memindahkan saldo antar platform di toko ini."}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}

      {mode === "cross" ? (
        <label className="block">
          <Label>Toko penerima</Label>
          <Select value={toOutletId} onChange={(e) => { setToOutletId(e.target.value); setToFundingId(""); }}>
            <option value="">Pilih toko</option>
            {(outlets ?? []).filter((o) => o.id !== outletId).map((o) => (
              <option key={o.id} value={o.id}>{o.name}</option>
            ))}
          </Select>
        </label>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2">
        <label className="block">
          <Label hint={sumberSaldo ? `Saldo: ${sumberSaldo.balance.toLocaleString("id-ID")}` : undefined}>Dari platform</Label>
          <Select value={fromFundingId} onChange={(e) => setFromFundingId(e.target.value)}>
            <option value="">Pilih platform</option>
            {fundingSources.map((f) => (
              <option key={f.id} value={f.id}>{f.name}</option>
            ))}
          </Select>
        </label>
        <label className="block">
          <Label>Tujuan platform</Label>
          <Select value={toFundingId} onChange={(e) => setToFundingId(e.target.value)} disabled={mode === "cross" && !toOutletId}>
            <option value="">Pilih platform</option>
            {targetFunding.map((f) => (
              <option key={f.id} value={f.id}>{f.name}</option>
            ))}
          </Select>
        </label>
      </div>

      <label className="block">
        <Label>Nominal</Label>
        <MoneyInput value={amount} onValueChange={setAmount} />
      </label>

      <div className="grid gap-4 sm:grid-cols-2">
        <label className="block">
          <Label>Operasional ditanggung</Label>
          <Select value={borneBy} onChange={(e) => setBorneBy(e.target.value as typeof borneBy)}>
            <option value="none">Tidak ada</option>
            <option value="sender">Pengirim</option>
            <option value="receiver">Penerima</option>
          </Select>
        </label>
        <label className="block">
          <Label hint={borneBy === "none" ? "terkunci" : undefined}>Admin</Label>
          <MoneyInput value={adminAmount} onValueChange={setAdminAmount} disabled={borneBy === "none"} />
        </label>
      </div>

      <label className="block">
        <Label hint="opsional">Keterangan</Label>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} />
      </label>
    </Modal>
  );
}
