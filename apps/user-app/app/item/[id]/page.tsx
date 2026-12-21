"use client";

import { useEffect, useRef, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import {
  type Item,
  type Review,
  type Measurements,
  priceLabel,
  distanceLabel,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { Map, MapMarker } from "@/components/Map";
import { fetchRoute, RouteResult } from "@/lib/osrm";
import type { LatLng } from "@/lib/geo";
import { ItemCard } from "@/components/ItemCard";
import { Spinner, Stars, StatusBadge, HeartButton, Button, Img } from "@/components/ui";
import { itemBadge } from "@medicine-finder/shared";

export default function ItemPage() {
  const { id } = useParams<{ id: string }>();
  const { api, ready, location, isWished, toggleWishlist } = useApp();

  const [item, setItem] = useState<Item | null>(null);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [similar, setSimilar] = useState<Item[]>([]);
  const [photo, setPhoto] = useState(0);
  const [route, setRoute] = useState<RouteResult | null>(null);
  const [routing, setRouting] = useState(false);
  const [showRent, setShowRent] = useState(false);
  const galleryRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!ready) return;
    api
      .get<{ item: Item; reviews: Review[]; similar: Item[] }>(`/api/items/${id}`)
      .then((d) => {
        setItem(d.item);
        setReviews(d.reviews || []);
        setSimilar(d.similar || []);
      })
      .catch(() => {});
  }, [api, ready, id]);

  if (!item) return <Spinner label="Loading…" />;

  const shop = item.shop;
  const wished = isWished(item.id) || !!item.wishlisted;
  const badge = itemBadge(item.status);
  const canRent = item.status === "available" || item.status === "cleaning";
  const hasShopLoc = shop?.lat != null && shop?.lng != null;

  const getDirections = async () => {
    if (!location || !hasShopLoc) return;
    setRouting(true);
    const dest = { lat: shop!.lat!, lng: shop!.lng! };
    const r = await fetchRoute(location, dest);
    setRouting(false);
    // Stay in-app: if routing is unavailable, draw a direct line instead of
    // handing off to an external maps app.
    setRoute(r ?? straightLineRoute(location, dest));
  };

  const onScroll = () => {
    const el = galleryRef.current;
    if (!el) return;
    setPhoto(Math.round(el.scrollLeft / el.clientWidth));
  };

  const photos = item.photos && item.photos.length ? item.photos : [undefined];
  const markers: MapMarker[] = hasShopLoc
    ? [{ id: shop!.id, lat: shop!.lat!, lng: shop!.lng!, kind: "match", label: shop!.name }]
    : [];

  return (
    <div>
      {/* Gallery */}
      <div className="relative">
        <Link
          href="#"
          onClick={(e) => {
            e.preventDefault();
            history.back();
          }}
          className="absolute left-3 top-3 z-10 grid h-9 w-9 place-items-center rounded-full bg-white/90 shadow"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#1c1917" strokeWidth="2">
            <path d="M15 18l-6-6 6-6" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        </Link>
        <div className="absolute right-3 top-3 z-10">
          <HeartButton active={wished} onClick={() => toggleWishlist(item)} size={22} />
        </div>
        <div
          ref={galleryRef}
          onScroll={onScroll}
          className="no-scrollbar flex aspect-[4/5] snap-x snap-mandatory overflow-x-auto"
        >
          {photos.map((p, i) => (
            <Img key={i} src={p} alt={item.name} className="w-full shrink-0 snap-center" />
          ))}
        </div>
        {photos.length > 1 && (
          <div className="absolute bottom-3 left-0 right-0 flex justify-center gap-1.5">
            {photos.map((_, i) => (
              <span key={i} className={`h-1.5 rounded-full transition-all ${i === photo ? "w-5 bg-white" : "w-1.5 bg-white/60"}`} />
            ))}
          </div>
        )}
        {badge && (
          <div className="absolute left-3 top-14">
            <StatusBadge tone={badge.tone} label={badge.label} />
          </div>
        )}
      </div>

      {/* Title + price */}
      <div className="px-4 pt-4">
        <div className="flex items-start justify-between gap-3">
          <h1 className="font-serif text-xl font-semibold text-ink">{item.name}</h1>
          <div className="text-right">
            <p className="whitespace-nowrap text-lg font-bold text-brand">{priceLabel(item.price_per_day, item.currency)}</p>
            <p className="text-xs text-stone-400">per day</p>
          </div>
        </div>
        {item.name_am && <p className="text-sm text-stone-500">{item.name_am}</p>}
        <div className="mt-1.5 flex items-center gap-3">
          <Stars rating={item.rating} count={item.rating_count} />
          {item.deposit ? <span className="text-xs text-stone-500">Deposit {priceLabel(item.deposit, item.currency)}</span> : null}
        </div>

        {/* Attribute chips */}
        <div className="mt-3 flex flex-wrap gap-2">
          {[item.size && `Size ${item.size}`, item.color, item.fabric, item.condition, item.occasion]
            .filter(Boolean)
            .map((t, i) => (
              <span key={i} className="rounded-full bg-stone-100 px-3 py-1 text-xs text-stone-700">
                {t}
              </span>
            ))}
        </div>
      </div>

      <MeasurementsBlock m={item.measurements} />

      {item.description && (
        <div className="px-4 pt-4">
          <h2 className="mb-1 text-sm font-semibold text-ink">Description</h2>
          <p className="text-sm leading-relaxed text-stone-600">{item.description}</p>
        </div>
      )}

      {/* Shop + directions */}
      {shop && (
        <div className="mt-5 px-4">
          <h2 className="mb-2 text-sm font-semibold text-ink">Shop</h2>
          <div className="overflow-hidden rounded-2xl border border-stone-200 bg-white shadow-sm">
            <Link href={`/shop/${shop.id}`} className="flex items-center gap-3 p-3">
              <Img src={shop.logo_url} alt={shop.name} className="h-11 w-11 shrink-0 rounded-full" />
              <div className="min-w-0 flex-1">
                <p className="flex items-center gap-1 font-medium text-ink">
                  {shop.name}
                  {shop.verified && <span className="text-brand" title="Verified">✓</span>}
                </p>
                <p className="clamp-1 text-xs text-stone-500">{shop.address}</p>
              </div>
              <Stars rating={shop.rating} />
            </Link>

            {hasShopLoc && (
              <div className="relative">
                <Map
                  center={location ?? { lat: shop.lat!, lng: shop.lng! }}
                  user={location ?? undefined}
                  markers={markers}
                  route={route?.geojson}
                  searching={!!location}
                  fit
                  className="h-52 w-full"
                />
                {!route ? (
                  <button
                    onClick={getDirections}
                    disabled={routing || !location}
                    className="absolute bottom-3 left-1/2 -translate-x-1/2 rounded-full bg-brand px-4 py-2 text-sm font-semibold text-white shadow-lg disabled:opacity-60"
                  >
                    {routing ? "Finding route…" : location ? "Get directions" : "Locating you…"}
                  </button>
                ) : (
                  <div className="absolute inset-x-3 bottom-3 flex items-center gap-3 rounded-xl bg-white/95 px-3 py-2 shadow-lg backdrop-blur">
                    <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-brand text-white">
                      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                        <path d="M3 11l19-9-9 19-2-8-8-2z" strokeLinecap="round" strokeLinejoin="round" />
                      </svg>
                    </span>
                    <div className="flex-1">
                      <p className="text-sm font-semibold text-ink">
                        {distanceLabel(route.distanceM)} · {Math.round(route.durationS / 60)} min drive
                      </p>
                      <p className="text-[11px] text-stone-500">Route to {shop.name}</p>
                    </div>
                    <button onClick={() => setRoute(null)} className="text-stone-400" aria-label="Close route">✕</button>
                  </div>
                )}
              </div>
            )}
            {shop.phone && (
              <a href={`tel:${shop.phone}`} className="flex items-center justify-center gap-2 border-t border-stone-100 py-2.5 text-sm font-medium text-brand">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                  <path d="M22 16.9v3a2 2 0 0 1-2.2 2 19.8 19.8 0 0 1-8.6-3.1 19.5 19.5 0 0 1-6-6A19.8 19.8 0 0 1 2.1 4.2 2 2 0 0 1 4.1 2h3a2 2 0 0 1 2 1.7c.1 1 .4 1.9.7 2.8a2 2 0 0 1-.5 2.1L8.1 9.9a16 16 0 0 0 6 6l1.3-1.3a2 2 0 0 1 2.1-.4c.9.3 1.8.6 2.8.7a2 2 0 0 1 1.7 2z" />
                </svg>
                Call shop
              </a>
            )}
          </div>
        </div>
      )}

      {/* Reviews */}
      {reviews.length > 0 && (
        <div className="mt-5 px-4">
          <h2 className="mb-2 text-sm font-semibold text-ink">Reviews</h2>
          <div className="space-y-3">
            {reviews.map((r) => (
              <div key={r.id} className="rounded-xl border border-stone-200 bg-white p-3">
                <div className="flex items-center justify-between">
                  <p className="text-sm font-medium text-ink">{r.author_name || "Customer"}</p>
                  <Stars rating={r.rating} />
                </div>
                {r.comment && <p className="mt-1 text-sm text-stone-600">{r.comment}</p>}
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Similar */}
      {similar.length > 0 && (
        <div className="mt-6 px-4">
          <h2 className="mb-3 text-sm font-semibold text-ink">You may also like</h2>
          <div className="no-scrollbar -mx-4 flex gap-3 overflow-x-auto px-4">
            {similar.map((it) => (
              <div key={it.id} className="w-36 shrink-0">
                <ItemCard item={it} />
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="h-24" />

      {/* Sticky CTA */}
      <div className="fixed inset-x-0 bottom-0 z-30 mx-auto max-w-md border-t border-stone-200 bg-white/95 px-4 py-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] backdrop-blur">
        <div className="flex items-center gap-3">
          <button
            onClick={() => toggleWishlist(item)}
            className="grid h-12 w-12 shrink-0 place-items-center rounded-xl border border-stone-300"
            aria-label="Wishlist"
          >
            <svg width="22" height="22" viewBox="0 0 24 24" fill={wished ? "#b23a66" : "none"} stroke={wished ? "#b23a66" : "#57534e"} strokeWidth="2">
              <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.6l-1-1a5.5 5.5 0 0 0-7.8 7.8l1 1L12 21l7.8-7.6 1-1a5.5 5.5 0 0 0 0-7.8z" />
            </svg>
          </button>
          <div className="flex-1">
            <Button full onClick={() => setShowRent(true)} disabled={!canRent}>
              {canRent ? "Reserve this item" : "Currently unavailable"}
            </Button>
          </div>
        </div>
      </div>

      {showRent && <RentSheet item={item} onClose={() => setShowRent(false)} />}
    </div>
  );
}

// straightLineRoute builds a direct-line route (used when OSRM is unavailable)
// so directions always render in-app rather than opening another app.
function straightLineRoute(from: LatLng, to: LatLng): RouteResult {
  const R = 6371000;
  const toRad = (d: number) => (d * Math.PI) / 180;
  const dLat = toRad(to.lat - from.lat);
  const dLng = toRad(to.lng - from.lng);
  const a =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(toRad(from.lat)) * Math.cos(toRad(to.lat)) * Math.sin(dLng / 2) ** 2;
  const distanceM = 2 * R * Math.asin(Math.sqrt(a));
  return {
    distanceM,
    durationS: (distanceM / 1000 / 25) * 3600, // ~25 km/h city estimate
    geojson: {
      type: "Feature",
      properties: {},
      geometry: { type: "LineString", coordinates: [[from.lng, from.lat], [to.lng, to.lat]] },
    },
  };
}

function MeasurementsBlock({ m }: { m?: Measurements }) {
  if (!m || (m.chest == null && m.waist == null && m.hips == null && m.length == null)) return null;
  const rows: [string, number | undefined][] = [
    ["Chest", m.chest],
    ["Waist", m.waist],
    ["Hips", m.hips],
    ["Length", m.length],
  ];
  return (
    <div className="mt-4 px-4">
      <h2 className="mb-2 text-sm font-semibold text-ink">Measurements</h2>
      <div className="grid grid-cols-4 gap-2">
        {rows
          .filter(([, v]) => v != null)
          .map(([k, v]) => (
            <div key={k} className="rounded-xl bg-stone-100 p-2 text-center">
              <p className="text-sm font-semibold text-ink">{v}<span className="text-xs font-normal text-stone-400">cm</span></p>
              <p className="text-[11px] text-stone-500">{k}</p>
            </div>
          ))}
      </div>
    </div>
  );
}

function RentSheet({ item, onClose }: { item: Item; onClose: () => void }) {
  const { api } = useApp();
  const today = new Date().toISOString().slice(0, 10);
  const [start, setStart] = useState(today);
  const [end, setEnd] = useState(today);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [done, setDone] = useState(false);

  const days = Math.max(1, Math.round((+new Date(end) - +new Date(start)) / 86400000) + 1);
  const rental = (item.price_per_day || 0) * days;
  const deposit = item.deposit || 0;
  const service = Math.round(rental * 0.05);
  const total = rental + deposit + service;

  const book = async () => {
    setBusy(true);
    setErr(null);
    try {
      await api.post(`/api/items/${item.id}/book`, { start_date: start, end_date: end });
      setDone(true);
    } catch (e) {
      const msg = e instanceof Error ? e.message : "Could not request booking";
      setErr(/token|unauth/i.test(msg) ? "Open Qeme inside Telegram to book." : msg);
      setBusy(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 mx-auto flex max-w-md flex-col justify-end bg-black/40" onClick={onClose}>
      <div className="rounded-t-3xl bg-white p-5" onClick={(e) => e.stopPropagation()}>
        <div className="mx-auto mb-4 h-1 w-10 rounded-full bg-stone-300" />

        {done ? (
          <div className="py-4 text-center">
            <div className="mx-auto mb-3 grid h-14 w-14 place-items-center rounded-full bg-green-100 text-green-600">
              <svg width="30" height="30" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
                <path d="M20 6L9 17l-5-5" />
              </svg>
            </div>
            <h2 className="font-serif text-lg font-semibold text-ink">Booking requested</h2>
            <p className="mx-auto mt-1 max-w-xs text-sm text-stone-500">
              {item.shop?.name || "The shop"} will confirm availability. Pay the rental and deposit at pickup.
            </p>
            <div className="mt-4 flex gap-2">
              <Link href="/bookings" className="flex-1 rounded-xl bg-brand py-3 text-center text-sm font-semibold text-white">
                View my rentals
              </Link>
              <button onClick={onClose} className="flex-1 rounded-xl border border-stone-300 py-3 text-sm font-semibold text-ink">
                Done
              </button>
            </div>
          </div>
        ) : (
          <>
            <h2 className="font-serif text-lg font-semibold text-ink">Reserve {item.name}</h2>
            <p className="mb-4 text-xs text-stone-500">Pick your rental dates. The shop confirms availability and the deposit at pickup.</p>

            <div className="grid grid-cols-2 gap-3">
              <label className="text-xs font-medium text-stone-500">
                From
                <input type="date" min={today} value={start} onChange={(e) => setStart(e.target.value)} className="mt-1 w-full rounded-xl border border-stone-300 px-3 py-2 text-sm text-ink" />
              </label>
              <label className="text-xs font-medium text-stone-500">
                To
                <input type="date" min={start} value={end} onChange={(e) => setEnd(e.target.value)} className="mt-1 w-full rounded-xl border border-stone-300 px-3 py-2 text-sm text-ink" />
              </label>
            </div>

            <div className="mt-4 space-y-1.5 rounded-xl bg-stone-50 p-3 text-sm">
              <Line label={`Rental (${days} day${days > 1 ? "s" : ""})`} value={priceLabel(rental, item.currency)} />
              <Line label="Service fee" value={priceLabel(service, item.currency)} />
              <Line label="Refundable deposit" value={priceLabel(deposit, item.currency)} />
              <div className="my-1 border-t border-stone-200" />
              <Line label="Total due at pickup" value={priceLabel(total, item.currency)} bold />
            </div>

            {err && <p className="mt-3 text-center text-sm text-red-600">{err}</p>}
            <div className="mt-4">
              <Button full onClick={book} disabled={busy}>
                {busy ? "Requesting…" : "Request to rent"}
              </Button>
            </div>
            <p className="mt-2 text-center text-[11px] text-stone-400">Online payment is coming soon — for now the shop confirms directly.</p>
          </>
        )}
      </div>
    </div>
  );
}

function Line({ label, value, bold }: { label: string; value: string; bold?: boolean }) {
  return (
    <div className={`flex justify-between ${bold ? "font-semibold text-ink" : "text-stone-600"}`}>
      <span>{label}</span>
      <span>{value}</span>
    </div>
  );
}
