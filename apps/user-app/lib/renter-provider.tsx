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
  type Shop,
} from "@medicine-finder/shared";

export interface RegisterShopInput {
  name: string;
  owner_name?: string;
  phone?: string;
  lat?: number;
  lng?: number;
  address?: string;
  logo_url?: string;
  banner_url?: string;
  photos?: string[];
}

interface RenterCtx {
  api: ApiClient;
  ready: boolean;
  error: string | null;
  shop: Shop | null;
  superOwner: boolean;
  reload: () => Promise<void>;
  register: (data: RegisterShopInput) => Promise<void>;
}

const Ctx = createContext<RenterCtx | null>(null);

export function RenterProvider({ children }: { children: React.ReactNode }) {
  const apiRef = useRef(new ApiClient(API_BASE, "qeme_renter_token"));
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [shop, setShop] = useState<Shop | null>(null);
  const [superOwner, setSuperOwner] = useState(false);

  const reload = useCallback(async () => {
    const res = await apiRef.current.get<{ shop: Shop | null; super_owner: boolean }>(
      "/api/renter/me"
    );
    setShop(res.shop);
    setSuperOwner(res.super_owner);
  }, []);

  const register = useCallback(
    async (data: RegisterShopInput) => {
      await apiRef.current.post("/api/renter", data);
      await reload();
    },
    [reload]
  );

  useEffect(() => {
    const api = apiRef.current;
    (async () => {
      try {
        const res = await api.post<{ token: string; super_owner: boolean }>(
          "/api/renter/auth/telegram",
          { init_data: getInitData() }
        );
        api.setToken(res.token);
        await reload();
        setReady(true);
      } catch (e) {
        setError(e instanceof Error ? e.message : "Sign-in failed");
        setReady(true);
      }
    })();
  }, [reload]);

  return (
    <Ctx.Provider value={{ api: apiRef.current, ready, error, shop, superOwner, reload, register }}>
      {children}
    </Ctx.Provider>
  );
}

export function useRenter(): RenterCtx {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useRenter must be used within RenterProvider");
  return ctx;
}
