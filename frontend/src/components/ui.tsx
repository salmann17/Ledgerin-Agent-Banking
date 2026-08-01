"use client";

import { useEffect, type ButtonHTMLAttributes, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes, type TextareaHTMLAttributes } from "react";
import { rupiah } from "@/lib/format";

export function Card({ children, className = "", soft = false }: { children: ReactNode; className?: string; soft?: boolean }) {
  return <div className={`${soft ? "glass-soft" : "glass"} animate-rise p-5 ${className}`}>{children}</div>;
}

export function SectionTitle({ title, description, action }: { title: string; description?: string; action?: ReactNode }) {
  return (
    <div className="animate-rise flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 className="text-2xl font-bold tracking-tight sm:text-3xl">{title}</h1>
        {description ? <p className="mt-1.5 text-sm text-dim">{description}</p> : null}
      </div>
      {action}
    </div>
  );
}

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "neutral" | "ghost" | "danger";
  loading?: boolean;
};

export function Button({ variant = "neutral", loading, children, className = "", disabled, ...rest }: ButtonProps) {
  const base =
    "inline-flex items-center justify-center gap-2 px-4 py-2.5 text-sm font-semibold transition active:scale-[0.985] disabled:opacity-45 disabled:cursor-not-allowed disabled:active:scale-100";
  const styles: Record<string, string> = {
    primary: "btn-primary",
    neutral: "neu text-white/90",
    ghost: "rounded-[12px] border border-white/12 text-white/75 hover:text-white hover:border-white/30 hover:bg-white/5",
    danger: "rounded-[12px] border border-rose-400/35 text-rose-300 hover:bg-rose-500/12 hover:border-rose-400/60",
  };
  return (
    <button className={`${base} ${styles[variant]} ${className}`} disabled={disabled || loading} {...rest}>
      {loading ? <Spinner size={14} /> : null}
      {children}
    </button>
  );
}

export function Spinner({ size = 18 }: { size?: number }) {
  return (
    <span
      className="inline-block animate-spin rounded-full border-2 border-white/25 border-t-white/85"
      style={{ width: size, height: size }}
    />
  );
}

export function Label({ children, hint }: { children: ReactNode; hint?: string }) {
  return (
    <span className="mb-1.5 flex items-baseline justify-between gap-2">
      <span className="text-sm font-medium text-dim">{children}</span>
      {hint ? <span className="text-xs text-faint">{hint}</span> : null}
    </span>
  );
}

export function Input({ className = "", ...rest }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={`field w-full px-3.5 py-2.5 text-sm ${className}`} {...rest} />;
}

export function Select({ className = "", children, ...rest }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select className={`field w-full px-3.5 py-2.5 text-sm ${className}`} {...rest}>
      {children}
    </select>
  );
}

export function Textarea({ className = "", ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea className={`field w-full px-3.5 py-2.5 text-sm ${className}`} rows={3} {...rest} />;
}

export function MoneyInput({
  value,
  onValueChange,
  ...rest
}: Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange"> & {
  value: number;
  onValueChange: (value: number) => void;
}) {
  return (
    <div className="relative">
      <span className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-xs text-faint">Rp</span>
      <input
        inputMode="numeric"
        className="field num w-full py-2.5 pl-9 pr-3.5 text-sm"
        value={value === 0 ? "" : value.toLocaleString("id-ID")}
        onChange={(e) => {
          const digits = e.target.value.replace(/\D/g, "");
          onValueChange(digits ? Number(digits) : 0);
        }}
        {...rest}
      />
    </div>
  );
}

export function Money({ value, className = "", colored = false }: { value: number; className?: string; colored?: boolean }) {
  const tone = !colored ? "" : value > 0 ? "text-[color:var(--color-profit)]" : value < 0 ? "text-[color:var(--color-loss)]" : "";
  return <span className={`num ${tone} ${className}`}>{rupiah(value)}</span>;
}

export type KpiTone = "default" | "profit" | "loss" | "accent" | "brand" | "warn" | "violet" | "info";

const KPI_TONE_CLASS: Record<KpiTone, string> = {
  default: "tone-neutral",
  brand: "tone-brand",
  profit: "tone-profit",
  loss: "tone-loss",
  accent: "tone-info",
  info: "tone-info",
  warn: "tone-warn",
  violet: "tone-violet",
};

export function KpiTile({
  label,
  value,
  hint,
  tone = "default",
  icon,
}: {
  label: string;
  value: string;
  hint?: string;
  tone?: KpiTone;
  icon?: ReactNode;
}) {
  return (
    <div className={`stat ${KPI_TONE_CLASS[tone]} p-4 pl-5`}>
      <div className="flex items-start justify-between gap-2">
        <p className="text-xs font-semibold uppercase tracking-wide text-white/60">{label}</p>
        {icon ? <span className="tone-text text-base leading-none opacity-80">{icon}</span> : null}
      </div>
      <p className={`num mt-2 text-xl font-bold sm:text-2xl ${tone === "default" ? "text-white" : "tone-text"}`}>{value}</p>
      {hint ? <p className="mt-1 text-xs text-white/55">{hint}</p> : null}
    </div>
  );
}

export function Skeleton({ className = "h-4 w-full" }: { className?: string }) {
  return <span className={`skeleton block ${className}`} />;
}

