"use client";

import useSWR from "swr";
import { api, apiList } from "./api";
import type { Meta } from "./types";

export function useData<T>(path: string | null) {
  const { data, error, isLoading, mutate } = useSWR<T>(path, (p: string) => api<T>(p), {
    revalidateOnFocus: false,
    dedupingInterval: 4000,
  });
  return { data, error: error as Error | undefined, loading: isLoading, mutate };
}

type ListResult<T> = { data: T; meta?: Meta } & Record<string, unknown>;

export function useList<T>(path: string | null) {
  const { data, error, isLoading, mutate } = useSWR<ListResult<T>>(path, (p: string) => apiList<T>(p), {
    revalidateOnFocus: false,
    dedupingInterval: 4000,
    keepPreviousData: true,
  });
  return {
    items: data?.data,
    meta: data?.meta,
    extra: data,
    error: error as Error | undefined,
    loading: isLoading,
    mutate,
  };
}

export function buildQuery(params: Record<string, string | number | null | undefined>) {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value === null || value === undefined || value === "") continue;
    search.set(key, String(value));
  }
  const query = search.toString();
  return query ? `?${query}` : "";
}
