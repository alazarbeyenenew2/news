"use client";

import { useEffect, useState } from "react";
import { ReportSummary, timeAgo } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Badge, Spinner } from "@/components/ui";

export function Verifications() {
  const { api } = useAdmin();
  const [rows, setRows] = useState<ReportSummary[] | null>(null);

  useEffect(() => {
    api
      .get<ReportSummary[]>("/api/admin/verifications")
      .then(setRows)
      .catch(() => {});
  }, [api]);

  if (!rows) return <Spinner label="Loading reports…" />;

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-bold text-slate-900">Stock reports</h2>
      <p className="text-sm text-slate-500">
        &quot;Not available&quot; reports from users and how pharmacies responded.
      </p>
      {rows.length === 0 ? (
        <p className="text-sm text-slate-400">No reports yet.</p>
      ) : (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white">
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-left text-slate-500">
              <tr>
                <th className="px-4 py-2">Product</th>
                <th className="px-4 py-2">Pharmacy</th>
                <th className="px-4 py-2">Reports</th>
                <th className="px-4 py-2">Status</th>
                <th className="px-4 py-2">When</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {rows.map((r) => (
                <tr key={r.product_id + r.opened_at}>
                  <td className="px-4 py-2 font-medium text-slate-900">
                    {r.product_name}
                  </td>
                  <td className="px-4 py-2 text-slate-600">{r.pharmacy_name}</td>
                  <td className="px-4 py-2">{r.report_count}</td>
                  <td className="px-4 py-2">
                    <Badge status={r.status} />
                  </td>
                  <td className="px-4 py-2 text-slate-400">
                    {timeAgo(r.opened_at)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
