"use client";

import { Suspense, useEffect, useMemo, useRef, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import {
  SearchResult,
  SearchResponse,
  NearbyPharmaciesResponse,
  NearbyPharmacy,
  formatDistance,
  formatPrice,
  medicineLabel,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { DEFAULT_LOCATION } from "@/lib/geo";
import { fetchRoute, externalDirectionsUrl, RouteResult } from "@/lib/osrm";
import { Spinner, OpenBadge } from "@/components/ui";
import { Map, MapMarker } from "@/components/Map";

function ResultsInner() {
  const router = useRouter();
  const params = useSearchParams();
  const { api, ready, location, locating } = useApp();
  const loc = location; // resolved at app launch

  const medicineId = params.get("medicine_id") || "";
  const q = params.get("q") || "";

  const [results, setResults] = useState<SearchResult[] | null>(null);
  const [nearby, setNearby] = useState<NearbyPharmacy[]>([]);
  const [radiusM, setRadiusM] = useState<number | null>(null);
  const [maxedOut, setMaxedOut] = useState(false);
  const [sort, setSort] = useState<"distance" | "price">("distance");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [sheetOpen, setSheetOpen] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // In-app directions.
  const [route, setRoute] = useState<RouteResult | null>(null);
  const [routeFor, setRouteFor] = useState<string | null>(null);
  const [routing, setRouting] = useState(false);

  const cardRefs = useRef<Record<string, HTMLLIElement | null>>({});

  // Medicine availability search (auto-expanding radius).
  useEffect(() => {
    if (!ready || !loc) return;
    const qp = new URLSearchParams({
      lat: String(loc.lat),
      lng: String(loc.lng),
      sort,
    });
    if (medicineId) qp.set("medicine_id", medicineId);
    if (q) qp.set("q", q);
    setResults(null);
    setError(null);
    api
      .get<SearchResponse>(`/api/search?${qp.toString()}`)
      .then((res) => {
        setResults(res.results);
        setRadiusM(res.radius_m);
        setMaxedOut(res.maxed_out);
      })
      .catch((e) => setError(e.message));
  }, [ready, loc, medicineId, q, sort, api]);

  // All pharmacies around the user (map context), within the search radius.
  useEffect(() => {
    if (!ready || !loc) return;
    const r = radiusM && radiusM > 0 ? Math.min(radiusM, 50000) : 8000;
    const qp = new URLSearchParams({
      lat: String(loc.lat),
      lng: String(loc.lng),
      radius: String(r),
      limit: "60",
    });
    api
      .get<NearbyPharmaciesResponse>(`/api/pharmacies/nearby?${qp.toString()}`)
      .then((res) => setNearby(res.pharmacies))
      .catch(() => setNearby([]));
  }, [ready, loc, radiusM, api]);

  // Build map markers: all nearby as context, matches override as priced pins.
  const markers: MapMarker[] = useMemo(() => {
    const byId: Record<string, MapMarker> = {};
    for (const n of nearby) {
      if (n.pharmacy.lat == null || n.pharmacy.lng == null) continue;
      byId[n.pharmacy.id] = {
        id: n.pharmacy.id,
        lat: n.pharmacy.lat,
        lng: n.pharmacy.lng,
        label: n.pharmacy.name,
        kind: "context",
        isOpen: n.is_open,
      };
    }
    for (const r of results || []) {
      if (r.pharmacy.lat == null || r.pharmacy.lng == null) continue;
      byId[r.pharmacy.id] = {
        id: r.pharmacy.id,
        lat: r.pharmacy.lat,
        lng: r.pharmacy.lng,
        label: r.pharmacy.name,
        kind: "match",
        price: r.product.price != null ? formatPrice(r.product.price, r.product.currency) : undefined,
        isOpen: r.is_open,
      };
    }
    return Object.values(byId);
  }, [nearby, results]);

  const searching = !results;
  const routePharmacy = useMemo(
    () => (results || []).find((r) => r.pharmacy.id === routeFor) || null,
    [results, routeFor]
  );

  function selectPharmacy(id: string) {
    setSelectedId(id);
    if (!route) setSheetOpen(true);
    const el = cardRefs.current[id];
    if (el) el.scrollIntoView({ behavior: "smooth", block: "nearest" });
  }

  async function showDirections(r: SearchResult) {
    const to = r.pharmacy.lat != null && r.pharmacy.lng != null
      ? { lat: r.pharmacy.lat, lng: r.pharmacy.lng }
      : null;
    if (!to) return;
    setSelectedId(r.pharmacy.id);
    setRouting(true);
    try {
      const rt = await fetchRoute(loc || DEFAULT_LOCATION, to);
      if (rt) {
        setRoute(rt);
        setRouteFor(r.pharmacy.id);
        setSheetOpen(false);
      } else {
        window.open(externalDirectionsUrl(to), "_blank");
      }
    } finally {
      setRouting(false);
    }
  }

  function clearDirections() {
    setRoute(null);
    setRouteFor(null);
    setSheetOpen(true);
  }

  return (
    <main className="relative h-[100dvh] w-full overflow-hidden bg-slate-100">
      {/* Full-screen map */}
      <Map
        className="absolute inset-0 h-full w-full"
        center={loc || DEFAULT_LOCATION}
        user={loc || undefined}
        markers={markers}
        selectedId={selectedId}
        searching={searching && !route}
        route={route?.geojson || null}
        onMarkerClick={selectPharmacy}
      />

      {/* Top bar */}
      <div className="pointer-events-none absolute inset-x-0 top-0 z-10 p-3">
        <div className="pointer-events-auto mx-auto flex max-w-md items-center gap-2 rounded-2xl bg-white/95 px-3 py-2.5 shadow-lg backdrop-blur">
          <button
            onClick={() => (route ? clearDirections() : router.back())}
            className="rounded-full p-1 text-slate-500 hover:bg-slate-100"
            aria-label="Back"
          >
            ←
          </button>
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-semibold text-slate-900">{q || "Nearby pharmacies"}</p>
            <p className="truncate text-xs text-slate-400">
              {locating
                ? "Getting your location…"
                : searching
                ? "Searching outward from your location…"
                : results && results.length > 0 && radiusM != null
                ? `${results.length} found within ${formatDistance(radiusM)}${maxedOut ? " · all of Ethiopia" : ""}`
                : "No pharmacy has this listed yet"}
            </p>
          </div>
          <button
            onClick={() => router.push("/")}
            className="rounded-full p-1.5 text-slate-500 hover:bg-slate-100"
            aria-label="New search"
          >
            🔍
          </button>
        </div>
      </div>

      {error && (
        <div className="absolute inset-x-0 top-20 z-10 mx-auto max-w-md px-4">
          <p className="rounded-lg bg-red-50 px-4 py-2 text-center text-sm text-red-700 shadow">{error}</p>
        </div>
      )}

      {/* Directions mode: route card */}
      {route && routePharmacy ? (
        <div className="absolute inset-x-0 bottom-0 z-10 mx-auto max-w-md rounded-t-3xl bg-white p-4 shadow-[0_-8px_30px_rgba(0,0,0,0.12)]">
          <div className="flex items-start gap-3">
            <div className="flex h-11 w-11 flex-none items-center justify-center rounded-xl bg-brand-light/40 text-xl">🧭</div>
            <div className="min-w-0 flex-1">
              <p className="truncate font-semibold text-slate-900">{routePharmacy.pharmacy.name}</p>
              <p className="text-sm text-slate-500">
                {(route.distanceM / 1000).toFixed(1)} km · {Math.round(route.durationS / 60)} min drive
              </p>
            </div>
            <button onClick={clearDirections} className="rounded-full p-1 text-slate-400 hover:bg-slate-100" aria-label="Close directions">
              ✕
            </button>
          </div>
          <div className="mt-3 flex gap-2">
            {routePharmacy.pharmacy.phone && (
              <a href={`tel:${routePharmacy.pharmacy.phone}`} className="flex-1 rounded-xl bg-brand py-2.5 text-center text-sm font-semibold text-white">
                📞 Call
              </a>
            )}
            <a
              href={externalDirectionsUrl({ lat: routePharmacy.pharmacy.lat!, lng: routePharmacy.pharmacy.lng! })}
              target="_blank"
              rel="noopener noreferrer"
              className="flex-1 rounded-xl border border-brand py-2.5 text-center text-sm font-semibold text-brand-dark"
            >
              Open in Maps
            </a>
          </div>
        </div>
      ) : (
        /* Results bottom sheet */
        <div
          className={`absolute inset-x-0 bottom-0 z-10 mx-auto max-w-md rounded-t-3xl bg-white shadow-[0_-8px_30px_rgba(0,0,0,0.12)] transition-[max-height] duration-300 ${
            sheetOpen ? "max-h-[62dvh]" : "max-h-[128px]"
          }`}
        >
          <button
            onClick={() => setSheetOpen((o) => !o)}
            className="flex w-full flex-col items-center pt-2.5"
            aria-label={sheetOpen ? "Collapse" : "Expand"}
          >
            <span className="h-1.5 w-10 rounded-full bg-slate-300" />
          </button>

          <div className="flex items-center justify-between px-4 pb-2 pt-2">
            <p className="text-sm font-semibold text-slate-900">
              {searching ? "Finding pharmacies…" : `${(results || []).length} with ${q || "this medicine"}`}
            </p>
            <div className="flex rounded-lg bg-slate-100 p-0.5 text-xs">
              {(["distance", "price"] as const).map((s) => (
                <button
                  key={s}
                  onClick={() => setSort(s)}
                  className={`rounded-md px-2.5 py-1 capitalize ${
                    sort === s ? "bg-white font-medium shadow" : "text-slate-500"
                  }`}
                >
                  {s}
                </button>
              ))}
            </div>
          </div>

          <div className="max-h-[calc(62dvh-96px)] overflow-y-auto overscroll-contain pb-6">
            {searching ? (
              <Spinner label={locating ? "Getting your location…" : "Looking for nearby pharmacies…"} />
            ) : (results || []).length === 0 ? (
              <div className="px-5 py-10 text-center text-slate-500">
                <p className="text-3xl">🔍</p>
                <p className="mt-2 font-medium">No pharmacy in Ethiopia has this listed yet.</p>
                <p className="mt-1 text-sm">Try a different name or spelling.</p>
              </div>
            ) : (
              <ul className="space-y-2 px-3">
                {(results || []).map((r) => {
                  const selected = r.pharmacy.id === selectedId;
                  return (
                    <li
                      key={r.product.id}
                      ref={(el) => {
                        cardRefs.current[r.pharmacy.id] = el;
                      }}
                    >
                      <div
                        onClick={() => setSelectedId(r.pharmacy.id)}
                        className={`rounded-2xl border p-3 transition ${
                          selected ? "border-brand bg-brand-light/20" : "border-slate-100 bg-white"
                        }`}
                      >
                        <div className="flex items-start gap-3">
                          <div className="flex h-11 w-11 flex-none items-center justify-center rounded-xl bg-brand-light/40 text-xl">
                            🏥
                          </div>
                          <div className="min-w-0 flex-1">
                            <p className="truncate font-semibold text-slate-900">{r.pharmacy.name}</p>
                            <p className="truncate text-xs text-slate-500">
                              {medicineLabel(r.product.medicine, r.product.custom_name)}
                            </p>
                            <div className="mt-1 flex items-center gap-2">
                              <OpenBadge isOpen={r.is_open} />
                              <span className="text-xs text-slate-400">{formatDistance(r.distance_m)}</span>
                            </div>
                          </div>
                          <div className="text-right">
                            <p className="font-bold text-brand-dark">
                              {formatPrice(r.product.price, r.product.currency)}
                            </p>
                          </div>
                        </div>

                        <div className="mt-3 flex gap-2">
                          {r.pharmacy.phone && (
                            <a
                              href={`tel:${r.pharmacy.phone}`}
                              onClick={(e) => e.stopPropagation()}
                              className="flex-1 rounded-xl bg-brand py-2 text-center text-sm font-semibold text-white"
                            >
                              📞 Call
                            </a>
                          )}
                          {r.pharmacy.lat != null && r.pharmacy.lng != null && (
                            <button
                              onClick={(e) => {
                                e.stopPropagation();
                                showDirections(r);
                              }}
                              disabled={routing}
                              className="flex-1 rounded-xl border border-brand py-2 text-center text-sm font-semibold text-brand-dark disabled:opacity-60"
                            >
                              🧭 Directions
                            </button>
                          )}
                          <button
                            onClick={(e) => {
                              e.stopPropagation();
                              router.push(`/pharmacy/${r.pharmacy.id}`);
                            }}
                            className="flex-1 rounded-xl border border-slate-200 py-2 text-center text-sm font-semibold text-slate-600"
                          >
                            Details ›
                          </button>
                        </div>
                      </div>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        </div>
      )}
    </main>
  );
}

export default function ResultsPage() {
  return (
    <Suspense fallback={<Spinner label="Loading…" />}>
      <ResultsInner />
    </Suspense>
  );
}
