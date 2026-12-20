"use client";

import { useEffect, useState } from "react";
import { Medicine } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Button, Card, Spinner } from "@/components/ui";

const EMPTY = {
  generic_name: "",
  generic_name_am: "",
  brand_name: "",
  brand_name_am: "",
  form: "",
  strength: "",
};

export function Medicines() {
  const { api } = useAdmin();
  const [list, setList] = useState<Medicine[] | null>(null);
  const [form, setForm] = useState({ ...EMPTY });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setList(await api.get<Medicine[]>("/api/admin/medicines?limit=200"));
  }
  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function set(k: keyof typeof form) {
    return (e: React.ChangeEvent<HTMLInputElement>) =>
      setForm((f) => ({ ...f, [k]: e.target.value }));
  }

  async function add() {
    if (!form.generic_name.trim()) {
      setError("Generic name is required.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await api.post("/api/admin/medicines", form);
      setForm({ ...EMPTY });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not add");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-bold text-slate-900">Medicine catalog</h2>

      <Card title="Add medicine">
        <div className="grid grid-cols-2 gap-2">
          {(
            [
              ["generic_name", "Generic name *"],
              ["generic_name_am", "Generic (Amharic)"],
              ["brand_name", "Brand name"],
              ["brand_name_am", "Brand (Amharic)"],
              ["form", "Form (tablet…)"],
              ["strength", "Strength (500mg)"],
            ] as const
          ).map(([k, label]) => (
            <input
              key={k}
              value={form[k]}
              onChange={set(k)}
              placeholder={label}
              className="rounded-lg border border-slate-200 px-3 py-2 text-sm outline-none focus:border-brand"
            />
          ))}
        </div>
        {error && <p className="mt-2 text-sm text-red-600">{error}</p>}
        <Button className="mt-3" onClick={add} disabled={busy}>
          {busy ? "Adding…" : "Add"}
        </Button>
      </Card>

      {!list ? (
        <Spinner />
      ) : (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white">
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-left text-slate-500">
              <tr>
                <th className="px-4 py-2">Generic</th>
                <th className="px-4 py-2">Brand</th>
                <th className="px-4 py-2">Form</th>
                <th className="px-4 py-2">Strength</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {list.map((m) => (
                <tr key={m.id}>
                  <td className="px-4 py-2 font-medium text-slate-900">
                    {m.generic_name}
                    {m.generic_name_am ? ` / ${m.generic_name_am}` : ""}
                  </td>
                  <td className="px-4 py-2 text-slate-600">
                    {m.brand_name || "—"}
                  </td>
                  <td className="px-4 py-2 text-slate-600">{m.form || "—"}</td>
                  <td className="px-4 py-2 text-slate-600">
                    {m.strength || "—"}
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
