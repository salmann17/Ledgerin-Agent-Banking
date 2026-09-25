"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { buildQuery, useData } from "@/lib/hooks";
import { DAFTAR_BULAN, namaPencatat, rupiah, tahunPilihan } from "@/lib/format";
import { useAuth } from "@/lib/auth";
import type { OutletMetrics, StaffOption } from "@/lib/types";
import { Button, Card, EmptyState, ErrorState, Input, KpiTile, Label, LoadingBlock, Segmented, SectionTitle, Select } from "@/components/ui";

type SummaryResponse = { summary: OutletMetrics; outlet_count: number; period_from: string; period_to: string };
type OutletsResponse = { outlets: { metrics: OutletMetrics; staff: StaffOption[] }[] };

export default function DashboardPage() {
  const { can, me } = useAuth();
  const router = useRouter();
  const now = new Date();
  const [granularity, setGranularity] = useState<"yearly" | "monthly">("monthly");
  const [year, setYear] = useState(now.getFullYear());
  const [month, setMonth] = useState(now.getMonth() + 1);
  const [date, setDate] = useState("");

  const query = buildQuery({
    year,
    month: granularity === "monthly" && !date ? month : null,
    date: date || null,
  });

  const summary = useData<SummaryResponse>(`/dashboard/summary${query}`);
  const outlets = useData<OutletsResponse>(`/dashboard/outlets${query}`);

  const total = summary.data?.summary;
  const tanpaToko = !outlets.loading && !outlets.error && (outlets.data?.outlets?.length ?? 0) === 0;

  return (
    <div className="space-y-6">
      <SectionTitle
        title="Dashboard"
        description="Ringkasan aset, profit, dan transaksi seluruh outlet."
        action={<Segmented options={[{ value: "monthly", label: "Bulanan" }, { value: "yearly", label: "Tahunan" }]} value={granularity} onChange={setGranularity} />}
      />

      <Card soft className="flex flex-wrap items-end gap-3 py-4">
        <label className="block">
          <Label>Tahun</Label>
          <Select className="w-32" value={year} onChange={(e) => setYear(Number(e.target.value))}>
            {tahunPilihan().map((y) => (
              <option key={y} value={y}>{y}</option>
            ))}
          </Select>
        </label>

        {granularity === "monthly" ? (
          <label className="block">
            <Label>Bulan</Label>
            <Select className="w-40" value={month} onChange={(e) => setMonth(Number(e.target.value))} disabled={Boolean(date)}>
              {DAFTAR_BULAN.map((m) => (
                <option key={m.value} value={m.value}>{m.label}</option>
              ))}
            </Select>
          </label>
        ) : null}

        <label className="block">
          <Label hint="opsional">Tanggal</Label>
          <Input type="date" className="w-44" value={date} onChange={(e) => setDate(e.target.value)} />
        </label>

        {date ? (
          <Button variant="ghost" onClick={() => setDate("")}>Reset tanggal</Button>
        ) : null}
      </Card>

      {summary.loading ? <LoadingBlock /> : null}
      {summary.error ? <ErrorState message={summary.error.message} onRetry={() => void summary.mutate()} /> : null}

      {total && !tanpaToko ? (
        <div className="stagger grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <KpiTile label="Aset Cash" value={rupiah(total.asset_cash)} tone="brand" icon="💵" />
          <KpiTile label="Aset Saldo" value={rupiah(total.asset_balance)} tone="info" icon="🏦" />
          <KpiTile label="Total Aset" value={rupiah(total.total_asset)} tone="violet" hint="Aset cash + aset saldo" icon="📊" />
          <KpiTile
            label="Total Transaksi"
            value={total.total_transaction.toLocaleString("id-ID")}
            hint={`${summary.data?.outlet_count ?? 0} outlet`}
            icon="🧾"
          />
          {can("dashboard.view_profit") || can("dashboard.view_gross_profit") ? (
            <KpiTile label="Profit Kantor" value={rupiah(total.profit)} tone={total.profit >= 0 ? "profit" : "loss"} icon="📈" />
          ) : null}
          {can("dashboard.view_expense") ? <KpiTile label="Pengeluaran" value={rupiah(total.expense)} tone="loss" icon="📉" /> : null}
          {can("dashboard.view_net_profit") || can("dashboard.view_profit") ? (
            <KpiTile
              label="Profit Bersih"
              value={rupiah(total.net_profit)}
              tone={total.net_profit >= 0 ? "profit" : "loss"}
              hint="Profit − pengeluaran"
              icon="💰"
            />
          ) : null}
          {can("dashboard.view_omset") ? <KpiTile label="Omset" value={rupiah(total.omset)} tone="warn" icon="🔁" /> : null}
        </div>
      ) : null}

      <div>
        <h2 className="mb-3 text-sm font-bold uppercase tracking-wider text-faint">Rincian per cabang</h2>
        {outlets.loading ? <LoadingBlock /> : null}
        {outlets.error ? <ErrorState message={outlets.error.message} onRetry={() => void outlets.mutate()} /> : null}
        {tanpaToko ? (
          <Card>
            <EmptyState
              title="Belum ada toko"
              description={
                me?.user.role === "owner"
                  ? "Tambahkan toko pertama kamu untuk mulai mencatat transaksi, saldo, dan profit."
                  : "Minta pemilik usaha menambahkan toko terlebih dahulu."
              }
              action={
                me?.user.role === "owner" ? (
                  <Button variant="primary" onClick={() => router.push("/pengaturan/user")}>
                    Tambah toko pertama
                  </Button>
                ) : undefined
              }
            />
          </Card>
        ) : (
          <div className="stagger grid gap-4 lg:grid-cols-2 2xl:grid-cols-3">
            {(outlets.data?.outlets ?? []).map((card) => (
              <OutletCard key={card.metrics.outlet_id} metrics={card.metrics} staff={card.staff} query={query} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

function OutletCard({ metrics, staff, query }: { metrics: OutletMetrics; staff: StaffOption[]; query: string }) {
  const router = useRouter();
  const { can } = useAuth();
  const [userId, setUserId] = useState("");
  const filtered = useData<OutletsResponse>(userId ? `/dashboard/outlets${query}${query ? "&" : "?"}user_id=${userId}` : null);

  const shown = userId
    ? filtered.data?.outlets.find((o) => o.metrics.outlet_id === metrics.outlet_id)?.metrics ?? metrics
    : metrics;

  const rows = (
    [
      [true, "Total transaksi", shown.total_transaction.toLocaleString("id-ID")],
      [can("dashboard.view_omset"), "Omset", rupiah(shown.omset)],
      [can("dashboard.view_profit") || can("dashboard.view_gross_profit"), "Profit kotor", rupiah(shown.gross_profit)],
      [can("dashboard.view_bank_fee") || can("dashboard.view_bank_ops_fee"), "Pot bank + ops", rupiah(shown.bank_ops_fee)],
      [can("dashboard.view_expense"), "Pengeluaran", rupiah(shown.expense)],
      [can("dashboard.view_net_profit") || can("dashboard.view_profit"), "Profit bersih", rupiah(shown.net_profit), true],
      [true, "Aset cash", rupiah(shown.asset_cash)],
      [true, "Aset saldo", rupiah(shown.asset_balance)],
      [true, "Total aset", rupiah(shown.total_asset)],
    ] as [boolean, string, string, boolean?][]
  )
    .filter(([allowed]) => allowed)
    .map(([, label, value, highlight]) => [label, value, highlight] as [string, string, boolean?]);

  return (
    <Card className="lift flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="flex items-center gap-2 text-base font-bold">
          <span className="h-2.5 w-2.5 rounded-full bg-[color:var(--color-brand)]" aria-hidden />
          {metrics.outlet_name}
        </p>
        <Select className="w-44 py-1.5 text-sm" value={userId} onChange={(e) => setUserId(e.target.value)} aria-label="Pilih pegawai">
          <option value="">Semua pegawai</option>
          {staff.map((s) => (
            <option key={s.id} value={s.id}>{namaPencatat(s.full_name, s.role)}</option>
          ))}
        </Select>
      </div>

      <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
        {rows.map(([label, value, highlight]) => (
          <div key={label} className="flex items-baseline justify-between gap-2 border-b border-white/8 py-1.5 last:border-0">
            <dt className="text-sm text-dim">{label}</dt>
            <dd className={`num text-right text-sm font-semibold ${highlight ? (shown.net_profit >= 0 ? "text-[color:var(--color-profit)]" : "text-[color:var(--color-loss)]") : ""}`}>
              {value}
            </dd>
          </div>
        ))}
      </dl>

      <Button variant="primary" className="w-full" onClick={() => router.push(`/transaksi/${metrics.outlet_id}`)}>
        Mode transaksi
      </Button>
    </Card>
  );
}
