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
  getInitData,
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
  pharmacy: Pharmacy | null;
  registered: boolean;
  refresh: () => Promise<void>;
}

const Ctx = createContext<AppCtx | null>(null);

export function AppProvider({ children }: { children: React.ReactNode }) {
  const apiRef = useRef(new ApiClient(API_BASE, "mf_pharmacy_token"));
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pharmacy, setPharmacy] = useState<Pharmacy | null>(null);
  const [registered, setRegistered] = useState(false);

  const refresh = useCallback(async () => {
    const me = await apiRef.current.get<MeResponse>("/api/pharmacy/me");
    setRegistered(me.registered);
    setPharmacy(me.pharmacy ?? null);
  }, []);

  useEffect(() => {
    tgReady();
    const api = apiRef.current;
    (async () => {
      try {
        const res = await api.post<{ token: string }>(
          "/api/pharmacy/auth/telegram",
          { init_data: getInitData(555, "Pharmacy Owner") }
        );
        api.setToken(res.token);
        await refresh();
        setReady(true);
      } catch (e) {
        setError(e instanceof Error ? e.message : "Sign-in failed");
      }
    })();
  }, [refresh]);

  return (
    <Ctx.Provider
      value={{ api: apiRef.current, ready, error, pharmacy, registered, refresh }}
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
