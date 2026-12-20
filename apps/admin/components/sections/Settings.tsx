"use client";

import { useEffect, useState } from "react";
import { useAdmin } from "@/lib/provider";
import { Button, Card, Spinner } from "@/components/ui";

export function Settings() {
  const { api } = useAdmin();
  const [drafts, setDrafts] = useState<Record<string, string> | null>(null);
  const [msg, setMsg] = useState<string | null>(null);

  useEffect(() => {
    api
      .get<Record<string, unknown>>("/api/admin/settings")
      .then((all) => {
        const d: Record<string, string> = {};
        Object.entries(all).forEach(([k, v]) => {
          d[k] = JSON.stringify(v, null, 2);
        });
        setDrafts(d);
      })
      .catch(() => {});
  }, [api]);

  async function save(key: string) {
    setMsg(null);
    try {
      const parsed = JSON.parse(drafts![key]);
      await api.put(`/api/admin/settings/${key}`, parsed);
      setMsg(`Saved "${key}".`);
    } catch (e) {
      setMsg(e instanceof Error ? `Error: ${e.message}` : "Invalid JSON");
    }
  }

  if (!drafts) return <Spinner label="Loading settings…" />;

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-bold text-slate-900">Settings</h2>
      <p className="text-sm text-slate-500">
        Pricing, trial length, grace period, and stock-verification thresholds.
      </p>
      {msg && <p className="text-sm text-brand-dark">{msg}</p>}
      <div className="grid gap-4 md:grid-cols-2">
        {Object.keys(drafts).map((key) => (
          <Card key={key} title={key}>
            <textarea
              value={drafts[key]}
              onChange={(e) =>
                setDrafts((d) => ({ ...d!, [key]: e.target.value }))
              }
              rows={6}
              className="w-full rounded-lg border border-slate-200 p-2 font-mono text-xs outline-none focus:border-brand"
            />
            <Button className="mt-2" onClick={() => save(key)}>
              Save
            </Button>
          </Card>
        ))}
      </div>
    </div>
  );
}
