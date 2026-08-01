"use client";

import type { ReactNode } from "react";
import type { Meta } from "@/lib/types";
import { Button, EmptyState, ErrorState, LoadingBlock, Select } from "./ui";

export type Column<T> = {
  header: string;
  cell: (row: T, index: number) => ReactNode;
  align?: "left" | "right" | "center";
  width?: string;
};

export function DataTable<T>({
  columns,
  rows,
  loading,
  error,
  meta,
  onPageChange,
  onPerPageChange,
  emptyTitle = "Belum ada data",
  emptyDescription,
  onRetry,
  toolbar,
}: {
  columns: Column<T>[];
  rows: T[] | undefined;
  loading?: boolean;
  error?: Error;
  meta?: Meta;
  onPageChange?: (page: number) => void;
  onPerPageChange?: (perPage: number) => void;
  emptyTitle?: string;
  emptyDescription?: string;
  onRetry?: () => void;
  toolbar?: ReactNode;
}) {
  const showBody = !loading && !error && rows && rows.length > 0;

  return (
    <div className="glass animate-rise overflow-hidden">
      {toolbar ? <div className="border-b border-white/10 p-4">{toolbar}</div> : null}

      {loading ? <LoadingBlock rows={6} /> : null}
      {error ? <ErrorState message={error.message} onRetry={onRetry} /> : null}
      {!loading && !error && (!rows || rows.length === 0) ? (
        <EmptyState title={emptyTitle} description={emptyDescription} />
      ) : null}

      {showBody ? (
        <div className="overflow-x-auto">
          <table className="w-full min-w-[720px] border-collapse text-sm">
            <thead className="sticky top-0 z-10 bg-white/6 backdrop-blur-xl">
              <tr className="border-b border-white/12">
                {columns.map((column, i) => (
                  <th
                    key={i}
                    style={{ width: column.width }}
                    className={`whitespace-nowrap px-4 py-3.5 text-xs font-bold uppercase tracking-wider text-white/65 ${
                      column.align === "right" ? "text-right" : column.align === "center" ? "text-center" : "text-left"
                    }`}
                  >
                    {column.header}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((row, index) => (
                <tr key={index} className="row-anim border-b border-white/8 last:border-0">
                  {columns.map((column, i) => (
                    <td
                      key={i}
                      className={`px-4 py-3.5 align-top ${
                        column.align === "right" ? "text-right" : column.align === "center" ? "text-center" : "text-left"
                      }`}
                    >
                      {column.cell(row, index)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : null}

      {meta && meta.total > 0 ? (
        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-white/10 px-4 py-3 text-sm text-dim">
          <div className="flex items-center gap-2">
            {onPerPageChange ? (
              <>
                <span>Tampilkan</span>
                <Select
                  className="w-20 py-1.5 text-xs"
                  value={meta.per_page}
                  onChange={(e) => onPerPageChange(Number(e.target.value))}
                >
                  {[10, 15, 25, 50].map((n) => (
                    <option key={n} value={n}>
                      {n}
                    </option>
                  ))}
                </Select>
                <span>data</span>
              </>
            ) : null}
          </div>

          <div className="flex items-center gap-3">
            <span>
              Halaman {meta.page} dari {Math.max(meta.total_page, 1)} · {meta.total.toLocaleString("id-ID")} data
            </span>
            {onPageChange ? (
              <div className="flex gap-2">
                <Button
                  variant="ghost"
                  className="px-3 py-1.5 text-xs"
                  disabled={meta.page <= 1}
                  onClick={() => onPageChange(meta.page - 1)}
                >
                  Sebelumnya
                </Button>
                <Button
                  variant="ghost"
                  className="px-3 py-1.5 text-xs"
                  disabled={meta.page >= meta.total_page}
                  onClick={() => onPageChange(meta.page + 1)}
                >
                  Berikutnya
                </Button>
              </div>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}