export function StatusPill({ tone, children }: { tone: "ok" | "warn" | "danger" | "muted"; children: ReactNode }) {
  const tones: Record<string, string> = {
    ok: "bg-emerald-400/15 text-emerald-300 border-emerald-400/35",
    warn: "bg-amber-400/15 text-amber-300 border-amber-400/35",
    danger: "bg-rose-400/15 text-rose-300 border-rose-400/35",
    muted: "bg-white/8 text-white/70 border-white/16",
  };
  return (
    <span className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold ${tones[tone]}`}>
      {children}
    </span>
  );
}

export function EmptyState({ title, description, action }: { title: string; description?: string; action?: ReactNode }) {
  return (
    <div className="animate-fade flex flex-col items-center justify-center gap-2 px-6 py-14 text-center">
      <p className="text-base font-semibold text-white/85">{title}</p>
      {description ? <p className="max-w-sm text-sm text-faint">{description}</p> : null}
      {action ? <div className="mt-3">{action}</div> : null}
    </div>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 px-6 py-12 text-center">
      <p className="text-sm text-[color:var(--color-loss)]">{message}</p>
      {onRetry ? (
        <Button variant="ghost" onClick={onRetry}>
          Coba lagi
        </Button>
      ) : null}
    </div>
  );
}

export function LoadingBlock({ label = "Memuat data…", rows = 0 }: { label?: string; rows?: number }) {
  if (rows > 0) {
    return (
      <div className="space-y-2 p-4" aria-busy="true" aria-label={label}>
        {Array.from({ length: rows }).map((_, i) => (
          <Skeleton key={i} className="h-9 w-full" />
        ))}
      </div>
    );
  }
  return (
    <div className="animate-fade flex items-center justify-center gap-3 px-6 py-14 text-sm text-dim">
      <Spinner /> {label}
    </div>
  );
}

export function Modal({
  open,
  title,
  description,
  onClose,
  children,
  footer,
  wide = false,
}: {
  open: boolean;
  title: string;
  description?: string;
  onClose: () => void;
  children: ReactNode;
  footer?: ReactNode;
  wide?: boolean;
}) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = "";
    };
  }, [open, onClose]);

  if (!open) return null;

  return (
    <div className="animate-fade fixed inset-0 z-50 flex items-end justify-center overflow-y-auto bg-black/80 p-0 backdrop-blur-md sm:items-center sm:p-6">
      <div
        className={`animate-pop my-0 w-full ${wide ? "sm:max-w-3xl" : "sm:max-w-lg"} max-h-[92vh] overflow-y-auto rounded-b-none border border-white/14 bg-[color:var(--color-surface)] p-5 shadow-[0_28px_60px_-20px_rgba(0,0,0,0.95)] sm:rounded-[18px]`}
        role="dialog"
        aria-modal="true"
      >
        <div className="mb-4 flex items-start justify-between gap-4">
          <div>
            <h2 className="text-lg font-bold tracking-tight">{title}</h2>
            {description ? <p className="mt-1 text-sm text-dim">{description}</p> : null}
          </div>
          <button
            onClick={onClose}
            className="rounded-lg px-2 py-1 text-xl leading-none text-white/50 transition hover:rotate-90 hover:text-white"
            aria-label="Tutup"
          >
            ×
          </button>
        </div>
        <div className="space-y-4">{children}</div>
        {footer ? <div className="mt-6 flex flex-wrap justify-end gap-2">{footer}</div> : null}
      </div>
    </div>
  );
}

export function Toggle({ checked, onChange, label }: { checked: boolean; onChange: (v: boolean) => void; label?: string }) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      onClick={() => onChange(!checked)}
      className={`relative h-7 w-12 shrink-0 rounded-full border transition-colors duration-200 ${
        checked ? "border-[color:var(--color-brand)] bg-[color:var(--color-brand)]/35" : "border-white/15 bg-white/8"
      }`}
    >
      <span
        className={`absolute top-1 h-5 w-5 rounded-full shadow transition-all duration-200 ${
          checked ? "left-6 bg-[color:var(--color-brand)]" : "left-1 bg-white/45"
        }`}
      />
    </button>
  );
}

export function Segmented<T extends string>({
  options,
  value,
  onChange,
}: {
  options: { value: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
}) {
  return (
    <div className="neu inline-flex gap-1 p-1">
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          onClick={() => onChange(option.value)}
          className={`rounded-[9px] px-3 py-1.5 text-xs font-semibold transition duration-200 ${
            value === option.value
              ? "bg-[color:var(--color-brand)] text-white shadow-[0_6px_16px_-8px_rgba(47,107,255,0.9)]"
              : "text-white/60 hover:bg-white/6 hover:text-white/90"
          }`}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}

export function Alert({ tone, children }: { tone: "error" | "info" | "success"; children: ReactNode }) {
  const tones: Record<string, string> = {
    error: "border-rose-400/35 bg-rose-500/12 text-rose-200",
    info: "border-cyan-400/30 bg-cyan-500/12 text-cyan-100",
    success: "border-emerald-400/30 bg-emerald-500/12 text-emerald-200",
  };
  return <div className={`animate-rise rounded-[12px] border px-3.5 py-2.5 text-sm font-medium ${tones[tone]}`}>{children}</div>;
}
