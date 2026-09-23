"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";
import { Button, Spinner } from "@/components/ui";

type MenuItem = { href: string; label: string; roles?: string[] };
type MenuGroup = { label: string; items: MenuItem[] };

const MENU: MenuGroup[] = [
  {
    label: "Menu Utama",
    items: [
      { href: "/dashboard", label: "Dashboard" },
      { href: "/transaksi", label: "Transaksi" },
    ],
  },
  {
    label: "Kelola Data",
    items: [
      { href: "/pindah-saldo", label: "Pindah Saldo" },
      { href: "/ambil-saldo", label: "Ambil & Tambah Saldo" },
      { href: "/sumber-dana", label: "Saldo Awal" },
    ],
  },
  {
    label: "Operasional",
    items: [
      { href: "/pengeluaran", label: "Pengeluaran Toko" },
      { href: "/penggajian", label: "Penggajian Karyawan", roles: ["owner", "supervisor"] },
    ],
  },
  {
    label: "Utang Piutang",
    items: [
      { href: "/piutang", label: "Catat Hutang" },
      { href: "/pelanggan", label: "Pelanggan" },
    ],
  },
  {
    label: "Cetak Struk",
    items: [
      { href: "/struk/cetak", label: "Cetak Struk" },
      { href: "/struk/master-bank", label: "Master Bank" },
      { href: "/struk/pengaturan", label: "Pengaturan Struk" },
    ],
  },
  {
    label: "Laporan",
    items: [{ href: "/laporan", label: "Laporan Digital" }],
  },
  {
    label: "Pengaturan",
    items: [
      { href: "/pengaturan/user", label: "Manajemen Toko & User", roles: ["owner"] },
      { href: "/pengaturan/admin-otomatis", label: "Admin Otomatis", roles: ["owner"] },
      { href: "/pengaturan/akses", label: "Hak Akses Pegawai", roles: ["owner"] },
      { href: "/pengaturan/akses-supervisor", label: "Hak Akses Supervisor", roles: ["owner"] },
    ],
  },
];

export default function AppLayout({ children }: { children: React.ReactNode }) {
  const { me, loading, logout } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const [open, setOpen] = useState(false);

  useEffect(() => {
    if (!loading && !me) router.replace("/login");
  }, [me, loading, router]);

  useEffect(() => {
    setOpen(false);
  }, [pathname]);

  if (loading || !me) {
    return (
      <main className="flex min-h-screen items-center justify-center">
        <Spinner size={28} />
      </main>
    );
  }

  const groups = MENU.map((group) => ({
    ...group,
    items: group.items.filter((item) => !item.roles || item.roles.includes(me.user.role)),
  })).filter((group) => group.items.length > 0);

  const sidebar = (
    <nav className="flex h-full flex-col gap-6 overflow-y-auto p-5">
      <Link href="/dashboard" className="flex items-center gap-2.5">
        <span className="live-dot flex h-9 w-9 items-center justify-center rounded-[10px] bg-[color:var(--color-brand)] text-base font-black text-white">
          L
        </span>
        <span className="text-xl font-black tracking-tight text-white">Ledgerin</span>
      </Link>

      <div className="flex-1 space-y-5">
        {groups.map((group) => (
          <div key={group.label}>
            <p className="mb-2 px-2 text-xs font-bold uppercase tracking-widest text-faint">{group.label}</p>
            <div className="space-y-0.5">
              {group.items.map((item) => {
                const active = pathname === item.href || pathname.startsWith(`${item.href}/`);
                return (
                  <Link
                    key={item.href}
                    href={item.href}
                    className={`nav-item block rounded-[10px] px-3 py-2.5 text-sm ${
                      active ? "is-active bg-[color:var(--color-brand)]/16 font-semibold text-white" : "text-white/65 hover:bg-white/6 hover:text-white"
                    }`}
                  >
                    {item.label}
                  </Link>
                );
              })}
            </div>
          </div>
        ))}
      </div>

      <div className="glass-soft p-3.5">
        <p className="truncate text-sm font-semibold">{me.user.full_name}</p>
        <p className="mt-0.5 truncate text-xs text-faint">
          {roleLabel(me.user.role)}
          {me.outlet_name ? ` · ${me.outlet_name}` : ""}
        </p>
        <Button variant="ghost" className="mt-3 w-full py-2 text-xs" onClick={() => void logout()}>
          Keluar
        </Button>
      </div>
    </nav>
  );

  return (
    <div className="min-h-screen lg:flex">
      <aside className="fixed inset-y-0 left-0 z-40 hidden w-64 border-r border-white/10 bg-[color:var(--color-surface)]/85 backdrop-blur-xl lg:block">
        {sidebar}
      </aside>

      {open ? (
        <>
          <div className="animate-fade fixed inset-0 z-40 bg-black/65 lg:hidden" onClick={() => setOpen(false)} aria-hidden />
          <aside className="animate-rise fixed inset-y-0 left-0 z-50 w-72 border-r border-white/10 bg-[color:var(--color-surface)] lg:hidden">
            {sidebar}
          </aside>
        </>
      ) : null}

      <div className="flex-1 lg:ml-64">
        <header className="sticky top-0 z-30 flex items-center gap-3 border-b border-white/10 bg-[color:var(--color-surface)]/80 px-4 py-3 backdrop-blur-xl lg:hidden">
          <button
            onClick={() => setOpen(true)}
            className="neu px-3 py-2 text-sm"
            aria-label="Buka menu"
          >
            ☰
          </button>
          <span className="flex items-center gap-2 font-bold text-white">
            <span className="flex h-7 w-7 items-center justify-center rounded-lg bg-[color:var(--color-brand)] text-xs font-black">L</span>
            Ledgerin
          </span>
        </header>

        <main key={pathname} className="animate-fade mx-auto w-full max-w-[1400px] px-4 py-6 sm:px-6 lg:py-8">
          {children}
        </main>
      </div>
    </div>
  );
}

function roleLabel(role: string) {
  const map: Record<string, string> = {
    owner: "Pemilik",
    supervisor: "Supervisor",
    admin: "Admin Toko",
    staff: "Pegawai",
  };
  return map[role] ?? role;
}
