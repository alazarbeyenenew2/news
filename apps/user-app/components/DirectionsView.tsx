"use client";

import { useEffect, useMemo, useState } from "react";
import { distanceLabel } from "@medicine-finder/shared";
import { Map, MapMarker } from "@/components/Map";
import { fetchRoute, straightRoute, RouteResult, RouteStep, TravelMode } from "@/lib/osrm";
import type { LatLng } from "@/lib/geo";

interface Props {
  from: LatLng;
  to: LatLng;
  destName: string;
  destAddress?: string;
  onClose: () => void;
}

const MODES: { id: TravelMode; label: string; icon: JSX.Element }[] = [
  {
    id: "driving",
    label: "Drive",
    icon: (
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
        <path d="M5 13l1.5-4.5A2 2 0 0 1 8.4 7h7.2a2 2 0 0 1 1.9 1.5L19 13" />
        <path d="M5 13h14v4a1 1 0 0 1-1 1h-1a1 1 0 0 1-1-1v-1H8v1a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1z" />
        <circle cx="7.5" cy="15.5" r=".6" fill="currentColor" />
        <circle cx="16.5" cy="15.5" r=".6" fill="currentColor" />
      </svg>
    ),
  },
  {
    id: "walking",
    label: "Walk",
    icon: (
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
        <circle cx="13" cy="4" r="1.6" />
        <path d="M13 7l-2 4 3 2 1 5M11 11l-3 1-1 4M14 13l3-1" />
      </svg>
    ),
  },
  {
    id: "cycling",
    label: "Cycle",
    icon: (
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
        <circle cx="6" cy="17" r="3" />
        <circle cx="18" cy="17" r="3" />
        <path d="M6 17l4-7h5l-3 7M10 10l2-3h3" />
      </svg>
    ),
  },
];

