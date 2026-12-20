import type { LatLng } from "./geo";

const OSRM_URL =
  process.env.NEXT_PUBLIC_OSRM_URL || "https://router.project-osrm.org";

export interface RouteResult {
  geojson: GeoJSON.Feature<GeoJSON.LineString>;
  distanceM: number;
  durationS: number;
}

// Fetch a driving route from OSRM between two points.
export async function fetchRoute(
  from: LatLng,
  to: LatLng
): Promise<RouteResult | null> {
  const coords = `${from.lng},${from.lat};${to.lng},${to.lat}`;
  const url = `${OSRM_URL}/route/v1/driving/${coords}?overview=full&geometries=geojson`;
  try {
    const res = await fetch(url);
    if (!res.ok) return null;
    const data = await res.json();
    const route = data.routes?.[0];
    if (!route) return null;
    return {
      geojson: {
        type: "Feature",
        properties: {},
        geometry: route.geometry,
      },
      distanceM: route.distance,
      durationS: route.duration,
    };
  } catch {
    return null;
  }
}

// External maps fallback (opens the device's map app).
export function externalDirectionsUrl(to: LatLng): string {
  return `https://www.openstreetmap.org/directions?to=${to.lat}%2C${to.lng}`;
}
