"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { useSWRConfig } from "swr";
import { api, clearSession, getRefreshToken, getToken, storeSession } from "./api";
import type { Me, Session } from "./types";

type AuthState = {
  me: Me | null;
  loading: boolean;
  can: (key: string) => boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (payload: RegisterPayload) => Promise<void>;
  logout: () => Promise<void>;
  reload: () => Promise<void>;
};

export type RegisterPayload = {
  business_name: string;
  owner_name: string;
  email: string;
  username: string;
  password: string;
  whatsapp?: string;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [me, setMe] = useState<Me | null>(null);
  const [loading, setLoading] = useState(true);
  const router = useRouter();
  const { mutate } = useSWRConfig();

  const resetCache = useCallback(async () => {
    await mutate(() => true, undefined, { revalidate: false });
  }, [mutate]);

  const reload = useCallback(async () => {
    if (!getToken()) {
      setMe(null);
      setLoading(false);
      return;
    }
    try {
      setMe(await api<Me>("/me"));
    } catch {
      setMe(null);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload]);

  const login = useCallback(
    async (email: string, password: string) => {
      const session = await api<Session>("/auth/login", { method: "POST", body: { email, password } });
      storeSession(session.access_token, session.refresh_token);
      await resetCache();
      setMe(await api<Me>("/me"));
      router.push("/dashboard");
    },
    [router, resetCache],
  );

  const register = useCallback(
    async (payload: RegisterPayload) => {
      const session = await api<Session>("/auth/register", { method: "POST", body: payload });
      storeSession(session.access_token, session.refresh_token);
      await resetCache();
      setMe(await api<Me>("/me"));
      router.push("/sumber-dana");
    },
    [router, resetCache],
  );

  const logout = useCallback(async () => {
    const refresh = getRefreshToken();
    try {
      if (refresh) await api("/auth/logout", { method: "POST", body: { refresh_token: refresh } });
    } catch {
      // sesi tetap dibersihkan walau permintaan gagal
    }
    clearSession();
    setMe(null);
    await resetCache();
    window.location.href = "/login";
  }, [resetCache]);

  const can = useCallback(
    (key: string) => {
      if (!me) return false;
      if (me.user.role === "owner") return true;
      return me.permissions?.[key] === true;
    },
    [me],
  );

  const value = useMemo(
    () => ({ me, loading, can, login, register, logout, reload }),
    [me, loading, can, login, register, logout, reload],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth harus dipakai di dalam AuthProvider");
  return ctx;
}
