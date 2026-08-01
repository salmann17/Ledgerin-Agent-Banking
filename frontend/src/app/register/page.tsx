"use client";

import { useState } from "react";
import Link from "next/link";
import { useAuth } from "@/lib/auth";
import { Alert, Button, Input, Label } from "@/components/ui";

export default function RegisterPage() {
  const { register } = useAuth();
  const [form, setForm] = useState({
    business_name: "",
    owner_name: "",
    email: "",
    username: "",
    password: "",
    whatsapp: "",
  });
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  function update(key: keyof typeof form, value: string) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (!form.business_name || !form.owner_name || !form.email || !form.username) {
      setError("Nama usaha, nama pemilik, email, dan username wajib diisi.");
      return;
    }
    if (form.password.length < 8) {
      setError("Password minimal 8 karakter.");
      return;
    }
    setSubmitting(true);
    try {
      await register(form);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal mendaftar");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center px-4 py-10">
      <div className="w-full max-w-lg">
        <div className="animate-rise mb-7 text-center">
          <span className="live-dot mx-auto mb-3 flex h-14 w-14 items-center justify-center rounded-[16px] bg-[color:var(--color-brand)] text-2xl font-black text-white">
            L
          </span>
          <p className="text-3xl font-black tracking-tight text-white">Ledgerin</p>
          <p className="mt-2 text-sm text-dim">Daftarkan usaha agen kamu, gratis untuk mulai.</p>
        </div>

        <form onSubmit={onSubmit} className="glass animate-pop space-y-4 p-6">
          <h1 className="text-lg font-bold">Daftar akun usaha</h1>

          {error ? <Alert tone="error">{error}</Alert> : null}

          <label className="block">
            <Label>Nama usaha</Label>
            <Input placeholder="Agen Jaya Makmur" value={form.business_name} onChange={(e) => update("business_name", e.target.value)} />
          </label>

          <div className="grid gap-4 sm:grid-cols-2">
            <label className="block">
              <Label>Nama pemilik</Label>
              <Input placeholder="Budi Santoso" value={form.owner_name} onChange={(e) => update("owner_name", e.target.value)} />
            </label>
            <label className="block">
              <Label>No WhatsApp</Label>
              <Input placeholder="0812xxxxxxx" value={form.whatsapp} onChange={(e) => update("whatsapp", e.target.value)} />
            </label>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <label className="block">
              <Label>Email</Label>
              <Input type="email" placeholder="nama@usaha.id" value={form.email} onChange={(e) => update("email", e.target.value)} />
            </label>
            <label className="block">
              <Label>Username</Label>
              <Input placeholder="budi" value={form.username} onChange={(e) => update("username", e.target.value)} />
            </label>
          </div>

          <label className="block">
            <Label hint="Minimal 8 karakter">Password</Label>
            <Input type="password" value={form.password} onChange={(e) => update("password", e.target.value)} />
          </label>

          <Button type="submit" variant="primary" className="w-full" loading={submitting}>
            Buat akun usaha
          </Button>

          <p className="text-center text-xs text-dim">
            Sudah punya akun?{" "}
            <Link href="/login" className="text-white/85 underline decoration-white/30 underline-offset-4">
              Masuk di sini
            </Link>
          </p>
        </form>
      </div>
    </main>
  );
}
