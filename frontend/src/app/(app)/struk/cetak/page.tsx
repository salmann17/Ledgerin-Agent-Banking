"use client";

import { useEffect, useMemo, useState } from "react";
import { api } from "@/lib/api";
import { useData, useList } from "@/lib/hooks";
import { jam, rupiah, tanggalInput, tanggalSingkat } from "@/lib/format";
import type { BankAccount, Outlet, Receipt, ReceiptSettings } from "@/lib/types";
import { Alert, Button, Card, Input, Label, SectionTitle, Select } from "@/components/ui";

export default function CetakStrukPage() {
  const outlets = useData<Outlet[]>("/outlets");
  const banks = useData<BankAccount[]>("/bank-accounts");
  const riwayat = useList<Receipt[]>("/receipts?per_page=10");

  const [outletId, setOutletId] = useState("");
  const [senderBank, setSenderBank] = useState("");
  const [senderHolder, setSenderHolder] = useState("");
  const [senderNumber, setSenderNumber] = useState("");
  const [receiverBank, setReceiverBank] = useState("");
  const [receiverHolder, setReceiverHolder] = useState("");
  const [receiverNumber, setReceiverNumber] = useState("");
  const [date, setDate] = useState(tanggalInput());
  const [time, setTime] = useState("12:00");
  const [amount, setAmount] = useState(0);
  const [adminBank, setAdminBank] = useState(0);
  const [adminCounter, setAdminCounter] = useState(0);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const [tercetak, setTercetak] = useState<Receipt | null>(null);

  useEffect(() => {
    if (!outletId && outlets.data?.length) setOutletId(String(outlets.data[0].id));
  }, [outlets.data, outletId]);

  const settings = useData<ReceiptSettings>(outletId ? `/outlets/${outletId}/receipt-settings` : null);
  const total = amount + adminBank + adminCounter;

  function pilihRekening(id: string) {
    const bank = banks.data?.find((b) => String(b.id) === id);
    if (!bank) return;
    setSenderBank(bank.bank_name);
    setSenderHolder(bank.account_holder);
    setSenderNumber(bank.account_number);
  }

  async function cetak() {
    setError("");
    if (!outletId) return setError("Toko wajib dipilih.");
    if (!receiverBank || !receiverHolder || !receiverNumber) return setError("Data penerima wajib lengkap.");
    if (amount <= 0) return setError("Nominal transfer wajib diisi.");

    setSaving(true);
    try {
      const receipt = await api<Receipt>("/receipts", {
        method: "POST",
        body: {
          outlet_id: Number(outletId),
          sender_bank_name: senderBank || null,
          sender_account_holder: senderHolder || null,
          sender_account_number: senderNumber || null,
          receiver_bank_name: receiverBank,
          receiver_account_holder: receiverHolder,
          receiver_account_number: receiverNumber,
          transferred_at: `${date}T${time}`,
          amount,
          admin_bank: adminBank,
          admin_counter: adminCounter,
        },
      });
      setTercetak(receipt);
      void riwayat.mutate();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan struk");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="space-y-5">
      <SectionTitle title="Cetak Struk Transfer" description="Isi data, lihat pratinjau thermal 80mm, lalu cetak." />

      <div className="grid gap-5 xl:grid-cols-[1.4fr_1fr]">
        <Card className="space-y-5">
          {error ? <Alert tone="error">{error}</Alert> : null}

          <label className="block">
            <Label>Toko</Label>
            <Select value={outletId} onChange={(e) => setOutletId(e.target.value)}>
              {(outlets.data ?? []).map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
            </Select>
          </label>

          <div>
            <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-faint">Data pengirim</p>
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="block sm:col-span-2">
                <Label hint="mengisi otomatis">Pilih dari master bank</Label>
                <Select defaultValue="" onChange={(e) => pilihRekening(e.target.value)}>
                  <option value="">Isi manual</option>
                  {(banks.data ?? []).map((b) => (
                    <option key={b.id} value={b.id}>{b.bank_name} — {b.account_number}</option>
                  ))}
                </Select>
              </label>
              <label className="block">
                <Label>Nama bank pengirim</Label>
                <Input value={senderBank} onChange={(e) => setSenderBank(e.target.value)} placeholder="BRI" />
              </label>
              <label className="block">
                <Label>Nama pemilik rekening</Label>
                <Input value={senderHolder} onChange={(e) => setSenderHolder(e.target.value)} />
              </label>
              <label className="block sm:col-span-2">
                <Label>No rekening pengirim</Label>
                <Input className="num" value={senderNumber} onChange={(e) => setSenderNumber(e.target.value)} />
              </label>
            </div>
          </div>

          <div>
            <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-faint">Data penerima</p>
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="block">
                <Label>Nama bank penerima</Label>
                <Input value={receiverBank} onChange={(e) => setReceiverBank(e.target.value)} />
              </label>
              <label className="block">
                <Label>Nama pemilik rekening</Label>
                <Input value={receiverHolder} onChange={(e) => setReceiverHolder(e.target.value)} />
              </label>
              <label className="block sm:col-span-2">
                <Label>No rekening penerima</Label>
                <Input className="num" value={receiverNumber} onChange={(e) => setReceiverNumber(e.target.value)} />
              </label>
            </div>
          </div>

          <div>
            <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-faint">Detail transaksi</p>
            <div className="grid gap-4 sm:grid-cols-2">
              <label className="block">
                <Label>Tanggal struk</Label>
                <Input type="date" value={date} onChange={(e) => setDate(e.target.value)} />
              </label>
              <label className="block">
                <Label>Jam struk</Label>
                <Input type="time" value={time} onChange={(e) => setTime(e.target.value)} />
              </label>
              <label className="block">
                <Label>Nominal transfer</Label>
                <Input className="num" inputMode="numeric" value={amount === 0 ? "" : amount.toLocaleString("id-ID")}
                  onChange={(e) => setAmount(Number(e.target.value.replace(/\D/g, "")) || 0)} />
              </label>
              <label className="block">
                <Label>Admin bank</Label>
                <Input className="num" inputMode="numeric" value={adminBank === 0 ? "" : adminBank.toLocaleString("id-ID")}
                  onChange={(e) => setAdminBank(Number(e.target.value.replace(/\D/g, "")) || 0)} />
              </label>
              <label className="block">
                <Label>Admin loket</Label>
                <Input className="num" inputMode="numeric" value={adminCounter === 0 ? "" : adminCounter.toLocaleString("id-ID")}
                  onChange={(e) => setAdminCounter(Number(e.target.value.replace(/\D/g, "")) || 0)} />
              </label>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-white/10 pt-4">
            <div>
              <p className="text-sm text-dim">Total bayar</p>
              <p className="num text-2xl font-semibold">{rupiah(total)}</p>
            </div>
            <Button variant="primary" onClick={() => void cetak()} loading={saving}>Cetak struk</Button>
          </div>
        </Card>

        <div className="space-y-5">
          <ThermalPreview
            storeName={settings.data?.store_name ?? ""}
            address={settings.data?.address ?? ""}
            footer={settings.data?.footer_text ?? ""}
            senderBank={senderBank}
            senderHolder={senderHolder}
            senderNumber={senderNumber}
            receiverBank={receiverBank}
            receiverHolder={receiverHolder}
            receiverNumber={receiverNumber}
            date={date}
            time={time}
            amount={amount}
            adminBank={adminBank}
            adminCounter={adminCounter}
            receiptNo={tercetak?.receipt_no}
          />

          <Card soft>
            <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-faint">Riwayat struk</p>
            <div className="space-y-2">
              {(riwayat.items ?? []).length === 0 ? (
                <p className="text-sm text-faint">Belum ada struk tercetak.</p>
              ) : null}
              {(riwayat.items ?? []).map((r) => (
                <div key={r.id} className="flex items-center justify-between gap-3 rounded-[12px] border border-white/8 px-3 py-2">
                  <div className="min-w-0">
                    <p className="num truncate text-sm font-medium">{r.receipt_no}</p>
                    <p className="truncate text-sm text-faint">
                      {r.receiver_bank_name} · {tanggalSingkat(r.transferred_at)} {jam(r.transferred_at)}
                    </p>
                  </div>
                  <span className="num shrink-0 text-sm">{rupiah(r.total_paid)}</span>
                </div>
              ))}
            </div>
          </Card>
        </div>
      </div>
    </div>
  );
}

function ThermalPreview(props: {
  storeName: string; address: string; footer: string;
  senderBank: string; senderHolder: string; senderNumber: string;
  receiverBank: string; receiverHolder: string; receiverNumber: string;
  date: string; time: string; amount: number; adminBank: number; adminCounter: number;
  receiptNo?: string;
}) {
  const total = props.amount + props.adminBank + props.adminCounter;
  const baris = useMemo(
    () => [
      ["Bank pengirim", props.senderBank || "-"],
      ["Pemilik", props.senderHolder || "-"],
      ["No rekening", props.senderNumber || "-"],
      ["Bank penerima", props.receiverBank || "-"],
      ["Pemilik", props.receiverHolder || "-"],
      ["No rekening", props.receiverNumber || "-"],
    ],
    [props.senderBank, props.senderHolder, props.senderNumber, props.receiverBank, props.receiverHolder, props.receiverNumber],
  );

  return (
    <Card>
      <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-faint">Pratinjau struk (80mm)</p>
      <div id="struk-print" className="mx-auto w-[302px] rounded-[10px] bg-white p-4 text-sm leading-relaxed text-black">
        <div className="text-center">
          <p className="text-sm font-bold uppercase">{props.storeName || "Nama Toko"}</p>
          <p className="text-sm">{props.address || "Alamat toko"}</p>
          <p className="mt-1 text-sm">BUKTI TRANSFER</p>
        </div>
        <div className="my-2 border-t border-dashed border-black/40" />
        <div className="flex justify-between"><span>Tanggal</span><span>{props.date} {props.time}</span></div>
        {props.receiptNo ? <div className="flex justify-between"><span>No struk</span><span>{props.receiptNo}</span></div> : null}
        <div className="my-2 border-t border-dashed border-black/40" />
        {baris.map(([label, value]) => (
          <div key={label + value} className="flex justify-between gap-2">
            <span className="shrink-0">{label}</span>
            <span className="truncate text-right font-medium">{value}</span>
          </div>
        ))}
        <div className="my-2 border-t border-dashed border-black/40" />
        <div className="flex justify-between"><span>Nominal</span><span>{rupiah(props.amount)}</span></div>
        <div className="flex justify-between"><span>Admin bank</span><span>{rupiah(props.adminBank)}</span></div>
        <div className="flex justify-between"><span>Admin loket</span><span>{rupiah(props.adminCounter)}</span></div>
        <div className="my-2 border-t border-black/60" />
        <div className="flex justify-between text-sm font-bold"><span>TOTAL</span><span>{rupiah(total)}</span></div>
        <div className="my-2 border-t border-dashed border-black/40" />
        <p className="text-center text-sm">{props.footer || "Terima kasih telah bertransaksi."}</p>
      </div>
      <Button className="mt-4 w-full" onClick={() => window.print()}>Cetak ke printer</Button>
    </Card>
  );
}
