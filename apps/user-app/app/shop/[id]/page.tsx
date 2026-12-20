"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { type Item, type Shop } from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { ItemCard } from "@/components/ItemCard";
import { Spinner, Stars, Header, Img } from "@/components/ui";

export default function ShopPage() {
  const { id } = useParams<{ id: string }>();
  const { api, ready } = useApp();
  const [shop, setShop] = useState<Shop | null>(null);
  const [items, setItems] = useState<Item[]>([]);

  useEffect(() => {
    if (!ready) return;
    api.get<{ shop: Shop; items: Item[] }>(`/api/shops/${id}`).then((d) => {
      setShop(d.shop);
      setItems(d.items || []);
    }).catch(() => {});
  }, [api, ready, id]);

  if (!shop) return <Spinner label="Loading shop…" />;

  return (
    <div>
      <Header title={shop.name} back />
      <div className="relative h-32 bg-gradient-to-br from-brand to-brand-dark">
        {shop.banner_url && <Img src={shop.banner_url} alt={shop.name} className="h-full w-full" />}
      </div>
      <div className="px-4">
        <div className="-mt-8 flex items-end gap-3">
          <Img src={shop.logo_url} alt={shop.name} className="h-16 w-16 rounded-2xl border-4 border-cream bg-white" />
          <div className="pb-1">
            <p className="flex items-center gap-1 font-serif text-lg font-semibold text-ink">
              {shop.name}
              {shop.verified && <span className="text-brand" title="Verified">✓</span>}
            </p>
            <Stars rating={shop.rating} count={shop.rating_count} />
          </div>
        </div>
        {shop.address && <p className="mt-2 text-sm text-stone-500">📍 {shop.address}</p>}
        {shop.phone && (
          <a href={`tel:${shop.phone}`} className="mt-3 inline-flex items-center gap-2 rounded-xl border border-stone-300 px-4 py-2 text-sm font-medium text-brand">
            Call shop
          </a>
        )}
      </div>

      {shop.photos && shop.photos.length > 0 && (
        <div className="mt-4 flex gap-2 overflow-x-auto px-4 pb-1">
          {shop.photos.map((p, i) => (
            <Img key={p + i} src={p} alt={`${shop.name} photo ${i + 1}`} className="h-28 w-28 shrink-0 rounded-xl border border-stone-200" />
          ))}
        </div>
      )}

      <div className="mt-5 px-4">
        <h2 className="mb-3 text-sm font-semibold text-ink">{items.length} items</h2>
        <div className="grid grid-cols-2 gap-3">
          {items.map((it) => <ItemCard key={it.id} item={it} />)}
        </div>
        {items.length === 0 && <p className="py-10 text-center text-sm text-stone-500">No items listed yet.</p>}
      </div>
      <div className="h-4" />
    </div>
  );
}
