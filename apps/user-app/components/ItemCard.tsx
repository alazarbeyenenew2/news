"use client";

import Link from "next/link";
import {
  type Item,
  priceLabel,
  itemBadge,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { Img, StatusBadge, HeartButton } from "@/components/ui";

export function ItemCard({ item }: { item: Item }) {
  const { isWished, toggleWishlist } = useApp();
  const badge = itemBadge(item.status);
  const wished = isWished(item.id) || !!item.wishlisted;

  return (
    <Link href={`/item/${item.id}`} className="group block">
      <div className="relative aspect-[3/4] overflow-hidden rounded-2xl bg-stone-100">
        <Img src={item.photos?.[0]} alt={item.name} className="h-full w-full transition-transform duration-300 group-active:scale-[0.98]" />
        <div className="absolute right-2 top-2">
          <HeartButton active={wished} onClick={() => toggleWishlist(item)} />
        </div>
        {badge && (
          <div className="absolute left-2 top-2">
            <StatusBadge tone={badge.tone} label={badge.label} />
          </div>
        )}
        {item.featured && !badge && (
          <div className="absolute left-2 top-2 rounded-full bg-gold/95 px-2 py-0.5 text-[11px] font-semibold text-white">
            Featured
          </div>
        )}
      </div>
      <div className="mt-2 px-0.5">
        <p className="clamp-1 text-sm font-medium text-ink">{item.name}</p>
        <p className="clamp-1 text-xs text-stone-500">
          {item.shop?.name}
          {item.size ? ` · ${item.size}` : ""}
        </p>
        <p className="mt-0.5 text-sm font-semibold text-brand">
          {priceLabel(item.price_per_day, item.currency)}
          <span className="text-xs font-normal text-stone-400"> /day</span>
        </p>
      </div>
    </Link>
  );
}

export function ItemCardSkeleton() {
  return (
    <div>
      <div className="shimmer aspect-[3/4] rounded-2xl" />
      <div className="shimmer mt-2 h-3.5 w-3/4 rounded" />
      <div className="shimmer mt-1.5 h-3 w-1/2 rounded" />
    </div>
  );
}
