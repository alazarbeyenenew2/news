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
  getTgUser,
  tgReady,
  type Item,
  type TgWebAppUser,
} from "@medicine-finder/shared";
import { getCurrentLocation, LatLng } from "@/lib/geo";

interface AppCtx {
  api: ApiClient;
  ready: boolean;
  error: string | null;
  tgUser: TgWebAppUser | null;
  location: LatLng | null;
  locating: boolean;
  refreshLocation: () => void;
  wishlist: Set<string>;
  isWished: (id: string) => boolean;
  toggleWishlist: (item: Item) => void;
}

const Ctx = createContext<AppCtx | null>(null);

export function AppProvider({ children }: { children: React.ReactNode }) {
  const apiRef = useRef(new ApiClient(API_BASE, "qeme_user_token"));
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [location, setLocation] = useState<LatLng | null>(null);
  const [locating, setLocating] = useState(true);
  const [wishlist, setWishlist] = useState<Set<string>>(new Set());
  const [tgUser, setTgUser] = useState<TgWebAppUser | null>(null);

  const refreshLocation = useCallback(() => {
    setLocating(true);
    getCurrentLocation()
      .then(setLocation)
      .finally(() => setLocating(false));
  }, []);

  // Sign in and request location the moment the app launches.
  useEffect(() => {
    tgReady();
    setTgUser(getTgUser());
    refreshLocation();
    const api = apiRef.current;
    (async () => {
      try {
        const res = await api.post<{ token: string }>("/api/auth/telegram", {
          init_data: getInitData(),
        });
        api.setToken(res.token);
        setReady(true);
        try {
          const w = await api.get<{ items: Item[] }>("/api/wishlist");
          setWishlist(new Set(w.items.map((i) => i.id)));
        } catch {
          /* wishlist is best-effort */
        }
      } catch (e) {
        setError(e instanceof Error ? e.message : "Sign-in failed");
      }
    })();
  }, [refreshLocation]);

  const toggleWishlist = useCallback((item: Item) => {
    const api = apiRef.current;
    setWishlist((prev) => {
      const next = new Set(prev);
      if (next.has(item.id)) {
        next.delete(item.id);
        api.del(`/api/items/${item.id}/wishlist`).catch(() => {});
      } else {
        next.add(item.id);
        api.post(`/api/items/${item.id}/wishlist`).catch(() => {});
      }
      return next;
    });
  }, []);

  const isWished = useCallback((id: string) => wishlist.has(id), [wishlist]);

  return (
    <Ctx.Provider
      value={{
        api: apiRef.current,
        ready,
        error,
        tgUser,
        location,
        locating,
        refreshLocation,
        wishlist,
        isWished,
        toggleWishlist,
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
