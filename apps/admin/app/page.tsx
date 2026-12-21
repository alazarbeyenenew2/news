"use client";

import { useState } from "react";
import { useAdmin } from "@/lib/provider";
import { Login } from "@/components/Login";
import { Button } from "@/components/ui";
import { Overview } from "@/components/sections/Overview";
import { Shops } from "@/components/sections/Shops";
import { Listings } from "@/components/sections/Listings";
import { Categories } from "@/components/sections/Categories";
import { Settings } from "@/components/sections/Settings";

const NAV = [
  { key: "overview", label: "Overview", icon: "📊" },
  { key: "shops", label: "Shops", icon: "🏪" },
  { key: "listings", label: "Listings", icon: "👗" },
  { key: "categories", label: "Categories", icon: "🏷️" },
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
          <span className="text-xl">👗</span>
          <span className="font-bold text-ink">Qeme Admin</span>
        </div>
        <nav className="flex-1 space-y-1">
          {NAV.map((n) => (
            <button
              key={n.key}
              onClick={() => setSection(n.key)}
              className={`flex w-full items-center gap-2 rounded-lg px-3 py-2 text-sm ${
                section === n.key ? "bg-brand text-white" : "text-slate-600 hover:bg-slate-100"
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

      <main className="flex-1 overflow-auto bg-slate-50 p-6">
        {section === "overview" && <Overview onGoPending={() => setSection("shops")} />}
        {section === "shops" && <Shops />}
        {section === "listings" && <Listings />}
        {section === "categories" && <Categories />}
        {section === "settings" && <Settings />}
      </main>
    </div>
  );
}
