"use client";

import { useCallback, useEffect, useState } from "react";
import { type Category, type Item, mediaUrl, priceLabel } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Spinner } from "@/components/ui";

export function Listings() {
  const { api } = useAdmin();
  const [cats, setCats] = useState<Category[]>([]);
  const [cat, setCat] = useState("");
  const [q, setQ] = useState("");
  const [items, setItems] = useState<Item[] | null>(null);

  useEffect(() => {
    api.get<{ categories: Category[] }>("/api/categories").then((d) => setCats(d.categories)).catch(() => {});
  }, [api]);

  const load = useCallback(() => {
    setItems(null);
    const p = new URLSearchParams();
    if (q.trim()) p.set("q", q.trim());
    if (cat) p.set("category_id", cat);
    p.set("limit", "60");
    api.get<{ items: Item[] }>(`/api/items?${p}`).then((d) => setItems(d.items)).catch(() => setItems([]));
  }, [api, q, cat]);

  useEffect(() => {
    const t = setTimeout(load, 250);
    return () => clearTimeout(t);
  }, [load]);

  return (
    <div>
      <h1 className="mb-1 text-xl font-bold text-ink">Listings</h1>
      <p className="mb-4 text-sm text-slate-500">Live items customers can see (from approved shops).</p>

      <div className="mb-4 flex flex-wrap items-center gap-2">
        <input
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="Search items…"
          className="w-56 rounded-lg border border-slate-200 px-3 py-2 text-sm outline-none focus:border-brand"
        />
        <select value={cat} onChange={(e) => setCat(e.target.value)} className="rounded-lg border border-slate-200 px-3 py-2 text-sm">
          <option value="">All categories</option>
          {cats.map((c) => (
            <option key={c.id} value={c.id}>{c.name}</option>
          ))}
        </select>
      </div>

      {!items ? (
        <Spinner label="Loading listings…" />
      ) : items.length === 0 ? (
        <p className="py-10 text-center text-sm text-slate-500">No matching items.</p>
      ) : (
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {items.map((it) => (
            <div key={it.id} className="overflow-hidden rounded-xl border border-slate-200 bg-white">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={mediaUrl(it.photos?.[0])} alt={it.name} className="h-40 w-full bg-slate-100 object-cover" />
              <div className="p-2.5">
                <p className="truncate text-sm font-medium text-ink">{it.name}</p>
                <p className="truncate text-xs text-slate-400">{it.shop?.name}</p>
                {it.price_per_day != null && (
                  <p className="mt-0.5 text-sm font-semibold text-brand">
                    {priceLabel(it.price_per_day, it.currency)}
                    <span className="text-xs font-normal text-slate-400">/day</span>
                  </p>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
