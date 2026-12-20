"use client";

import { useEffect, useState } from "react";
import { Overview as OverviewData, formatPrice } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Spinner, Stat } from "@/components/ui";

export function Overview() {
  const { api } = useAdmin();
  const [data, setData] = useState<OverviewData | null>(null);

  useEffect(() => {
    api.get<OverviewData>("/api/admin/overview").then(setData).catch(() => {});
  }, [api]);

  if (!data) return <Spinner label="Loading metrics…" />;

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-bold text-slate-900">Overview</h2>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
        <Stat label="Listed pharmacies" value={data.pharmacies_listed} />
        <Stat label="Pending approval" value={data.pharmacies_pending} />
        <Stat label="On trial" value={data.trial_pharmacies} />
        <Stat label="Paying" value={data.paying_pharmacies} />
        <Stat label="Active products" value={data.products_active} />
        <Stat label="Searches (30d)" value={data.searches_30d} />
        <Stat label="Revenue (30d)" value={formatPrice(data.revenue_30d)} />
        <Stat label="Revenue (total)" value={formatPrice(data.revenue_total)} />
      </div>
    </div>
  );
}
