"use client";

import { Suspense, useEffect, useMemo, useState } from "react";
import { useSearchParams } from "next/navigation";
import {
  type Category,
  type Item,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { ItemCard, ItemCardSkeleton } from "@/components/ItemCard";
import { Header, Chip } from "@/components/ui";

const SORTS = [
  { v: "newest", label: "Newest" },
  { v: "popular", label: "Popular" },
  { v: "price_asc", label: "Price ↑" },
  { v: "price_desc", label: "Price ↓" },
  { v: "nearest", label: "Nearest" },
];

function CatalogInner() {
  const params = useSearchParams();
  const { api, ready, location } = useApp();

  const [categories, setCategories] = useState<Category[]>([]);
  const [items, setItems] = useState<Item[] | null>(null);

  const [q, setQ] = useState(params.get("q") || "");
  const [debouncedQ, setDebouncedQ] = useState(q);
  const [categoryId, setCategoryId] = useState(params.get("category") || "");
  const [occasion, setOccasion] = useState(params.get("occasion") || "");
  const [sort, setSort] = useState("newest");

  useEffect(() => {
    api.get<{ categories: Category[] }>("/api/categories").then((d) => setCategories(d.categories)).catch(() => {});
  }, [api]);

  // Debounce the text query.
  useEffect(() => {
    const t = setTimeout(() => setDebouncedQ(q), 300);
    return () => clearTimeout(t);
  }, [q]);

  const queryString = useMemo(() => {
    const sp = new URLSearchParams();
    if (debouncedQ.trim()) sp.set("q", debouncedQ.trim());
    if (categoryId) sp.set("category", categoryId);
    if (occasion) sp.set("occasion", occasion);
    if (sort) sp.set("sort", sort);
    if (sort === "nearest" && location) {
      sp.set("lat", String(location.lat));
      sp.set("lng", String(location.lng));
    }
    sp.set("limit", "60");
    return sp.toString();
  }, [debouncedQ, categoryId, occasion, sort, location]);

  useEffect(() => {
    if (!ready) return;
    setItems(null);
    api.get<{ items: Item[] }>(`/api/items?${queryString}`).then((d) => setItems(d.items)).catch(() => setItems([]));
  }, [api, ready, queryString]);

  return (
    <div>
      <Header title="Browse" subtitle={items ? `${items.length} items` : "Loading…"} />

      {/* Search */}
      <div className="px-4 pt-3">
        <div className="flex items-center gap-2 rounded-2xl border border-stone-200 bg-white px-3.5 py-2.5 shadow-sm">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#a8a29e" strokeWidth="2">
            <circle cx="11" cy="11" r="7" />
            <path d="m20 20-3.5-3.5" strokeLinecap="round" />
          </svg>
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Search…"
            className="w-full bg-transparent text-sm outline-none placeholder:text-stone-400"
          />
          {q && (
            <button onClick={() => setQ("")} className="text-stone-400" aria-label="Clear">
              ✕
            </button>
          )}
        </div>
      </div>

      {/* Category chips */}
      <div className="no-scrollbar mt-3 flex gap-2 overflow-x-auto px-4">
        <Chip active={!categoryId} onClick={() => setCategoryId("")}>
          All
        </Chip>
        {categories.map((c) => (
          <Chip key={c.id} active={categoryId === c.id} onClick={() => setCategoryId(categoryId === c.id ? "" : c.id)}>
            {c.icon} {c.name}
          </Chip>
        ))}
      </div>

      {/* Sort */}
      <div className="no-scrollbar mt-2 flex items-center gap-2 overflow-x-auto px-4 py-1">
        <span className="text-xs text-stone-400">Sort:</span>
        {SORTS.map((s) => (
          <button
            key={s.v}
            onClick={() => setSort(s.v)}
            className={`whitespace-nowrap rounded-full px-3 py-1 text-xs font-medium ${
              sort === s.v ? "bg-ink text-white" : "bg-stone-100 text-stone-600"
            }`}
          >
            {s.label}
          </button>
        ))}
      </div>

      {occasion && (
        <div className="px-4 pt-2">
          <span className="inline-flex items-center gap-1 rounded-full bg-brand-light px-3 py-1 text-xs font-medium text-brand-dark">
            {occasion}
            <button onClick={() => setOccasion("")} aria-label="Clear occasion">✕</button>
          </span>
        </div>
      )}

      {/* Grid */}
      <div className="grid grid-cols-2 gap-3 px-4 py-4">
        {items
          ? items.map((it) => <ItemCard key={it.id} item={it} />)
          : [0, 1, 2, 3].map((i) => <ItemCardSkeleton key={i} />)}
      </div>

      {items && items.length === 0 && (
        <div className="px-4 py-16 text-center text-stone-500">
          <p className="text-4xl">🧐</p>
          <p className="mt-3 text-sm">No items match your search.</p>
          <p className="text-xs text-stone-400">Try a different category or keyword.</p>
        </div>
      )}
    </div>
  );
}

export default function CatalogPage() {
  return (
    <Suspense fallback={null}>
      <CatalogInner />
    </Suspense>
  );
}