export function DirectionsView({ from, to, destName, destAddress, onClose }: Props) {
  const [mode, setMode] = useState<TravelMode>("driving");
  const [route, setRoute] = useState<RouteResult | null>(null);
  const [loading, setLoading] = useState(true);
  const [stepsOpen, setStepsOpen] = useState(false);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    fetchRoute(from, to, mode).then((r) => {
      if (cancelled) return;
      setRoute(r ?? straightRoute(from, to, mode));
      setLoading(false);
    });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [mode, from.lat, from.lng, to.lat, to.lng]);

  const markers: MapMarker[] = useMemo(
    () => [{ id: "dest", lat: to.lat, lng: to.lng, kind: "match", label: destName }],
    [to.lat, to.lng, destName]
  );

  const eta = useMemo(() => {
    if (!route) return "";
    const arrive = new Date(Date.now() + route.durationS * 1000);
    return arrive.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
  }, [route]);

  const minutes = route ? Math.max(1, Math.round(route.durationS / 60)) : 0;

  return (
    <div className="fixed inset-0 z-50 mx-auto flex max-w-md flex-col bg-cream">
      {/* Top bar */}
      <div className="flex items-center gap-3 px-4 pt-[max(0.75rem,env(safe-area-inset-top))] pb-3">
        <button
          onClick={onClose}
          aria-label="Close directions"
          className="-ml-1 grid h-9 w-9 place-items-center rounded-full text-stone-600 hover:bg-stone-200/60"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M15 18l-6-6 6-6" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        </button>
        <div className="min-w-0 flex-1">
          <p className="truncate font-serif text-lg font-semibold text-ink">{destName}</p>
          {destAddress && <p className="truncate text-xs text-stone-500">{destAddress}</p>}
        </div>
      </div>

      {/* Travel modes */}
      <div className="flex gap-2 px-4 pb-3">
        {MODES.map((m) => {
          const active = m.id === mode;
          return (
            <button
              key={m.id}
              onClick={() => setMode(m.id)}
              className={`flex flex-1 items-center justify-center gap-1.5 rounded-xl border py-2 text-sm font-semibold transition ${
                active
                  ? "border-brand bg-brand text-white"
                  : "border-stone-300 bg-white text-stone-600 hover:border-brand/40"
              }`}
            >
              {m.icon}
              {m.label}
            </button>
          );
        })}
      </div>

      {/* Map */}
      <div className="relative flex-1">
        <Map
          center={from}
          user={from}
          markers={markers}
          route={route?.geojson}
          fit={false}
          fitRoute
          showLocate
          className="h-full w-full"
        />
      </div>

      {/* Bottom sheet: summary + turn-by-turn */}
      <div className="rounded-t-3xl border-t border-stone-200 bg-white shadow-[0_-8px_24px_rgba(0,0,0,0.08)]">
        <div className="px-5 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))]">
          <div className="mx-auto mb-3 h-1 w-10 rounded-full bg-stone-300" />

          {loading && !route ? (
            <div className="flex items-center gap-3 py-2 text-stone-500">
              <div className="h-5 w-5 animate-spin rounded-full border-2 border-brand-light border-t-brand" />
              <span className="text-sm">Finding the best route…</span>
            </div>
          ) : route ? (
            <>
              <div className="flex items-end justify-between">
                <div>
                  <p className="text-2xl font-bold text-ink">
                    {minutes} <span className="text-base font-semibold text-stone-500">min</span>
                  </p>
                  <p className="text-sm text-stone-500">
                    {distanceLabel(route.distanceM)} · arrive {eta}
                  </p>
                </div>
                <button
                  onClick={() => setStepsOpen((v) => !v)}
                  className="flex items-center gap-1 rounded-full bg-stone-100 px-3 py-1.5 text-sm font-semibold text-ink"
                >
                  Steps
                  <svg
                    width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2"
                    className={`transition-transform ${stepsOpen ? "rotate-180" : ""}`}
                  >
                    <path d="M6 9l6 6 6-6" strokeLinecap="round" strokeLinejoin="round" />
                  </svg>
                </button>
              </div>

              {route.approximate && (
                <p className="mt-2 rounded-lg bg-amber-50 px-3 py-1.5 text-[11px] text-amber-700">
                  Approximate route — turn-by-turn may be limited for this travel mode.
                </p>
              )}

              <div
                className={`overflow-y-auto transition-[max-height] duration-300 ${
                  stepsOpen ? "mt-3 max-h-[42vh]" : "max-h-0"
                }`}
              >
                <ol className="space-y-0">
                  {route.steps.map((s, i) => (
                    <StepRow key={i} step={s} last={i === route.steps.length - 1} />
                  ))}
                </ol>
              </div>
            </>
          ) : null}
        </div>
      </div>
    </div>
  );
}

function StepRow({ step, last }: { step: RouteStep; last: boolean }) {
  return (
    <li className="flex items-start gap-3 border-b border-stone-100 py-3 last:border-0">
      <span className="mt-0.5 grid h-8 w-8 shrink-0 place-items-center rounded-full bg-brand-light text-brand">
        <ManeuverIcon type={step.type} modifier={step.modifier} />
      </span>
      <div className="min-w-0 flex-1">
        <p className="text-sm font-medium text-ink">{step.instruction}</p>
        {!last && step.distanceM > 0 && (
          <p className="text-xs text-stone-400">{distanceLabel(step.distanceM)}</p>
        )}
      </div>
    </li>
  );
}

// Rotate a single arrow glyph to match the maneuver, with a couple of
// special-case icons for start and arrival.
function ManeuverIcon({ type, modifier }: { type: string; modifier?: string }) {
  if (type === "arrive") {
    return (
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M12 21s-7-5.6-7-11a7 7 0 0 1 14 0c0 5.4-7 11-7 11z" />
        <circle cx="12" cy="10" r="2.3" />
      </svg>
    );
  }
  if (type === "depart") {
    return (
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <circle cx="12" cy="12" r="4" />
      </svg>
    );
  }
  const rot: Record<string, number> = {
    left: -90,
    "slight left": -45,
    "sharp left": -135,
    right: 90,
    "slight right": 45,
    "sharp right": 135,
    straight: 0,
    uturn: 180,
  };
  const deg = modifier != null ? rot[modifier] ?? 0 : 0;
  return (
    <svg
      width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"
      style={{ transform: `rotate(${deg}deg)` }}
    >
      <path d="M12 20V6" />
      <path d="M6 11l6-6 6 6" />
    </svg>
  );
}
