"use client";

import { Suspense, useEffect, useMemo, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import {
  SearchResult,
  SearchResponse,
  formatDistance,
  formatPrice,
  medicineLabel,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { getCurrentLocation, LatLng, DEFAULT_LOCATION } from "@/lib/geo";
import { Header, Spinner, OpenBadge } from "@/components/ui";
import { Map } from "@/components/Map";

function ResultsInner() {
  const router = useRouter();
  const params = useSearchParams();
  const { api, ready } = useApp();

  const medicineId = params.get("medicine_id") || "";
  const q = params.get("q") || "";

  const [loc, setLoc] = useState<LatLng | null>(null);
  const [results, setResults] = useState<SearchResult[] | null>(null);
  const [radiusM, setRadiusM] = useState<number | null>(null);
  const [maxedOut, setMaxedOut] = useState(false);
  const [sort, setSort] = useState<"distance" | "price">("distance");
  const [view, setView] = useState<"list" | "map">("list");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    getCurrentLocation().then(setLoc);
  }, []);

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

  const markers = useMemo(
    () =>
      (results || [])
        .filter((r) => r.pharmacy.lat != null && r.pharmacy.lng != null)
        .map((r) => ({
          id: r.pharmacy.id,
          lat: r.pharmacy.lat!,
          lng: r.pharmacy.lng!,
          label: r.pharmacy.name,
        })),
    [results]
  );

  return (
    <main className="mx-auto max-w-md pb-16">
      <Header title={q || "Results"} back={() => router.back()} />

      <div className="flex items-center justify-between gap-2 px-4 py-2">
        <div className="flex rounded-lg bg-slate-100 p-0.5 text-sm">
          {(["distance", "price"] as const).map((s) => (
            <button
              key={s}
              onClick={() => setSort(s)}
              className={`rounded-md px-3 py-1 capitalize ${
                sort === s ? "bg-white shadow font-medium" : "text-slate-500"
              }`}
            >
              {s}
            </button>
          ))}
        </div>
        <div className="flex rounded-lg bg-slate-100 p-0.5 text-sm">
          {(["list", "map"] as const).map((v) => (
            <button
              key={v}
              onClick={() => setView(v)}
              className={`rounded-md px-3 py-1 capitalize ${
                view === v ? "bg-white shadow font-medium" : "text-slate-500"
              }`}
            >
              {v}
            </button>
          ))}
        </div>
      </div>

      {error && (
        <p className="px-4 text-sm text-red-600">{error}</p>
      )}

      {results && results.length > 0 && radiusM != null && (
        <p className="px-4 pb-1 text-xs text-slate-400">
          {results.length} found within {formatDistance(radiusM)} of you
          {maxedOut ? " (searched all of Ethiopia)" : ""}
        </p>
      )}

      {!results ? (
        <Spinner label="Searching outward from your location…" />
      ) : results.length === 0 ? (
        <div className="px-4 py-12 text-center text-slate-500">
          <p className="text-4xl">🔍</p>
          <p className="mt-2 font-medium">
            No pharmacy in Ethiopia has this listed yet.
          </p>
          <p className="mt-1 text-sm">
            Try a different name or spelling. We log unmet searches to help
            pharmacies stock it.
          </p>
        </div>
      ) : view === "map" ? (
        <Map
          className="h-[70vh] w-full"
          center={loc || DEFAULT_LOCATION}
          user={loc || undefined}
          markers={markers}
          onMarkerClick={(id) => router.push(`/pharmacy/${id}`)}
        />
      ) : (
        <ul className="divide-y divide-slate-100">
          {results.map((r) => (
            <li key={r.product.id}>
              <button
                onClick={() => router.push(`/pharmacy/${r.pharmacy.id}`)}
                className="flex w-full items-center gap-3 px-4 py-3 text-left hover:bg-slate-50"
              >
                <div className="flex-1">
                  <p className="font-semibold text-slate-900">
                    {r.pharmacy.name}
                  </p>
                  <p className="text-xs text-slate-500">
                    {medicineLabel(r.product.medicine, r.product.custom_name)}
                  </p>
                  <div className="mt-1 flex items-center gap-2">
                    <OpenBadge isOpen={r.is_open} />
                    <span className="text-xs text-slate-400">
                      {formatDistance(r.distance_m)}
                    </span>
                  </div>
                </div>
                <div className="text-right">
                  <p className="font-semibold text-brand-dark">
                    {formatPrice(r.product.price, r.product.currency)}
                  </p>
                  <span className="text-xs text-slate-400">›</span>
                </div>
              </button>
            </li>
          ))}
        </ul>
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
