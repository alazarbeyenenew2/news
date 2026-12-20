"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { type Item } from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { ItemCard, ItemCardSkeleton } from "@/components/ItemCard";
import { Header } from "@/components/ui";

export default function WishlistPage() {
  const { api, ready, wishlist } = useApp();
  const [items, setItems] = useState<Item[] | null>(null);

  // Reload whenever the wishlist set changes (add/remove elsewhere).
  useEffect(() => {
    if (!ready) return;
    api.get<{ items: Item[] }>("/api/wishlist").then((d) => setItems(d.items)).catch(() => setItems([]));
  }, [api, ready, wishlist]);

  return (
    <div>
      <Header title="Saved" subtitle={items ? `${items.length} items` : undefined} />
      {items && items.length === 0 ? (
        <div className="px-4 py-20 text-center text-stone-500">
          <p className="text-4xl">🤍</p>
          <p className="mt-3 text-sm">Nothing saved yet.</p>
          <Link href="/catalog" className="mt-4 inline-block rounded-xl bg-brand px-5 py-2.5 text-sm font-semibold text-white">
            Browse items
          </Link>
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-3 px-4 py-4">
          {items ? items.map((it) => <ItemCard key={it.id} item={it} />) : [0, 1].map((i) => <ItemCardSkeleton key={i} />)}
        </div>
      )}
    </div>
  );
}
