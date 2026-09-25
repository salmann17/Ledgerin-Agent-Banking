"use client";

import { use, useState } from "react";
import { downloadFile } from "@/lib/api";
import { buildQuery, useData } from "@/lib/hooks";
import { namaPencatat } from "@/lib/format";
import type { FundingSource } from "@/lib/types";
import { OutletSwitcher } from "@/components/OutletNav";
import { Alert, Button, Card, Input, Label, SectionTitle, Select } from "@/components/ui";

type BalancesResponse = { funding_sources: FundingSource[] };

export default function LaporanOutletPage({ params }: { params: Promise<{ outletId: string }> }) {
  const { outletId } = use(params);
  const id = Number(outletId);

  const [userId, setUserId] = useState("");
  const [fundingId, setFundingId] = useState("");
  const [dateFrom, setDateFrom] = useState("");
  const [timeFrom, setTimeFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [timeTo, setTimeTo] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState("");

  const balances = useData<BalancesResponse>(`/outlets/${id}/balances`);
  const staff = useData<{ id: number; full_name: string; role: string }[]>(`/outlets/${id}/recorders`);

  async function unduh(jenis: "transactions" | "digital" | "cashflow") {
    setNotice("");
    setBusy(jenis);
    const query = buildQuery({
      user_id: userId,
      funding_source_id: fundingId,
      date_from: dateFrom ? (timeFrom ? `${dateFrom}T${timeFrom}` : dateFrom) : "",
      date_to: dateTo ? (timeTo ? `${dateTo}T${timeTo}` : dateTo) : "",
    });
    try {
      await downloadFile(`/outlets/${id}/reports/${jenis}.xlsx${query}`, `${jenis}-${id}.xlsx`);
      setNotice("Laporan berhasil diunduh.");
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal mengunduh laporan");
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="space-y-5">
      <OutletSwitcher basePath="/laporan" outletId={id} />
      <SectionTitle title="Laporan Digital" description="Tarik laporan transaksi sesuai rentang waktu dan filter." />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <Card className="space-y-5">
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          <label className="block">
            <Label>Pilih pegawai</Label>
            <Select value={userId} onChange={(e) => setUserId(e.target.value)}>
              <option value="">Semua pegawai</option>
              {(staff.data ?? []).map((s) => <option key={s.id} value={s.id}>{namaPencatat(s.full_name, s.role)}</option>)}
            </Select>
          </label>
          <label className="block">
            <Label>Pilih bank / platform</Label>
            <Select value={fundingId} onChange={(e) => setFundingId(e.target.value)}>
              <option value="">Semua platform</option>
              {(balances.data?.funding_sources ?? []).map((f) => <option key={f.id} value={f.id}>{f.name}</option>)}
            </Select>
          </label>
        </div>

        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <label className="block">
            <Label>Tanggal awal</Label>
            <Input type="date" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} />
          </label>
          <label className="block">
            <Label hint="opsional">Jam awal</Label>
            <Input type="time" value={timeFrom} onChange={(e) => setTimeFrom(e.target.value)} />
          </label>
          <label className="block">
            <Label>Tanggal akhir</Label>
            <Input type="date" value={dateTo} onChange={(e) => setDateTo(e.target.value)} />
          </label>
          <label className="block">
            <Label hint="opsional">Jam akhir</Label>
            <Input type="time" value={timeTo} onChange={(e) => setTimeTo(e.target.value)} />
          </label>
        </div>

        <div className="flex flex-wrap gap-2 border-t border-white/8 pt-4">
          <Button variant="primary" loading={busy === "digital"} onClick={() => void unduh("digital")}>
            Export laporan digital
          </Button>
          <Button loading={busy === "transactions"} onClick={() => void unduh("transactions")}>
            Export transaksi harian
          </Button>
          <Button loading={busy === "cashflow"} onClick={() => void unduh("cashflow")}>
            Export cashflow
          </Button>
        </div>
      </Card>
    </div>
  );
}
