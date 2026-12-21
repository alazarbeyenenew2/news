"use client";

import { useCallback, useEffect, useState } from "react";
import { type Category } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Button, Card, Spinner } from "@/components/ui";

const slugify = (s: string) =>
  s.toLowerCase().trim().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "");

export function Categories() {
  const { api } = useAdmin();
  const [cats, setCats] = useState<Category[] | null>(null);
  const [f, setF] = useState({ name: "", name_am: "", slug: "", icon: "", sort: "" });
  const [slugEdited, setSlugEdited] = useState(false);
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const load = useCallback(() => {
    api.get<{ categories: Category[] }>("/api/admin/categories").then((d) => setCats(d.categories)).catch(() => setCats([]));
  }, [api]);

  useEffect(() => {
    load();
  }, [load]);

  const submit = async () => {
    const slug = f.slug || slugify(f.name);
    if (!f.name.trim() || !slug) {
      setErr("Name is required");
      return;
    }
    setSaving(true);
    setErr(null);
    try {
      await api.post("/api/admin/categories", {
        name: f.name.trim(),
        name_am: f.name_am.trim(),
        slug,
        icon: f.icon.trim(),
        sort: f.sort.trim() === "" ? 0 : Number(f.sort),
      });
      setF({ name: "", name_am: "", slug: "", icon: "", sort: "" });
      setSlugEdited(false);
      load();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Could not create category");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <h1 className="mb-1 text-xl font-bold text-ink">Categories</h1>
      <p className="mb-4 text-sm text-slate-500">Clothing categories shown to customers.</p>

      <div className="grid gap-5 md:grid-cols-[1fr_320px]">
        <div>
          {!cats ? (
            <Spinner label="Loading…" />
          ) : (
            <div className="overflow-hidden rounded-xl border border-slate-200 bg-white">
              <table className="w-full text-sm">
                <thead className="bg-slate-50 text-left text-xs uppercase tracking-wide text-slate-400">
                  <tr>
                    <th className="px-4 py-2.5">#</th>
                    <th className="px-4 py-2.5">Name</th>
                    <th className="px-4 py-2.5">Slug</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {cats.map((c) => (
                    <tr key={c.id}>
                      <td className="px-4 py-2.5 text-slate-400">{c.sort}</td>
                      <td className="px-4 py-2.5 font-medium text-ink">
                        {c.icon && <span className="mr-1.5">{c.icon}</span>}
                        {c.name}
                        {c.name_am && <span className="ml-1.5 text-xs text-slate-400">{c.name_am}</span>}
                      </td>
                      <td className="px-4 py-2.5 font-mono text-xs text-slate-500">{c.slug}</td>
                    </tr>
                  ))}
                  {cats.length === 0 && (
                    <tr><td colSpan={3} className="px-4 py-8 text-center text-slate-400">No categories yet.</td></tr>
                  )}
                </tbody>
              </table>
            </div>
          )}
        </div>

        <Card title="Add category">
          <div className="space-y-3">
            <Inp label="Name" value={f.name} onChange={(v) => setF({ ...f, name: v, slug: slugEdited ? f.slug : slugify(v) })} placeholder="Suits" />
            <Inp label="Amharic name" value={f.name_am} onChange={(v) => setF({ ...f, name_am: v })} placeholder="ሱፍ" />
            <Inp label="Slug" value={f.slug || slugify(f.name)} onChange={(v) => { setSlugEdited(true); setF({ ...f, slug: v }); }} placeholder="suits" mono />
            <div className="grid grid-cols-2 gap-3">
              <Inp label="Icon (emoji)" value={f.icon} onChange={(v) => setF({ ...f, icon: v })} placeholder="🤵" />
              <Inp label="Sort" value={f.sort} onChange={(v) => setF({ ...f, sort: v })} placeholder="0" type="number" />
            </div>
            {err && <p className="text-sm text-red-600">{err}</p>}
            <Button className="w-full py-2.5" onClick={submit} disabled={saving}>
              {saving ? "Adding…" : "Add category"}
            </Button>
          </div>
        </Card>
      </div>
    </div>
  );
}

function Inp({
  label,
  value,
  onChange,
  placeholder,
  type = "text",
  mono,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  type?: string;
  mono?: boolean;
}) {
  return (
    <label className="block">
      <span className="mb-1 block text-xs font-medium text-slate-500">{label}</span>
      <input
        type={type}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className={`w-full rounded-lg border border-slate-200 px-3 py-2 text-sm outline-none focus:border-brand ${mono ? "font-mono" : ""}`}
      />
    </label>
  );
}
