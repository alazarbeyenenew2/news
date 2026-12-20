"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import {
  ApiClient,
  API_BASE,
  getWebApp,
  tgReady,
  Pharmacy,
} from "@medicine-finder/shared";

interface MeResponse {
  registered: boolean;
  pharmacy?: Pharmacy;
}

interface AppCtx {
  api: ApiClient;
  ready: boolean;
  error: string | null;
  needsLogin: boolean;
  pharmacy: Pharmacy | null;
  registered: boolean;
  refresh: () => Promise<void>;
  loginWithPassword: (email: string, password: string) => Promise<void>;
  logout: () => void;
}

const Ctx = createContext<AppCtx | null>(null);

export function AppProvider({ children }: { children: React.ReactNode }) {
  const apiRef = useRef(new ApiClient(API_BASE, "mf_pharmacy_token"));
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [needsLogin, setNeedsLogin] = useState(false);
  const [pharmacy, setPharmacy] = useState<Pharmacy | null>(null);
  const [registered, setRegistered] = useState(false);

  const refresh = useCallback(async () => {
    const me = await apiRef.current.get<MeResponse>("/api/pharmacy/me");
    setRegistered(me.registered);
    setPharmacy(me.pharmacy ?? null);
  }, []);

  const finishAuth = useCallback(async () => {
    await refresh();
    setNeedsLogin(false);
    setError(null);
    setReady(true);
  }, [refresh]);

  const loginWithPassword = useCallback(
    async (email: string, password: string) => {
      const api = apiRef.current;
      const res = await api.post<{ token: string }>("/api/pharmacy/login", {
        email,
        password,
      });
      api.setToken(res.token);
      await finishAuth();
    },
    [finishAuth]
  );

  const logout = useCallback(() => {
    apiRef.current.setToken(null);
    setReady(false);
    setPharmacy(null);
    setRegistered(false);
    setNeedsLogin(true);
  }, []);

  useEffect(() => {
    tgReady();
    const api = apiRef.current;
    (async () => {
      try {
        const wa = getWebApp();
        if (wa && wa.initData) {
          // Inside Telegram — authenticate with signed initData.
          const res = await api.post<{ token: string }>(
            "/api/pharmacy/auth/telegram",
            { init_data: wa.initData }
          );
          api.setToken(res.token);
          await finishAuth();
          return;
        }
        // Outside Telegram (web/testing) — reuse a stored token or ask for
        // email/password sign-in.
        if (api.getToken()) {
          try {
            await finishAuth();
            return;
          } catch {
            api.setToken(null);
          }
        }
        setNeedsLogin(true);
      } catch {
        api.setToken(null);
        setNeedsLogin(true);
      }
    })();
  }, [finishAuth]);

  return (
    <Ctx.Provider
      value={{
        api: apiRef.current,
        ready,
        error,
        needsLogin,
        pharmacy,
        registered,
        refresh,
        loginWithPassword,
        logout,
      }}
    >
      {children}
    </Ctx.Provider>
  );
}

export function useApp(): AppCtx {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useApp must be used within AppProvider");
  return ctx;
}
