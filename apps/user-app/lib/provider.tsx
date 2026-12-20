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
} from "@medicine-finder/shared";
import { getCurrentLocation, LatLng } from "@/lib/geo";

interface AppCtx {
  api: ApiClient;
  ready: boolean;
  error: string | null;
  location: LatLng | null;
  locating: boolean;
  refreshLocation: () => void;
}

const Ctx = createContext<AppCtx | null>(null);

export function AppProvider({ children }: { children: React.ReactNode }) {
  const apiRef = useRef(new ApiClient(API_BASE, "mf_user_token"));
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [location, setLocation] = useState<LatLng | null>(null);
  const [locating, setLocating] = useState(true);

  const refreshLocation = useCallback(() => {
    setLocating(true);
    getCurrentLocation()
      .then(setLocation)
      .finally(() => setLocating(false));
  }, []);

  // Sign in and ask for the user's location as soon as the app launches, so
  // the map is ready before they search.
  useEffect(() => {
    tgReady();
    refreshLocation();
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
  }, [refreshLocation]);

  return (
    <Ctx.Provider
      value={{
        api: apiRef.current,
        ready,
        error,
        location,
        locating,
        refreshLocation,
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
