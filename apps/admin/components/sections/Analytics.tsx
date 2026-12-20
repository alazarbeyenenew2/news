"use client";

import { useEffect, useState } from "react";
import { QueryCount } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Card, Spinner } from "@/components/ui";

function BarList({ data }: { data: QueryCount[] }) {
  const max = Math.max(1, ...data.map((d) => d.count));
  if (data.length === 0)
    return <p className="text-sm text-slate-400">No data yet.</p>;
  return (
    <ul className="space-y-2">
      {data.map((d) => (
        <li key={d.query}>
          <div className="flex justify-between text-sm">
            <span className="truncate text-slate-700">{d.query}</span>
            <span className="text-slate-400">{d.count}</span>
          </div>
          <div className="mt-0.5 h-2 rounded-full bg-slate-100">
            <div
              className="h-2 rounded-full bg-brand"
              style={{ width: `${(d.count / max) * 100}%` }}
            />
          </div>
        </li>
      ))}
    </ul>
  );
}

export function Analytics() {
  const { api } = useAdmin();
  const [most, setMost] = useState<QueryCount[] | null>(null);
  const [notFound, setNotFound] = useState<QueryCount[] | null>(null);

  useEffect(() => {
    api.get<QueryCount[]>("/api/admin/analytics/most-searched").then(setMost);
    api.get<QueryCount[]>("/api/admin/analytics/not-found").then(setNotFound);
  }, [api]);

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-bold text-slate-900">Analytics</h2>
      <div className="grid gap-4 md:grid-cols-2">
        <Card title="Most searched (30d)">
          {most ? <BarList data={most} /> : <Spinner />}
        </Card>
        <Card title="Searched but not found (demand gaps)">
          {notFound ? <BarList data={notFound} /> : <Spinner />}
        </Card>
      </div>
    </div>
  );
}
