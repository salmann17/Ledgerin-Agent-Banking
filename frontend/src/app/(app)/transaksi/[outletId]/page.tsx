"use client";

import { use, useState } from "react";
import { useRouter } from "next/navigation";
import { api, downloadFile } from "@/lib/api";
import { buildQuery, useData, useList } from "@/lib/hooks";
import { LABEL_JENIS, jam, labelJenis, rupiah, tanggalSingkat } from "@/lib/format";
import { useAuth } from "@/lib/auth";
import type { FundingSource, LedgerRow, TransactionSummary } from "@/lib/types";
import { OutletSwitcher } from "@/components/OutletNav";
import { TransactionForm } from "@/components/TransactionForm";
import { Alert, Button, Card, Input, KpiTile, Label, Modal, Select, StatusPill } from "@/components/ui";
import { DataTable, type Column } from "@/components/DataTable";

type BalancesResponse = { funding_sources: FundingSource[]; asset_cash: number; asset_balance: number; total_asset: number };

const JENIS_FILTER = [
  "cash_withdrawal", "transfer", "transfer_service", "pulsa", "agent_fee", "digital_payment",
  "operational", "balance_transfer", "balance_adjustment", "debt", "debt_payment", "expense", "payroll",
];

export default function TransaksiOutletPage({ params }: { params: Promise<{ outletId: string }> }) {
  const { outletId } = use(params);
  const id = Number(outletId);
  const router = useRouter();
  const { can } = useAuth();

  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(15);
  const [kind, setKind] = useState("");
  const [fundingId, setFundingId] = useState("");
  const [userId, setUserId] = useState("");
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [editRow, setEditRow] = useState<LedgerRow | null>(null);
  const [waMessage, setWaMessage] = useState<string | null>(null);
  const [notice, setNotice] = useState("");

  const filterQuery = buildQuery({
    page, per_page: perPage, kind, funding_source_id: fundingId, user_id: userId,
    date_from: dateFrom, date_to: dateTo,
  });
  const summaryQuery = buildQuery({ user_id: userId, date_from: dateFrom, date_to: dateTo });
  const exportQuery = buildQuery({ user_id: userId, funding_source_id: fundingId, date_from: dateFrom || undefined, date_to: dateTo || undefined });

  const list = useList<LedgerRow[]>(`/outlets/${id}/transactions${filterQuery}`);
  const summary = useData<TransactionSummary>(`/outlets/${id}/transactions/summary${summaryQuery}`);
  const balances = useData<BalancesResponse>(`/outlets/${id}/balances`);
  const staff = useData<{ id: number; full_name: string }[]>(`/outlets/${id}/users`);

  function refresh() {
    void list.mutate();
    void summary.mutate();
    void balances.mutate();
  }

  async function hapus(documentId: number) {
    if (!window.confirm("Batalkan transaksi ini? Saldo akan dikembalikan.")) return;
    try {
      await api(`/transactions/${documentId}`, { method: "DELETE" });
      setNotice("Transaksi dibatalkan dan saldo dikembalikan.");
      refresh();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal membatalkan transaksi");
    }
  }

  async function unduh(jenis: "transactions" | "digital" | "cashflow") {
    try {
      await downloadFile(`/outlets/${id}/reports/${jenis}.xlsx${exportQuery}`, `${jenis}-${id}.xlsx`);
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal mengunduh laporan");
    }
  }

  async function pratinjauWa() {
    try {
      const res = await api<{ message: string }>(`/outlets/${id}/reports/whatsapp${exportQuery}`);
      setWaMessage(res.message);
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal membuat pratinjau");
    }
  }

  const columns: Column<LedgerRow>[] = [
    { header: "No", cell: (_row, i) => <span className="num text-sm text-faint">{(page - 1) * perPage + i + 1}</span>, width: "56px" },
    {
      header: "Tanggal",
      cell: (row) => (
        <div className="min-w-[150px]">
          <p className="text-sm font-medium">{row.created_by_name ?? "-"}</p>
          <p className="text-sm text-faint">{tanggalSingkat(row.occurred_at)} · {jam(row.occurred_at)}</p>
        </div>
      ),
    },
    { header: "No Transaksi", cell: (row) => <span className="num text-sm">{row.doc_no}</span> },
    {
      header: "Sumber Dana",
      cell: (row) => {
        const nama = [...new Set(row.entries.map((e) => e.funding_name))];
        const asal = row.source_name ?? (nama.length > 1 ? nama[0] : null);
        const tujuan = row.destination_name ?? (nama.length > 1 ? nama[nama.length - 1] : null);
        if (asal && tujuan && asal !== tujuan) return <span className="text-sm">{asal} → {tujuan}</span>;
        return <span className="text-sm">{asal ?? tujuan ?? nama[0] ?? "-"}</span>;
      },
    },
    { header: "Jenis", cell: (row) => <span className="text-sm">{labelJenis(row.kind)}</span> },
    {
      header: "Tipe",
      cell: (row) =>
        row.cash_direction ? (
          <StatusPill tone={row.cash_direction === "out" ? "danger" : "ok"}>
            {row.cash_direction === "out" ? "Keluar" : "Masuk"}
          </StatusPill>
        ) : <span className="text-sm text-faint">-</span>,
    },
    {
      header: "Saldo Awal",
      align: "right",
      cell: (row) => (
        <div className="space-y-0.5">
          {row.entries.map((e) => (
            <p key={e.funding_source_id} className="num whitespace-nowrap text-sm text-dim">
              {e.funding_name} {e.balance_before.toLocaleString("id-ID")}
            </p>
          ))}
        </div>
      ),
    },
    { header: "Nominal", align: "right", cell: (row) => <span className="num text-sm">{rupiah(row.amount || Math.abs(row.entries[0]?.delta ?? 0))}</span> },
    { header: "Adm Dalam", align: "right", cell: (row) => <span className="num text-sm text-dim">{row.admin_in.toLocaleString("id-ID")}</span> },
    { header: "Adm Luar", align: "right", cell: (row) => <span className="num text-sm text-dim">{(row.admin_out + row.admin_counter).toLocaleString("id-ID")}</span> },
    { header: "Adm Bank", align: "right", cell: (row) => <span className="num text-sm text-dim">{row.admin_bank.toLocaleString("id-ID")}</span> },
    {
      header: "Saldo Akhir",
      align: "right",
      cell: (row) => (
        <div className="space-y-0.5">
          {row.entries.map((e) => (
            <p key={e.funding_source_id} className="num whitespace-nowrap text-sm">
              {e.funding_name} {e.balance_after.toLocaleString("id-ID")}
            </p>
          ))}
        </div>
      ),
    },
    { header: "Keterangan", cell: (row) => <span className="text-sm text-dim">{row.note ?? "-"}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => {
        if (row.doc_type !== "transaction") return <span className="text-sm text-faint">—</span>;
        const bolehEdit = can("transaction.edit");
        const bolehHapus = can("transaction.delete");
        if (!bolehEdit && !bolehHapus) return <span className="text-sm text-faint">—</span>;
        return (
          <div className="flex flex-wrap justify-center gap-2">
            {bolehEdit ? (
              <Button variant="ghost" className="px-2.5 py-1 text-sm" onClick={() => { setEditRow(row); setFormOpen(true); }}>
                Edit
              </Button>
            ) : null}
            {bolehHapus ? (
              <Button variant="danger" className="px-2.5 py-1 text-sm" onClick={() => void hapus(row.id)}>
                Batalkan
              </Button>
            ) : null}
          </div>
        );
      },
    },
  ];

  return (
    <div className="space-y-5">
      <OutletSwitcher basePath="/transaksi" outletId={id} />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      {summary.data ? (
        <div className="stagger grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <KpiTile label="Transfer" value={rupiah(summary.data.transfer)} tone="brand" icon="↔" />
          <KpiTile label="Tarik Tunai" value={rupiah(summary.data.cash_withdrawal)} tone="info" icon="💵" />
          <KpiTile label="Omset" value={rupiah(summary.data.omset)} tone="violet" icon="🔁" />
          <KpiTile label="Adm Bank" value={rupiah(summary.data.admin_bank)} tone="warn" icon="🏦" />
          <KpiTile label="Operasional" value={rupiah(summary.data.operational)} tone="loss" icon="📉" />
          {can("transaction.view_profit") ? (
            <KpiTile label="Profit" value={rupiah(summary.data.profit)} tone={summary.data.profit >= 0 ? "profit" : "loss"} icon="📈" />
          ) : null}
          {can("transaction.view_total_asset") ? (
            <KpiTile label="Total Aset" value={rupiah(summary.data.total_asset)} tone="brand" icon="📊" />
          ) : null}
          <KpiTile label="Jumlah Transaksi" value={summary.data.total_transaction.toLocaleString("id-ID")} icon="🧾" />
        </div>
      ) : null}

      <Card soft>
        <p className="mb-3 text-sm font-bold uppercase tracking-wider text-faint">Saldo per platform</p>
        <div className="stagger grid gap-2 sm:grid-cols-3 xl:grid-cols-4">
          {(balances.data?.funding_sources ?? []).map((f) => (
            <div key={f.id} className="neu px-3.5 py-3 transition hover:-translate-y-0.5">
              <p className="text-sm font-medium text-faint">{f.name}</p>
              <p className="num mt-1 text-base font-bold">{rupiah(f.balance)}</p>
            </div>
          ))}
        </div>
      </Card>

      <Card soft className="space-y-4">
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="primary" onClick={() => { setEditRow(null); setFormOpen(true); }}>+ Tambah transaksi</Button>
          {can("transaction.export_excel") ? (
            <>
              <Button onClick={() => void unduh("transactions")}>Export Excel</Button>
              <Button onClick={() => void unduh("cashflow")}>Export Cashflow</Button>
              <Button onClick={() => void unduh("digital")}>Laporan Digital</Button>
            </>
          ) : null}
          {can("transaction.wa_total_profit") ? <Button onClick={() => void pratinjauWa()}>Kirim ke WA</Button> : null}
          <Button onClick={() => router.push("/struk/cetak")}>Export sebagai struk</Button>
        </div>

        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
          <label className="block">
            <Label>Jenis</Label>
            <Select value={kind} onChange={(e) => { setKind(e.target.value); setPage(1); }}>
              <option value="">Semua jenis</option>
              {JENIS_FILTER.map((j) => (
                <option key={j} value={j}>{LABEL_JENIS[j] ?? j}</option>
              ))}
            </Select>
          </label>
          <label className="block">
            <Label>Platform</Label>
            <Select value={fundingId} onChange={(e) => { setFundingId(e.target.value); setPage(1); }}>
              <option value="">Semua platform</option>
              {(balances.data?.funding_sources ?? []).map((f) => (
                <option key={f.id} value={f.id}>{f.name}</option>
              ))}
            </Select>
          </label>
          <label className="block">
            <Label>Pegawai</Label>
            <Select value={userId} onChange={(e) => { setUserId(e.target.value); setPage(1); }}>
              <option value="">Semua pegawai</option>
              {(staff.data ?? []).map((s) => (
                <option key={s.id} value={s.id}>{s.full_name}</option>
              ))}
            </Select>
          </label>
          <label className="block">
            <Label>Dari tanggal</Label>
            <Input type="date" value={dateFrom} onChange={(e) => { setDateFrom(e.target.value); setPage(1); }} />
          </label>
          <label className="block">
            <Label>Sampai tanggal</Label>
            <Input type="date" value={dateTo} onChange={(e) => { setDateTo(e.target.value); setPage(1); }} />
          </label>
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
        emptyTitle="Belum ada transaksi"
        emptyDescription="Transaksi yang kamu catat akan muncul di sini."
      />

      <TransactionForm
        open={formOpen}
        edit={editRow}
        onClose={() => { setFormOpen(false); setEditRow(null); }}
        onSaved={() => { refresh(); setNotice(editRow ? "Transaksi diperbarui, saldo ikut dikoreksi." : "Transaksi tersimpan."); }}
        outletId={id}
        fundingSources={balances.data?.funding_sources ?? []}
      />

      <Modal
        open={waMessage !== null}
        onClose={() => setWaMessage(null)}
        title="Pratinjau pesan WhatsApp"
        description="Salin pesan ini lalu kirim lewat WhatsApp."
        footer={
          <>
            <Button variant="ghost" onClick={() => setWaMessage(null)}>Tutup</Button>
            <Button
              variant="primary"
              onClick={() => {
                if (waMessage) window.open(`https://wa.me/?text=${encodeURIComponent(waMessage)}`, "_blank");
              }}
            >
              Buka WhatsApp
            </Button>
          </>
        }
      >
        <pre className="num max-h-80 overflow-auto whitespace-pre-wrap rounded-[14px] bg-black/35 p-4 text-sm leading-relaxed">
          {waMessage}
        </pre>
      </Modal>
    </div>
  );
}
