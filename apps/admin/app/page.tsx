"use client";

import { useState } from "react";
import { useAdmin } from "@/lib/provider";
import { Login } from "@/components/Login";
import { Button } from "@/components/ui";
import { Overview } from "@/components/sections/Overview";
import { Pharmacies } from "@/components/sections/Pharmacies";
import { Verifications } from "@/components/sections/Verifications";
import { Analytics } from "@/components/sections/Analytics";
import { Settings } from "@/components/sections/Settings";
import { Medicines } from "@/components/sections/Medicines";

const NAV = [
  { key: "overview", label: "Overview", icon: "📊" },
  { key: "pharmacies", label: "Pharmacies", icon: "🏥" },
  { key: "verifications", label: "Stock reports", icon: "⚠️" },
  { key: "analytics", label: "Analytics", icon: "📈" },
  { key: "medicines", label: "Medicines", icon: "💊" },
  { key: "settings", label: "Settings", icon: "⚙️" },
] as const;

type Key = (typeof NAV)[number]["key"];

export default function AdminPage() {
  const { authed, logout } = useAdmin();
  const [section, setSection] = useState<Key>("overview");

  if (!authed) return <Login />;

  return (
    <div className="flex min-h-screen">
      <aside className="flex w-56 flex-col border-r border-slate-200 bg-white p-3">
        <div className="mb-4 flex items-center gap-2 px-2 py-1">
          <span className="text-xl">💊</span>
          <span className="font-bold text-slate-900">Admin</span>
        </div>
        <nav className="flex-1 space-y-1">
          {NAV.map((n) => (
            <button
              key={n.key}
              onClick={() => setSection(n.key)}
              className={`flex w-full items-center gap-2 rounded-lg px-3 py-2 text-sm ${
                section === n.key
                  ? "bg-brand text-white"
                  : "text-slate-600 hover:bg-slate-100"
              }`}
            >
              <span>{n.icon}</span>
              {n.label}
            </button>
          ))}
        </nav>
        <Button variant="ghost" onClick={logout} className="mt-2 justify-start">
          Sign out
        </Button>
      </aside>

      <main className="flex-1 overflow-auto p-6">
        {section === "overview" && <Overview />}
        {section === "pharmacies" && <Pharmacies />}
        {section === "verifications" && <Verifications />}
        {section === "analytics" && <Analytics />}
        {section === "medicines" && <Medicines />}
        {section === "settings" && <Settings />}
      </main>
    </div>
  );
}
