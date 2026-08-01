"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";
import { Alert, Button, Input, Label } from "@/components/ui";

export default function LoginPage() {
  const { login, me, loading } = useAuth();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!loading && me) router.replace("/dashboard");
  }, [me, loading, router]);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (!email.trim() || !password) {
      setError("Email dan password wajib diisi.");
      return;
    }
    setSubmitting(true);
    try {
      await login(email.trim(), password);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal masuk");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center px-4 py-10">
      <div className="w-full max-w-md">
        <div className="animate-rise mb-7 text-center">
          <span className="live-dot mx-auto mb-3 flex h-14 w-14 items-center justify-center rounded-[16px] bg-[color:var(--color-brand)] text-2xl font-black text-white">
            L
          </span>
          <p className="text-3xl font-black tracking-tight text-white">Ledgerin</p>
          <p className="mt-2 text-sm text-dim">Kas, saldo, dan profit agen dalam satu pembukuan.</p>
        </div>

        <form onSubmit={onSubmit} className="glass animate-pop space-y-4 p-6">
          <h1 className="text-lg font-bold">Masuk ke akun</h1>

          {error ? <Alert tone="error">{error}</Alert> : null}

          <label className="block">
            <Label>Email</Label>
            <Input
              type="email"
              autoComplete="email"
              placeholder="nama@usaha.id"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </label>

          <label className="block">
            <Label>Password</Label>
            <Input
              type="password"
              autoComplete="current-password"
              placeholder="••••••••"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </label>

          <Button type="submit" variant="primary" className="w-full" loading={submitting}>
            Masuk
          </Button>

          <p className="text-center text-sm text-dim">
            Belum punya akun usaha?{" "}
            <Link href="/register" className="text-white/85 underline decoration-white/30 underline-offset-4">
              Daftar sekarang
            </Link>
          </p>
        </form>
      </div>
    </main>
  );
}
