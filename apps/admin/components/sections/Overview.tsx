"use client";

import { useEffect, useState } from "react";
import { useAdmin } from "@/lib/provider";
import { Spinner, Stat } from "@/components/ui";

type Counts = Record<string, number>;

export function Overview({ onGoPending }: { onGoPending?: () => void }) {
  const { api } = useAdmin();
  const [c, setC] = useState<Counts | null>(null);

  useEffect(() => {
    api.get<Counts>("/api/admin/overview").then(setC).catch(() => setC({}));
  }, [api]);

  if (!c) return <Spinner label="Loading overview…" />;

  return (
    <div>
      <h1 className="mb-1 text-xl font-bold text-ink">Overview</h1>
      <p className="mb-5 text-sm text-slate-500">Qeme clothing-rental marketplace at a glance.</p>

      {(c.shops_pending ?? 0) > 0 && (
        <button
          onClick={onGoPending}
          className="mb-5 flex w-full items-center justify-between rounded-xl border border-amber-300 bg-amber-50 px-4 py-3 text-left hover:bg-amber-100"
        >
          <span className="text-sm font-medium text-amber-800">
            {c.shops_pending} shop{c.shops_pending === 1 ? "" : "s"} waiting for approval
          </span>
          <span className="text-sm font-semibold text-amber-800">Review →</span>
        </button>
      )}

      <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
        <Stat label="Customers" value={c.customers ?? 0} />
        <Stat label="Shops" value={c.shops ?? 0} />
        <Stat label="Pending shops" value={c.shops_pending ?? 0} />
        <Stat label="Approved shops" value={c.shops_approved ?? 0} />
        <Stat label="Items listed" value={c.items ?? 0} />
        <Stat label="Currently rented" value={c.items_rented ?? 0} />
        <Stat label="Bookings" value={c.bookings ?? 0} />
        <Stat label="Categories" value={c.categories ?? 0} />
      </div>
    </div>
  );
}
