"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import {
  type HomeFeed,
  type Item,
  type NearbyShop,
  distanceLabel,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { ItemCard, ItemCardSkeleton } from "@/components/ItemCard";
import { Img, Stars } from "@/components/ui";

export default function HomePage() {
  const { api, ready, location, locating } = useApp();
  const router = useRouter();
  const [feed, setFeed] = useState<HomeFeed | null>(null);
  const [q, setQ] = useState("");

  useEffect(() => {
    if (!ready || locating) return;
    const loc = location ? `?lat=${location.lat}&lng=${location.lng}` : "";
    api.get<HomeFeed>(`/api/home${loc}`).then(setFeed).catch(() => {});
  }, [api, ready, location, locating]);

  const submitSearch = (e: React.FormEvent) => {
    e.preventDefault();
    router.push(q.trim() ? `/catalog?q=${encodeURIComponent(q.trim())}` : "/catalog");
  };

  return (
    <div>
      {/* Brand + search */}
      <div className="bg-gradient-to-b from-brand-light/70 to-cream px-4 pb-4 pt-5">
        <div className="flex items-center justify-between">
          <div>
            <p className="font-serif text-2xl font-bold text-ink">Qeme</p>
            <p className="text-xs text-stone-500">Rent occasion wear near you</p>
          </div>
          <span className="text-2xl">👗</span>
        </div>
        <form onSubmit={submitSearch} className="mt-4">
          <div className="flex items-center gap-2 rounded-2xl border border-stone-200 bg-white px-3.5 py-3 shadow-sm">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#a8a29e" strokeWidth="2">
              <circle cx="11" cy="11" r="7" />
              <path d="m20 20-3.5-3.5" strokeLinecap="round" />
            </svg>
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder="Search dresses, suits, Habesha kemis…"
              className="w-full bg-transparent text-sm outline-none placeholder:text-stone-400"
            />
          </div>
        </form>
      </div>

      {/* Banner */}
      <Link href="/catalog?occasion=Wedding" className="mx-4 mt-4 block overflow-hidden rounded-2xl">
        <div className="relative flex h-32 items-end bg-gradient-to-br from-brand to-brand-dark p-4 text-white">
          <div>
            <p className="text-xs font-medium uppercase tracking-wide text-white/80">Season</p>
            <p className="font-serif text-xl font-bold">Wedding & Holiday Collection</p>
            <p className="mt-0.5 text-xs text-white/85">Look your best — for a fraction of the price</p>
          </div>
        </div>
      </Link>

      {/* Categories */}
      <Section title="Categories" href="/catalog">
        <div className="no-scrollbar -mx-4 flex gap-3 overflow-x-auto px-4">
          {(feed?.categories ?? []).map((c) => (
            <Link
              key={c.id}
              href={`/catalog?category=${c.id}`}
              className="flex w-16 shrink-0 flex-col items-center gap-1.5"
            >
              <span className="grid h-16 w-16 place-items-center rounded-2xl border border-stone-200 bg-white text-2xl shadow-sm">
                {c.icon || "👗"}
              </span>
              <span className="clamp-2 text-center text-[11px] leading-tight text-stone-600">{c.name}</span>
            </Link>
          ))}
          {!feed && [0, 1, 2, 3, 4].map((i) => <div key={i} className="shimmer h-16 w-16 shrink-0 rounded-2xl" />)}
        </div>
      </Section>

      <Row title="Trending now" items={feed?.trending} />
      <Row title="New arrivals" items={feed?.new_arrivals} />
      {feed && feed.featured.length > 0 && <Row title="Featured" items={feed.featured} />}

      {/* Nearby shops */}
      {feed && feed.nearby_shops.length > 0 && (
        <Section title="Shops near you">
          <div className="no-scrollbar -mx-4 flex gap-3 overflow-x-auto px-4">
            {feed.nearby_shops.map((s) => (
              <ShopChip key={s.shop.id} ns={s} />
            ))}
          </div>
        </Section>
      )}

      <div className="h-4" />
    </div>
  );
}

function Section({ title, href, children }: { title: string; href?: string; children: React.ReactNode }) {
  return (
    <section className="mt-6 px-4">
      <div className="mb-3 flex items-center justify-between">
        <h2 className="font-serif text-lg font-semibold text-ink">{title}</h2>
        {href && <Link href={href} className="text-xs font-medium text-brand">See all</Link>}
      </div>
      {children}
    </section>
  );
}

function Row({ title, items }: { title: string; items?: Item[] }) {
  return (
    <Section title={title}>
      <div className="no-scrollbar -mx-4 flex gap-3 overflow-x-auto px-4">
        {items
          ? items.map((it) => (
              <div key={it.id} className="w-36 shrink-0">
                <ItemCard item={it} />
              </div>
            ))
          : [0, 1, 2].map((i) => (
              <div key={i} className="w-36 shrink-0">
                <ItemCardSkeleton />
              </div>
            ))}
      </div>
    </Section>
  );
}

function ShopChip({ ns }: { ns: NearbyShop }) {
  return (
    <Link href={`/shop/${ns.shop.id}`} className="w-40 shrink-0 rounded-2xl border border-stone-200 bg-white p-3 shadow-sm">
      <div className="flex items-center gap-2">
        <Img src={ns.shop.logo_url} alt={ns.shop.name} className="h-10 w-10 shrink-0 rounded-full" />
        <div className="min-w-0">
          <p className="clamp-1 text-sm font-medium text-ink">{ns.shop.name}</p>
          <p className="text-[11px] text-stone-500">{distanceLabel(ns.distance_m)} away</p>
        </div>
      </div>
      <div className="mt-2 flex items-center justify-between">
        <Stars rating={ns.shop.rating} />
        <span className="text-[11px] text-stone-400">{ns.item_count} items</span>
      </div>
    </Link>
  );
}
