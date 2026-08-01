"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import type { Outlet, OutletUser, SupervisorAssignment } from "@/lib/types";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Card, Input, Label, Modal, SectionTitle, Select, Toggle } from "@/components/ui";

type SupervisorSettings = { supervisor_mode: "central" | "per_outlet"; assignments: SupervisorAssignment[] };

export default function ManajemenTokoUserPage() {
  const outlets = useData<Outlet[]>("/outlets");
  const supervisor = useData<SupervisorSettings>("/settings/supervisor");
  const users = useData<OutletUser[]>("/users");
  const [assignOpen, setAssignOpen] = useState(false);
  const [outletForm, setOutletForm] = useState<{ open: boolean; outlet: Outlet | null }>({ open: false, outlet: null });
  const [notice, setNotice] = useState("");

  async function ubahMode(mode: "central" | "per_outlet") {
    if (!window.confirm("Mengubah metode supervisor akan menghapus semua penugasan supervisor saat ini. Lanjutkan?")) return;
    try {
      await api("/settings/supervisor-mode", { method: "PUT", body: { supervisor_mode: mode } });
      setNotice("Metode supervisor diperbarui.");
      void supervisor.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal mengubah metode");
    }
  }

  async function hapusPenugasan(id: number) {
    try {
      await api(`/supervisors/${id}`, { method: "DELETE" });
      setNotice("Penugasan supervisor dihapus.");
      void supervisor.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  async function toggle24h(outlet: Outlet, enabled: boolean) {
    try {
      await api(`/outlets/${outlet.id}/24h`, { method: "PATCH", body: { enabled } });
      void outlets.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal memperbarui toko");
    }
  }

  async function hapusToko(outlet: Outlet) {
    if (!window.confirm(`Hapus toko "${outlet.name}"? Toko yang sudah punya transaksi tidak bisa dihapus.`)) return;
    try {
      await api(`/outlets/${outlet.id}`, { method: "DELETE" });
      setNotice("Toko dihapus.");
      void outlets.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menghapus toko");
    }
  }

  const columns: Column<Outlet>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{i + 1}</span>, width: "56px" },
    {
      header: "24 jam?",
      align: "center",
      cell: (row) => <Toggle checked={row.is_24h} onChange={(v) => void toggle24h(row, v)} label={`Toko 24 jam ${row.name}`} />,
    },
    {
      header: "Nama toko",
      cell: (row) => (
        <div>
          <p className="text-sm font-semibold text-white">{row.name}</p>
          {row.address ? <p className="text-sm text-faint">{row.address}</p> : null}
        </div>
      ),
    },
    { header: "Total pegawai", align: "right", cell: (row) => <span className="num text-sm">{row.total_staff}</span> },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => (
        <div className="flex flex-wrap justify-center gap-2">
          <Link href={`/pengaturan/user/${row.id}`} className="neu inline-flex px-3 py-1.5 text-sm text-white/90">
            Kelola user
          </Link>
          <Button variant="ghost" className="px-3 py-1.5 text-sm" onClick={() => setOutletForm({ open: true, outlet: row })}>
            Perbarui
          </Button>
          <Button variant="danger" className="px-3 py-1.5 text-sm" onClick={() => void hapusToko(row)}>
            Hapus
          </Button>
        </div>
      ),
    },
  ];

  const mode = supervisor.data?.supervisor_mode ?? "central";

  return (
    <div className="space-y-5">
      <SectionTitle title="Manajemen Toko & User" description="Atur metode supervisor, daftar toko, dan pegawai tiap toko." />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <Card className="space-y-4">
        <div>
          <p className="text-sm font-semibold">Pilih metode supervisor</p>
          <p className="mt-1 text-sm text-dim">
            Jika memilih satu supervisor untuk semua cabang, satu supervisor pusat mengelola seluruh cabang dan kamu tidak
            perlu mengatur supervisor per cabang.
          </p>
        </div>

        <label className="block max-w-md">
          <Label>Metode</Label>
          <Select value={mode} onChange={(e) => void ubahMode(e.target.value as "central" | "per_outlet")}>
            <option value="central">Satu supervisor untuk semua cabang</option>
            <option value="per_outlet">Setiap cabang punya supervisor sendiri</option>
          </Select>
        </label>

        <div className="space-y-2">
          {(supervisor.data?.assignments ?? []).length === 0 ? (
            <p className="text-sm text-faint">Belum ada supervisor ditugaskan.</p>
          ) : null}
          {(supervisor.data?.assignments ?? []).map((a) => (
            <div key={a.id} className="flex flex-wrap items-center justify-between gap-3 rounded-[12px] border border-white/10 px-3.5 py-2.5">
              <span className="text-sm">
                Supervisor {a.outlet_name ? `cabang ${a.outlet_name}` : "pusat"}: <strong>{a.user_name}</strong>
              </span>
              <div className="flex gap-2">
                <Button variant="ghost" className="px-3 py-1 text-sm" onClick={() => setAssignOpen(true)}>Ganti</Button>
                <Button variant="danger" className="px-3 py-1 text-sm" onClick={() => void hapusPenugasan(a.id)}>Hapus</Button>
              </div>
            </div>
          ))}
          <Button className="mt-1" onClick={() => setAssignOpen(true)}>+ Tugaskan supervisor</Button>
        </div>
      </Card>

      <DataTable
        columns={columns}
        rows={outlets.data}
        loading={outlets.loading}
        error={outlets.error}
        onRetry={() => void outlets.mutate()}
        emptyTitle="Belum ada toko"
        emptyDescription="Tambahkan toko pertama kamu untuk mulai mencatat transaksi, saldo, dan profit."
        toolbar={
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-sm font-semibold text-white">Daftar toko</p>
            <Button variant="primary" onClick={() => setOutletForm({ open: true, outlet: null })}>
              + Tambah toko
            </Button>
          </div>
        }
      />

      <OutletModal
        open={outletForm.open}
        outlet={outletForm.outlet}
        onClose={() => setOutletForm({ open: false, outlet: null })}
        onSaved={(pesan) => { void outlets.mutate(); setNotice(pesan); }}
      />

      <AssignModal
        open={assignOpen}
        mode={mode}
        outlets={outlets.data ?? []}
        supervisors={(users.data ?? []).filter((u) => u.role === "supervisor")}
        onClose={() => setAssignOpen(false)}
        onSaved={() => { void supervisor.mutate(); setNotice("Supervisor ditugaskan."); }}
      />
    </div>
  );
}

