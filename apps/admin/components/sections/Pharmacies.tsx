"use client";

import { useCallback, useEffect, useState } from "react";
import { Pharmacy, formatHours } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Badge, Button, Card, Spinner } from "@/components/ui";

const STATUSES = ["", "pending", "approved", "rejected", "suspended"] as const;

export function Pharmacies() {
  const { api } = useAdmin();
  const [status, setStatus] = useState<string>("pending");
  const [list, setList] = useState<Pharmacy[] | null>(null);

  const load = useCallback(async () => {
    setList(null);
    const qp = status ? `?status=${status}` : "";
    setList(await api.get<Pharmacy[]>(`/api/admin/pharmacies${qp}`));
  }, [api, status]);

  useEffect(() => {
    load();
  }, [load]);

  async function approve(id: string) {
    await api.post(`/api/admin/pharmacies/${id}/approve`);
    await load();
  }
  async function reject(id: string) {
    const reason = prompt("Reason for rejection?") || "";
    await api.post(`/api/admin/pharmacies/${id}/reject`, { reason });
    await load();
  }
  async function setTrial(id: string) {
    const days = Number(prompt("Trial length in days?", "30"));
    if (!days) return;
    await api.post(`/api/admin/pharmacies/${id}/trial`, { days });
    await load();
  }
  async function flag(p: Pharmacy) {
    await api.post(`/api/admin/pharmacies/${p.id}/flag`, { flagged: !p.flagged });
    await load();
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-bold text-slate-900">Pharmacies</h2>
        <div className="flex gap-1 text-sm">
          {STATUSES.map((s) => (
            <button
              key={s || "all"}
              onClick={() => setStatus(s)}
              className={`rounded-lg px-3 py-1 capitalize ${
                status === s ? "bg-brand text-white" : "text-slate-500 hover:bg-slate-100"
              }`}
            >
              {s || "all"}
            </button>
          ))}
        </div>
      </div>

      {!list ? (
        <Spinner />
      ) : list.length === 0 ? (
        <p className="text-sm text-slate-400">No pharmacies in this view.</p>
      ) : (
        <div className="grid gap-3 md:grid-cols-2">
          {list.map((p) => (
            <Card key={p.id}>
              <div className="flex items-start justify-between">
                <div>
                  <p className="font-semibold text-slate-900">
                    {p.name} {p.flagged && "🚩"}
                  </p>
                  <p className="text-xs text-slate-500">
                    {p.owner_name} · {p.phone}
                  </p>
                </div>
                <div className="flex flex-col items-end gap-1">
                  <Badge status={p.status} />
                  {p.subscription && <Badge status={p.subscription.status} />}
                </div>
              </div>
              <p className="mt-2 text-xs text-slate-500">{p.address}</p>
              <p className="text-xs text-slate-400">{formatHours(p.opening_hours)}</p>
              {p.license_number && (
                <p className="mt-1 text-xs text-slate-500">
                  License: {p.license_number}
                </p>
              )}
              {p.license_photo_url && (
                <a
                  href={p.license_photo_url}
                  target="_blank"
                  className="text-xs text-brand-dark underline"
                >
                  View license photo
                </a>
              )}
              <div className="mt-3 flex flex-wrap gap-2">
                {p.status === "pending" && (
                  <>
                    <Button onClick={() => approve(p.id)}>Approve</Button>
                    <Button variant="danger" onClick={() => reject(p.id)}>
                      Reject
                    </Button>
                  </>
                )}
                <Button variant="outline" onClick={() => setTrial(p.id)}>
                  Set trial
                </Button>
                <Button variant="ghost" onClick={() => flag(p)}>
                  {p.flagged ? "Unflag" : "Flag"}
                </Button>
              </div>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
