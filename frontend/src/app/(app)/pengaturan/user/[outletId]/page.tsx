"use client";

import { use, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import type { OutletUser } from "@/lib/types";
import { OutletSwitcher } from "@/components/OutletNav";
import { DataTable, type Column } from "@/components/DataTable";
import { Alert, Button, Input, Label, Modal, SectionTitle, Select, StatusPill } from "@/components/ui";

export default function DetailUserPage({ params }: { params: Promise<{ outletId: string }> }) {
  const { outletId } = use(params);
  const id = Number(outletId);
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<OutletUser | null>(null);
  const [notice, setNotice] = useState("");

  const list = useData<OutletUser[]>(`/outlets/${id}/users`);

  async function toggleStatus(user: OutletUser, enabled: boolean) {
    try {
      await api(`/users/${user.id}/status`, { method: "PATCH", body: { enabled } });
      setNotice(enabled ? "Akun diaktifkan." : "Akun dinonaktifkan.");
      void list.mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal mengubah status");
    }
  }

  const columns: Column<OutletUser>[] = [
    { header: "No", cell: (_r, i) => <span className="num text-sm text-faint">{i + 1}</span>, width: "56px" },
    {
      header: "Nama",
      cell: (row) => (
        <div>
          <p className="text-sm font-medium">{row.full_name}</p>
          <p className="text-sm text-faint">{row.email}</p>
        </div>
      ),
    },
    { header: "Username", cell: (row) => <span className="num text-sm">{row.username}</span> },
    { header: "No WA", cell: (row) => <span className="num text-sm text-dim">{row.whatsapp ?? "-"}</span> },
    {
      header: "Role",
      cell: (row) => <StatusPill tone={row.role === "admin" ? "warn" : "muted"}>{row.role === "admin" ? "Admin" : row.role === "staff" ? "Pegawai" : row.role}</StatusPill>,
    },
    {
      header: "Status akun",
      cell: (row) => <StatusPill tone={row.is_active ? "ok" : "danger"}>{row.is_active ? "Aktif" : "Nonaktif"}</StatusPill>,
    },
    {
      header: "Aksi",
      align: "center",
      cell: (row) => (
        <div className="flex justify-center gap-1.5">
          <Button variant="ghost" className="px-2.5 py-1 text-sm" onClick={() => { setEditing(row); setFormOpen(true); }}>Edit</Button>
          {row.role === "staff" ? (
            <Button
              variant={row.is_active ? "danger" : "primary"}
              className="px-2.5 py-1 text-sm"
              onClick={() => void toggleStatus(row, !row.is_active)}
            >
              {row.is_active ? "Nonaktifkan" : "Aktifkan"}
            </Button>
          ) : null}
        </div>
      ),
    },
  ];

  return (
    <div className="space-y-5">
      <OutletSwitcher basePath="/pengaturan/user" outletId={id} />
      <SectionTitle
        title="Detail user toko"
        description="Kelola pegawai dan admin yang bertugas di toko ini."
        action={<Button variant="primary" onClick={() => { setEditing(null); setFormOpen(true); }}>+ Tambah user</Button>}
      />

      {notice ? <Alert tone="info">{notice}</Alert> : null}

      <DataTable
        columns={columns}
        rows={list.data}
        loading={list.loading}
        error={list.error}
        onRetry={() => void list.mutate()}
        emptyTitle="Belum ada user di toko ini"
      />

      <UserForm
        open={formOpen}
        outletId={id}
        user={editing}
        onClose={() => setFormOpen(false)}
        onSaved={() => { void list.mutate(); setNotice("Data user tersimpan."); }}
      />
    </div>
  );
}

function UserForm({
  open, outletId, user, onClose, onSaved,
}: {
  open: boolean;
  outletId: number;
  user: OutletUser | null;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [form, setForm] = useState({
    email: "", username: "", password: "", full_name: "",
    first_name: "", last_name: "", whatsapp: "", role: "staff",
  });
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setError("");
    setForm({
      email: user?.email ?? "",
      username: user?.username ?? "",
      password: "",
      full_name: user?.full_name ?? "",
      first_name: user?.first_name ?? "",
      last_name: user?.last_name ?? "",
      whatsapp: user?.whatsapp ?? "",
      role: user?.role ?? "staff",
    });
  }, [open, user]);

  function update(key: keyof typeof form, value: string) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  async function submit() {
    setError("");
    if (!form.email || !form.username || !form.full_name) return setError("Email, username, dan nama lengkap wajib diisi.");
    if (!user && form.password.length < 8) return setError("Password minimal 8 karakter.");

    setSaving(true);
    try {
      if (user) {
        await api(`/users/${user.id}`, {
          method: "PUT",
          body: {
            email: form.email,
            username: form.username,
            password: form.password || null,
            full_name: form.full_name,
            first_name: form.first_name || null,
            last_name: form.last_name || null,
            whatsapp: form.whatsapp || null,
            role: form.role,
            outlet_id: form.role === "supervisor" ? null : outletId,
          },
        });
      } else {
        await api("/users", {
          method: "POST",
          body: {
            outlet_id: form.role === "supervisor" ? null : outletId,
            email: form.email,
            username: form.username,
            password: form.password,
            full_name: form.full_name,
            first_name: form.first_name,
            last_name: form.last_name,
            whatsapp: form.whatsapp,
            role: form.role,
          },
        });
      }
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
      title={user ? "Edit user" : "Tambah user"}
      wide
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
          <Label>Nama lengkap</Label>
          <Input value={form.full_name} onChange={(e) => update("full_name", e.target.value)} />
        </label>
        <label className="block">
          <Label>Role</Label>
          <Select value={form.role} onChange={(e) => update("role", e.target.value)}>
            <option value="staff">Pegawai</option>
            <option value="admin">Admin toko</option>
            <option value="supervisor">Supervisor</option>
          </Select>
        </label>
        <label className="block">
          <Label>Nama depan</Label>
          <Input value={form.first_name} onChange={(e) => update("first_name", e.target.value)} />
        </label>
        <label className="block">
          <Label>Nama belakang</Label>
          <Input value={form.last_name} onChange={(e) => update("last_name", e.target.value)} />
        </label>
        <label className="block">
          <Label>Email</Label>
          <Input type="email" value={form.email} onChange={(e) => update("email", e.target.value)} />
        </label>
        <label className="block">
          <Label>Username</Label>
          <Input value={form.username} onChange={(e) => update("username", e.target.value)} />
        </label>
        <label className="block">
          <Label>No WhatsApp</Label>
          <Input value={form.whatsapp} onChange={(e) => update("whatsapp", e.target.value)} />
        </label>
        <label className="block">
          <Label hint={user ? "kosongkan bila tidak diubah" : "minimal 8 karakter"}>Password</Label>
          <Input type="password" value={form.password} onChange={(e) => update("password", e.target.value)} />
        </label>
      </div>
    </Modal>
  );
}