function OutletModal({
  open, outlet, onClose, onSaved,
}: {
  open: boolean;
  outlet: Outlet | null;
  onClose: () => void;
  onSaved: (pesan: string) => void;
}) {
  const [name, setName] = useState("");
  const [address, setAddress] = useState("");
  const [is24h, setIs24h] = useState(false);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    setName(outlet?.name ?? "");
    setAddress(outlet?.address ?? "");
    setIs24h(outlet?.is_24h ?? false);
  }, [open, outlet]);

  async function submit() {
    setError("");
    if (!name.trim()) return setError("Nama toko wajib diisi.");

    setSaving(true);
    try {
      const body = { name: name.trim(), address: address.trim() || null, is_24h: is24h };
      if (outlet) {
        await api(`/outlets/${outlet.id}`, { method: "PUT", body });
        onSaved("Toko diperbarui.");
      } else {
        await api("/outlets", { method: "POST", body });
        onSaved("Toko ditambahkan. Lanjutkan dengan mengisi sumber dana di menu Saldo Awal.");
      }
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan toko");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={outlet ? "Perbarui toko" : "Tambah toko"}
      description={outlet ? "Ubah nama, alamat, atau status 24 jam toko." : "Toko baru langsung tersedia di seluruh menu."}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}

      <label className="block">
        <Label>Nama toko</Label>
        <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="mis. Gresik Kota" />
      </label>

      <label className="block">
        <Label hint="opsional">Alamat</Label>
        <Input value={address} onChange={(e) => setAddress(e.target.value)} placeholder="Jl. ..." />
      </label>

      <div className="flex items-center justify-between gap-3 rounded-[12px] border border-white/10 px-3.5 py-2.5">
        <span className="text-sm">Toko buka 24 jam</span>
        <Toggle checked={is24h} onChange={setIs24h} label="Toko buka 24 jam" />
      </div>
    </Modal>
  );
}

function AssignModal({
  open, mode, outlets, supervisors, onClose, onSaved,
}: {
  open: boolean;
  mode: "central" | "per_outlet";
  outlets: Outlet[];
  supervisors: OutletUser[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const [userId, setUserId] = useState("");
  const [outletId, setOutletId] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  async function submit() {
    setError("");
    if (!userId) return setError("Supervisor wajib dipilih.");
    if (mode === "per_outlet" && !outletId) return setError("Cabang wajib dipilih.");

    setSaving(true);
    try {
      await api("/supervisors", {
        method: "POST",
        body: { user_id: Number(userId), outlet_id: mode === "per_outlet" ? Number(outletId) : null },
      });
      onSaved();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menugaskan");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Tugaskan supervisor"
      description={mode === "central" ? "Supervisor ini akan mengelola seluruh cabang." : "Supervisor ini hanya mengelola cabang terpilih."}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Batal</Button>
          <Button variant="primary" onClick={() => void submit()} loading={saving}>Simpan</Button>
        </>
      }
    >
      {error ? <Alert tone="error">{error}</Alert> : null}
      {supervisors.length === 0 ? (
        <Alert tone="info">Belum ada user dengan role supervisor. Tambahkan dulu lewat menu kelola user tiap toko.</Alert>
      ) : null}

      <label className="block">
        <Label>Supervisor</Label>
        <Select value={userId} onChange={(e) => setUserId(e.target.value)}>
          <option value="">Pilih supervisor</option>
          {supervisors.map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
        </Select>
      </label>

      {mode === "per_outlet" ? (
        <label className="block">
          <Label>Cabang</Label>
          <Select value={outletId} onChange={(e) => setOutletId(e.target.value)}>
            <option value="">Pilih cabang</option>
            {outlets.map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </Select>
        </label>
      ) : null}
    </Modal>
  );
}
