"use client";

import { useEffect, useMemo, useState } from "react";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import { LABEL_JENIS, LABEL_TIPE_TRANSFER } from "@/lib/format";
import type { AutoAdminRule, FundingSource, LedgerRow } from "@/lib/types";
import { Alert, Button, Label, Modal, MoneyInput, Select, Textarea } from "./ui";

const JENIS = ["cash_withdrawal", "transfer", "transfer_service", "pulsa", "agent_fee", "digital_payment", "operational"] as const;
type Jenis = (typeof JENIS)[number];

const PERLU_SUMBER: Record<string, boolean> = {
  cash_withdrawal: true, transfer: true, pulsa: true, digital_payment: true, operational: true,
};
const PERLU_TUJUAN: Record<string, boolean> = {
  cash_withdrawal: true, transfer: true, transfer_service: true, pulsa: true, agent_fee: true, digital_payment: true,
};

type AutoAdminResponse = { auto_admin_enabled: boolean; rules: AutoAdminRule[] };

export function TransactionForm({
  open,
  onClose,
  onSaved,
  outletId,
  fundingSources,
  edit,
}: {
  open: boolean;
  onClose: () => void;
  onSaved: () => void;
  outletId: number;
  fundingSources: FundingSource[];
  edit?: LedgerRow | null;
}) {
  const [txType, setTxType] = useState<Jenis>("cash_withdrawal");
  const [transferKind, setTransferKind] = useState("same_bank");
  const [sourceId, setSourceId] = useState<string>("");
  const [destinationId, setDestinationId] = useState<string>("");
  const [amount, setAmount] = useState(0);
  const [adminIn, setAdminIn] = useState(0);
  const [adminOut, setAdminOut] = useState(0);
  const [adminCounter, setAdminCounter] = useState(0);
  const [adminBank, setAdminBank] = useState(0);
  const [costPrice, setCostPrice] = useState(0);
  const [sellPrice, setSellPrice] = useState(0);
  const [note, setNote] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const { data: autoAdmin } = useData<AutoAdminResponse>(open ? `/outlets/${outletId}/auto-admin-rules` : null);

  const cashDefault = useMemo(() => fundingSources.find((f) => f.kind === "cash_drawer")?.id, [fundingSources]);

  useEffect(() => {
    if (!open || !edit) return;
    setError("");
    setTxType(edit.kind as Jenis);
    setTransferKind(edit.transfer_kind ?? "same_bank");
    setAmount(edit.amount);
    setAdminIn(edit.admin_in);
    setAdminOut(edit.admin_out);
    setAdminCounter(edit.admin_counter);
    setAdminBank(edit.admin_bank);
    setCostPrice(edit.cost_price);
    setSellPrice(edit.sell_price);
    setNote(edit.note ?? "");
    const sumber = fundingSources.find((f) => f.name === edit.source_name);
    const tujuan = fundingSources.find((f) => f.name === edit.destination_name);
    setSourceId(sumber ? String(sumber.id) : "");
    setDestinationId(tujuan ? String(tujuan.id) : "");
  }, [open, edit, fundingSources]);

  useEffect(() => {
    if (!open || edit) return;
    setError("");
    setAmount(0);
    setAdminIn(0);
    setAdminOut(0);
    setAdminCounter(0);
    setAdminBank(0);
    setCostPrice(0);
    setSellPrice(0);
    setNote("");
    setSourceId(cashDefault ? String(cashDefault) : "");
    setDestinationId("");
  }, [open, edit, txType, cashDefault]);

  useEffect(() => {
    if (!autoAdmin?.auto_admin_enabled || amount <= 0) return;
    if (txType !== "cash_withdrawal" && txType !== "transfer") return;
    const rule = autoAdmin.rules.find(
      (r) =>
        r.is_active &&
        r.tx_type === txType &&
        (txType !== "transfer" || r.transfer_kind === transferKind) &&
        amount >= r.amount_from &&
        amount <= r.amount_to,
    );
    if (!rule) return;
    if (txType === "cash_withdrawal") {
      if (rule.admin_type === "in") {
        setAdminIn(rule.admin_amount);
        setAdminOut(0);
      } else {
        setAdminOut(rule.admin_amount);
        setAdminIn(0);
      }
    } else {
      setAdminCounter(rule.admin_amount);
    }
  }, [autoAdmin, amount, txType, transferKind]);

  const sumberOptions = fundingSources;
  const tujuanOptions = fundingSources;

  async function submit() {
    setError("");
    if (PERLU_SUMBER[txType] && !sourceId) return setError("Sumber dana wajib dipilih.");
    if (PERLU_TUJUAN[txType] && !destinationId) return setError("Terima dana wajib dipilih.");
    if (["cash_withdrawal", "transfer", "agent_fee", "operational"].includes(txType) && amount <= 0)
      return setError("Nominal wajib diisi.");
    if (txType === "transfer_service" && adminCounter <= 0) return setError("Admin jasa transfer wajib diisi.");
    if ((txType === "pulsa" || txType === "digital_payment") && (costPrice <= 0 || sellPrice <= 0))
      return setError("Harga modal dan harga jual wajib diisi.");
    if (PERLU_SUMBER[txType] && PERLU_TUJUAN[txType] && sourceId && sourceId === destinationId)
      return setError("Sumber dana dan terima dana tidak boleh platform yang sama.");

    setSaving(true);
    try {
      await api(edit ? `/transactions/${edit.id}` : "/transactions", {
        method: edit ? "PUT" : "POST",
        body: {
          outlet_id: outletId,
          tx_type: txType,
          transfer_kind: txType === "transfer" || txType === "digital_payment" ? transferKind : null,
          source_funding_id: PERLU_SUMBER[txType] ? Number(sourceId) : null,
          destination_funding_id: PERLU_TUJUAN[txType] ? Number(destinationId) : null,
          amount,
          admin_in: adminIn,
          admin_out: adminOut,
          admin_counter: adminCounter,
          admin_bank: adminBank,
          cost_price: costPrice,
          sell_price: sellPrice,
          note: note || null,
        },
      });
      onSaved();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan transaksi");
    } finally {
      setSaving(false);
    }
  }

  const saldoTerpilih = fundingSources.find((f) => String(f.id) === sourceId);

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={edit ? `Edit transaksi ${edit.doc_no}` : "Tambah transaksi"}
      description={
        edit
          ? "Transaksi lama dibatalkan dan diganti dokumen baru, saldo ikut dikoreksi otomatis."
          : "Field akan menyesuaikan jenis transaksi yang dipilih."
      }
      wide
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>{edit ? "Simpan perubahan" : "Simpan transaksi"}</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}

      <label className="block">
        <Label>Jenis transaksi</Label>
        <Select value={txType} onChange={(e) => setTxType(e.target.value as Jenis)}>
          {JENIS.map((j) => (
            <option key={j} value={j}>{LABEL_JENIS[j]}</option>
          ))}
        </Select>
      </label>

      {txType === "transfer" || txType === "digital_payment" ? (
        <label className="block">
          <Label>Tipe transaksi</Label>
          <Select value={transferKind} onChange={(e) => setTransferKind(e.target.value)}>
            {Object.entries(LABEL_TIPE_TRANSFER).map(([value, label]) => (
              <option key={value} value={value}>{label}</option>
            ))}
          </Select>
        </label>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2">
        {PERLU_SUMBER[txType] ? (
          <label className="block">
            <Label hint={saldoTerpilih ? `Saldo: ${saldoTerpilih.balance.toLocaleString("id-ID")}` : undefined}>
              Sumber dana
            </Label>
            <Select value={sourceId} onChange={(e) => setSourceId(e.target.value)}>
              <option value="">Pilih platform</option>
              {sumberOptions.map((f) => (
                <option key={f.id} value={f.id}>{f.name}</option>
              ))}
            </Select>
          </label>
        ) : null}

        {PERLU_TUJUAN[txType] ? (
          <label className="block">
            <Label>Terima dana</Label>
            <Select value={destinationId} onChange={(e) => setDestinationId(e.target.value)}>
              <option value="">Pilih platform</option>
              {tujuanOptions.map((f) => (
                <option key={f.id} value={f.id}>{f.name}</option>
              ))}
            </Select>
          </label>
        ) : null}
      </div>

      {txType === "pulsa" || txType === "digital_payment" ? (
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="block">
            <Label>Harga modal</Label>
            <MoneyInput value={costPrice} onValueChange={setCostPrice} />
          </label>
          <label className="block">
            <Label>Harga jual</Label>
            <MoneyInput value={sellPrice} onValueChange={setSellPrice} />
          </label>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          {txType !== "transfer_service" ? (
            <label className="block">
              <Label>Nominal</Label>
              <MoneyInput value={amount} onValueChange={setAmount} />
            </label>
          ) : null}

          {txType === "cash_withdrawal" ? (
            <>
              <label className="block">
                <Label hint="masuk ke saldo bank">Admin dalam</Label>
                <MoneyInput value={adminIn} onValueChange={setAdminIn} />
              </label>
              <label className="block">
                <Label hint="dibayar tunai">Admin luar</Label>
                <MoneyInput value={adminOut} onValueChange={setAdminOut} />
              </label>
            </>
          ) : null}

          {txType === "transfer" || txType === "transfer_service" ? (
            <label className="block">
              <Label>Admin loket</Label>
              <MoneyInput value={adminCounter} onValueChange={setAdminCounter} />
            </label>
          ) : null}

          {txType === "transfer" || txType === "cash_withdrawal" ? (
            <label className="block">
              <Label>Admin bank</Label>
              <MoneyInput value={adminBank} onValueChange={setAdminBank} />
            </label>
          ) : null}
        </div>
      )}

      <label className="block">
        <Label hint="opsional">Keterangan</Label>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} placeholder="Catatan tambahan" />
      </label>

      {autoAdmin?.auto_admin_enabled ? (
        <Alert tone="info">Admin otomatis aktif — nominal admin terisi sendiri saat nominal masuk rentang aturan.</Alert>
      ) : null}
    </Modal>
  );
}
