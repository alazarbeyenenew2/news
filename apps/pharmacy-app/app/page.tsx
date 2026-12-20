"use client";

import { useState } from "react";
import { useApp } from "@/lib/provider";
import { Spinner, StatusBadge } from "@/components/ui";
import { PharmacyLogin } from "@/components/PharmacyLogin";
import { RegistrationForm } from "@/components/RegistrationForm";
import { ProductsTab } from "@/components/ProductsTab";
import { SubscriptionTab } from "@/components/SubscriptionTab";

type Tab = "products" | "subscription";

export default function PharmacyHome() {
  const { ready, error, needsLogin, registered, pharmacy, logout } = useApp();
  const [tab, setTab] = useState<Tab>("products");

  if (needsLogin && !ready) return <PharmacyLogin />;

  if (error)
    return (
      <main className="mx-auto max-w-md p-4">
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
          {error}
        </div>
      </main>
    );

  if (!ready) return <Spinner label="Starting…" />;

  return (
    <main className="mx-auto max-w-md px-4 pb-20 pt-4">
      {!registered ? (
        <RegistrationForm />
      ) : (
        <>
          <header className="mb-4">
            <div className="flex items-center gap-2">
              <h1 className="text-xl font-bold text-slate-900">
                {pharmacy?.name}
              </h1>
              {pharmacy && <StatusBadge status={pharmacy.status} />}
              <button
                onClick={logout}
                className="ml-auto text-xs font-medium text-slate-400 hover:text-slate-600"
              >
                Sign out
              </button>
            </div>
            {pharmacy?.status === "pending" && (
              <p className="mt-1 text-sm text-amber-600">
                Awaiting admin approval — you can add products now; they go live
                once approved.
              </p>
            )}
            {pharmacy && !pharmacy.is_listed && pharmacy.status === "approved" && (
              <p className="mt-1 text-sm text-red-600">
                Not currently listed in search — check your subscription.
              </p>
            )}
          </header>

          <div className="mb-4 flex rounded-xl bg-slate-100 p-0.5 text-sm">
            {(["products", "subscription"] as const).map((t) => (
              <button
                key={t}
                onClick={() => setTab(t)}
                className={`flex-1 rounded-lg py-2 capitalize ${
                  tab === t ? "bg-white font-semibold shadow" : "text-slate-500"
                }`}
              >
                {t}
              </button>
            ))}
          </div>

          {tab === "products" ? <ProductsTab /> : <SubscriptionTab />}
        </>
      )}
    </main>
  );
}
