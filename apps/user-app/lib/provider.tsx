"use client";

import {
  createContext,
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
} from "@medicine-finder/shared";

interface AppCtx {
  api: ApiClient;
  ready: boolean;
  error: string | null;
}

const Ctx = createContext<AppCtx | null>(null);

export function AppProvider({ children }: { children: React.ReactNode }) {
  const apiRef = useRef(new ApiClient(API_BASE, "mf_user_token"));
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    tgReady();
    const api = apiRef.current;
    (async () => {
      try {
        const res = await api.post<{ token: string }>("/api/auth/telegram", {
          init_data: getInitData(),
        });
        api.setToken(res.token);
        setReady(true);
      } catch (e) {
        setError(e instanceof Error ? e.message : "Sign-in failed");
      }
    })();
  }, []);

  return (
    <Ctx.Provider value={{ api: apiRef.current, ready, error }}>
      {children}
    </Ctx.Provider>
  );
}

export function useApp(): AppCtx {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useApp must be used within AppProvider");
  return ctx;
}
