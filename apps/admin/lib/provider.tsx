"use client";

import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import { ApiClient, API_BASE, Admin } from "@medicine-finder/shared";

interface AdminCtx {
  api: ApiClient;
  authed: boolean;
  admin: Admin | null;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
}

const Ctx = createContext<AdminCtx | null>(null);

export function AdminProvider({ children }: { children: React.ReactNode }) {
  const apiRef = useRef(new ApiClient(API_BASE, "mf_admin_token"));
  const [authed, setAuthed] = useState(false);
  const [admin, setAdmin] = useState<Admin | null>(null);

  useEffect(() => {
    setAuthed(!!apiRef.current.getToken());
  }, []);

  async function login(email: string, password: string) {
    const res = await apiRef.current.post<{ token: string; user: Admin }>(
      "/api/admin/login",
      { email, password }
    );
    apiRef.current.setToken(res.token);
    setAdmin(res.user);
    setAuthed(true);
  }

  function logout() {
    apiRef.current.setToken(null);
    setAuthed(false);
    setAdmin(null);
  }

  return (
    <Ctx.Provider value={{ api: apiRef.current, authed, admin, login, logout }}>
      {children}
    </Ctx.Provider>
  );
}

export function useAdmin(): AdminCtx {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useAdmin must be used within AdminProvider");
  return ctx;
}
