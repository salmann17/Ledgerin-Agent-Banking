"use client";

import { useEffect, useMemo, useState } from "react";
import { api } from "@/lib/api";
import { useData } from "@/lib/hooks";
import type { PermissionEntry } from "@/lib/types";
import { Alert, Button, Card, LoadingBlock, SectionTitle, Toggle } from "./ui";

export function PermissionEditor({ role, title, description }: { role: "staff" | "supervisor"; title: string; description: string }) {
  const { data, loading, error, mutate } = useData<PermissionEntry[]>(`/permissions/${role}`);
  const [draft, setDraft] = useState<Record<string, boolean>>({});
  const [notice, setNotice] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!data) return;
    setDraft(Object.fromEntries(data.map((p) => [p.key, p.allowed])));
  }, [data]);

  const groups = useMemo(() => {
    const map = new Map<string, PermissionEntry[]>();
    for (const item of data ?? []) {
      const list = map.get(item.group) ?? [];
      list.push(item);
      map.set(item.group, list);
    }
    return Array.from(map.entries());
  }, [data]);

  const berubah = (data ?? []).some((p) => draft[p.key] !== p.allowed);

  async function simpan() {
    setNotice("");
    setSaving(true);
    try {
      await api(`/permissions/${role}`, { method: "PUT", body: { permissions: draft } });
      setNotice("Perubahan hak akses disimpan.");
      void mutate();
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "Gagal menyimpan");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="space-y-5">
      <SectionTitle
        title={title}
        description={description}
        action={
          <Button variant="primary" onClick={() => void simpan()} loading={saving} disabled={!berubah}>
            Simpan perubahan
          </Button>
        }
      />

      {notice ? <Alert tone="success">{notice}</Alert> : null}
      {error ? <Alert tone="error">{error.message}</Alert> : null}
      {loading ? <LoadingBlock /> : null}

      <div className="grid gap-4 lg:grid-cols-2">
        {groups.map(([group, items]) => (
          <Card key={group}>
            <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-faint">{group}</p>
            <div className="space-y-1">
              {items.map((item) => (
                <div key={item.key} className="flex items-center justify-between gap-3 rounded-[12px] px-2 py-2 hover:bg-white/4">
                  <span className="text-sm text-white/85">{item.label}</span>
                  <Toggle
                    checked={draft[item.key] ?? false}
                    onChange={(v) => setDraft((prev) => ({ ...prev, [item.key]: v }))}
                    label={item.label}
                  />
                </div>
              ))}
            </div>
          </Card>
        ))}
      </div>
    </div>
  );
}
