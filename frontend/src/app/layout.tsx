import type { Metadata } from "next";
import { AuthProvider } from "@/lib/auth";
import "./globals.css";

export const metadata: Metadata = {
  title: "Ledgerin — Manajemen Kas & Saldo Agen",
  description: "Platform pencatatan transaksi, saldo, dan profit untuk agen keuangan multi-outlet.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="id">
      <body>
        <div className="mesh-bg" aria-hidden />
        <div className="mesh-accent" aria-hidden />
        <AuthProvider>{children}</AuthProvider>
      </body>
    </html>
  );
}
