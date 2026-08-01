"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useData } from "@/lib/hooks";
import type { Outlet } from "@/lib/types";
import { Card, EmptyState, ErrorState, LoadingBlock, Select, StatusPill } from "./ui";

const OUTLET_TONES = ["tone-brand", "tone-info", "tone-violet", "tone-profit", "tone-warn"];

export function OutletPicker({ basePath, title, description }: { basePath: string; title: string; description: string }) {
  const { data, loading, error, mutate } = useData<Outlet[]>("/outlets");

  if (loading) return <LoadingBlock />;
  if (error) return <ErrorState message={error.message} onRetry={() => void mutate()} />;
  if (!data || data.length === 0)
    return (
      <Card>
        <EmptyState
          title="Belum ada toko"
          description="Tambahkan toko terlebih dahulu di menu Pengaturan → Manajemen Toko & User."
        />
      </Card>
    );

  return (
    <div className="space-y-5">
      <div className="animate-rise">
        <h1 className="text-2xl font-bold tracking-tight sm:text-3xl">{title}</h1>
        <p className="mt-1.5 text-sm text-dim">{description}</p>
      </div>
      <div className="stagger grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {data.map((outlet, i) => (
          <Link
            key={outlet.id}
            href={`${basePath}/${outlet.id}`}
            className={`stat ${OUTLET_TONES[i % OUTLET_TONES.length]} flex flex-col gap-3 p-5 pl-6`}
          >
            <div className="flex items-start justify-between gap-3">
              <div className="tone-text flex h-11 w-11 items-center justify-center rounded-[12px] bg-white/10 text-lg">🏪</div>
              {outlet.is_24h ? <StatusPill tone="ok">24 Jam</StatusPill> : null}
            </div>
            <div>
              <p className="text-base font-bold">{outlet.name}</p>
              <p className="mt-1 text-sm text-dim">Pilih untuk mengelola kasir toko ini</p>
            </div>
            <p className="num text-sm font-semibold text-white/70">{outlet.total_staff} pegawai</p>
          </Link>
        ))}
      </div>
    </div>
  );
}

export function OutletSwitcher({ basePath, outletId }: { basePath: string; outletId: number }) {
  const router = useRouter();
  const { data } = useData<Outlet[]>("/outlets");
  const active = data?.find((o) => o.id === outletId);

  return (
    <Card soft className="flex flex-wrap items-center justify-between gap-3 py-3">
      <div className="flex items-center gap-3">
        <span className="live-dot h-2 w-2 rounded-full bg-[color:var(--color-brand)]" aria-hidden />
        <span className="text-sm text-faint">Toko aktif</span>
        <span className="text-base font-bold">{active?.name ?? "…"}</span>
      </div>
      <div className="flex items-center gap-2">
        <Select
          className="w-52 py-2 text-sm"
          value={outletId}
          onChange={(e) => router.push(`${basePath}/${e.target.value}`)}
          aria-label="Pindah toko"
        >
          {(data ?? []).map((outlet) => (
            <option key={outlet.id} value={outlet.id}>
              {outlet.name}
            </option>
          ))}
        </Select>
      </div>
    </Card>
  );
}
