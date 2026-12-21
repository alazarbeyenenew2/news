import type { LatLng } from "./geo";

const OSRM_URL =
  process.env.NEXT_PUBLIC_OSRM_URL || "https://router.project-osrm.org";

export type TravelMode = "driving" | "walking" | "cycling";

// City-average speeds (km/h) used to estimate time when the routing server
// does not serve a given profile (the public OSRM demo only has driving).
const SPEED_KMH: Record<TravelMode, number> = {
  driving: 30,
  walking: 5,
  cycling: 15,
};

export interface RouteStep {
  instruction: string;
  name: string;
  distanceM: number;
  type: string;
  modifier?: string;
}

export interface RouteResult {
  geojson: GeoJSON.Feature<GeoJSON.LineString>;
  distanceM: number;
  durationS: number;
  steps: RouteStep[];
  /** True when the geometry/time is an estimate, not a real road route. */
  approximate?: boolean;
}

// Turn a raw OSRM maneuver into a short, human-readable instruction.
function maneuverText(step: any): string {
  const m = step.maneuver || {};
  const type: string = m.type || "";
  const modifier: string = m.modifier || "";
  const name: string = step.name || "";
  const onto = name ? ` onto ${name}` : "";
  const on = name ? ` on ${name}` : "";
  const dir = modifier ? modifier.replace(/^\w/, (c: string) => c.toUpperCase()) : "";

  switch (type) {
    case "depart":
      return name ? `Head ${modifier || ""} on ${name}`.replace("  ", " ") : "Start";
    case "turn":
      return `Turn ${modifier}${onto}`.trim();
    case "end of road":
      return `Turn ${modifier}${onto}`.trim();
    case "new name":
    case "continue":
      return `Continue${on}` || "Continue";
    case "merge":
      return `Merge${onto}`;
    case "on ramp":
      return `Take the ramp${onto}`;
    case "off ramp":
      return `Take the exit${onto}`;
    case "fork":
      return `Keep ${modifier || "straight"}${onto}`.trim();
    case "roundabout":
    case "rotary":
      return m.exit ? `Take exit ${m.exit} at the roundabout` : "Enter the roundabout";
    case "arrive":
      return "Arrive at your destination";
    default:
      return (dir ? `${dir}${onto}` : type || "Continue").trim();
  }
}

function parseSteps(route: any): RouteStep[] {
  const legs = route.legs || [];
  const steps: RouteStep[] = [];
  for (const leg of legs) {
    for (const s of leg.steps || []) {
      steps.push({
        instruction: maneuverText(s),
        name: s.name || "",
        distanceM: s.distance || 0,
        type: s.maneuver?.type || "",
        modifier: s.maneuver?.modifier,
      });
    }
  }
  return steps;
}

async function request(from: LatLng, to: LatLng, mode: TravelMode): Promise<RouteResult | null> {
  const coords = `${from.lng},${from.lat};${to.lng},${to.lat}`;
  const url = `${OSRM_URL}/route/v1/${mode}/${coords}?overview=full&geometries=geojson&steps=true`;
  const res = await fetch(url);
  if (!res.ok) return null;
  const data = await res.json();
  const route = data.routes?.[0];
  if (!route) return null;
  return {
    geojson: { type: "Feature", properties: {}, geometry: route.geometry },
    distanceM: route.distance,
    durationS: route.duration,
    steps: parseSteps(route),
  };
}

// Fetch a route for the given travel mode. If the routing server does not
// serve that profile (the public OSRM demo only serves driving), reuse the
// driving geometry and re-estimate the time from the mode's average speed so
// walking and cycling still work end-to-end.
export async function fetchRoute(
  from: LatLng,
  to: LatLng,
  mode: TravelMode = "driving"
): Promise<RouteResult | null> {
  try {
    const direct = await request(from, to, mode);
    if (direct) return direct;

    if (mode !== "driving") {
      const base = await request(from, to, "driving");
      if (base) {
        return {
          ...base,
          durationS: estimateDuration(base.distanceM, mode),
          approximate: true,
        };
      }
    }
    return null;
  } catch {
    return null;
  }
}

function estimateDuration(distanceM: number, mode: TravelMode): number {
  return (distanceM / 1000 / SPEED_KMH[mode]) * 3600;
}

function haversineM(from: LatLng, to: LatLng): number {
  const R = 6371000;
  const toRad = (d: number) => (d * Math.PI) / 180;
  const dLat = toRad(to.lat - from.lat);
  const dLng = toRad(to.lng - from.lng);
  const a =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(toRad(from.lat)) * Math.cos(toRad(to.lat)) * Math.sin(dLng / 2) ** 2;
  return 2 * R * Math.asin(Math.sqrt(a));
}

// Direct-line fallback so directions always render in-app, even with no
// network or routing server.
export function straightRoute(from: LatLng, to: LatLng, mode: TravelMode = "driving"): RouteResult {
  const distanceM = haversineM(from, to);
  return {
    distanceM,
    durationS: estimateDuration(distanceM, mode),
    approximate: true,
    steps: [
      { instruction: "Head toward your destination", name: "", distanceM, type: "depart" },
      { instruction: "Arrive at your destination", name: "", distanceM: 0, type: "arrive" },
    ],
    geojson: {
      type: "Feature",
      properties: {},
      geometry: { type: "LineString", coordinates: [[from.lng, from.lat], [to.lng, to.lat]] },
    },
  };
}

// External maps fallback (opens the device's map app).
export function externalDirectionsUrl(to: LatLng): string {
  return `https://www.openstreetmap.org/directions?to=${to.lat}%2C${to.lng}`;
}
