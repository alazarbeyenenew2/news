"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import {
  Pharmacy,
  Product,
  formatPrice,
  formatHours,
  medicineLabel,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { getCurrentLocation, LatLng, DEFAULT_LOCATION } from "@/lib/geo";
import { fetchRoute, externalDirectionsUrl, RouteResult } from "@/lib/osrm";
import { Header, Spinner, OpenBadge } from "@/components/ui";
import { Map } from "@/components/Map";

interface DetailResponse {
  pharmacy: Pharmacy;
  products: Product[];
  is_open: boolean;
}

export default function PharmacyPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const { api, ready } = useApp();

  const [data, setData] = useState<DetailResponse | null>(null);
  const [loc, setLoc] = useState<LatLng | null>(null);
  const [route, setRoute] = useState<RouteResult | null>(null);
  const [reported, setReported] = useState<Record<string, boolean>>({});
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    getCurrentLocation().then(setLoc);
  }, []);

  useEffect(() => {
    if (!ready) return;
    api
      .get<DetailResponse>(`/api/pharmacies/${id}`)
      .then(setData)
      .catch((e) => setError(e.message));
  }, [ready, id, api]);

  async function getDirections() {
    if (!data?.pharmacy.lat || !data.pharmacy.lng) return;
    const from = loc || DEFAULT_LOCATION;
    const r = await fetchRoute(from, {
      lat: data.pharmacy.lat,
      lng: data.pharmacy.lng,
    });
    if (r) setRoute(r);
    else
      window.open(
        externalDirectionsUrl({
          lat: data.pharmacy.lat,
          lng: data.pharmacy.lng,
        }),
        "_blank"
      );
  }

  async function report(productId: string) {
    try {
      await api.post(`/api/products/${productId}/report`);
      setReported((m) => ({ ...m, [productId]: true }));
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not report");
    }
  }

  if (error) return <p className="p-4 text-red-600">{error}</p>;
  if (!data) return <Spinner label="Loading pharmacy…" />;

  const { pharmacy: ph } = data;
  const pharmacyLoc =
    ph.lat != null && ph.lng != null ? { lat: ph.lat, lng: ph.lng } : null;

  return (
    <main className="mx-auto max-w-md pb-20">
      <Header title={ph.name} back={() => router.back()} />

      {ph.storefront_photo_url ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={ph.storefront_photo_url}
          alt={ph.name}
          className="h-44 w-full object-cover"
        />
      ) : (
        <div className="flex h-32 w-full items-center justify-center bg-slate-100 text-4xl">
          🏥
        </div>
      )}

      <div className="space-y-1 px-4 py-3">
        <div className="flex items-center gap-2">
          <h2 className="text-xl font-bold text-slate-900">{ph.name}</h2>
          <OpenBadge isOpen={data.is_open} />
        </div>
        {ph.address && <p className="text-sm text-slate-600">{ph.address}</p>}
        <p className="text-xs text-slate-400">{formatHours(ph.opening_hours)}</p>
      </div>

      <div className="flex gap-2 px-4">
        {ph.phone && (
          <a
            href={`tel:${ph.phone}`}
            className="flex-1 rounded-xl bg-brand py-3 text-center font-semibold text-white"
          >
            📞 Call to confirm
          </a>
        )}
        {pharmacyLoc && (
          <button
            onClick={getDirections}
            className="flex-1 rounded-xl border border-brand py-3 text-center font-semibold text-brand-dark"
          >
            🧭 Directions
          </button>
        )}
      </div>

      {pharmacyLoc && (
        <div className="px-4 py-3">
          <Map
            className="h-56 w-full overflow-hidden rounded-xl"
            center={pharmacyLoc}
            user={loc || undefined}
            markers={[{ id: ph.id, ...pharmacyLoc, label: ph.name, active: true }]}
            route={route?.geojson || null}
          />
          {route && (
            <p className="mt-1 text-center text-xs text-slate-500">
              ~{(route.distanceM / 1000).toFixed(1)} km ·{" "}
              {Math.round(route.durationS / 60)} min drive
            </p>
          )}
        </div>
      )}

      <h3 className="px-4 pb-1 pt-3 text-sm font-semibold uppercase tracking-wide text-slate-400">
        Products
      </h3>
      <ul className="divide-y divide-slate-100">
        {data.products.map((p) => (
          <li key={p.id} className="flex items-center gap-3 px-4 py-3">
            <div className="flex-1">
              <p className="font-medium text-slate-900">
                {medicineLabel(p.medicine, p.custom_name)}
              </p>
              <p className="text-sm text-brand-dark">
                {formatPrice(p.price, p.currency)}
              </p>
            </div>
            {reported[p.id] ? (
              <span className="text-xs text-slate-400">Thanks — reported</span>
            ) : (
              <button
                onClick={() => report(p.id)}
                className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs text-slate-600 hover:bg-slate-50"
              >
                It wasn&apos;t available
              </button>
            )}
          </li>
        ))}
        {data.products.length === 0 && (
          <li className="px-4 py-6 text-center text-sm text-slate-400">
            No products listed.
          </li>
        )}
      </ul>
    </main>
  );
}
