export interface LatLng {
  lat: number;
  lng: number;
}

// Fallback centre: Bole, Addis Ababa (used when geolocation is unavailable).
export const DEFAULT_LOCATION: LatLng = { lat: 9.0108, lng: 38.7613 };

export function getCurrentLocation(): Promise<LatLng> {
  return new Promise((resolve) => {
    if (typeof navigator === "undefined" || !navigator.geolocation) {
      resolve(DEFAULT_LOCATION);
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => resolve({ lat: pos.coords.latitude, lng: pos.coords.longitude }),
      () => resolve(DEFAULT_LOCATION),
      { enableHighAccuracy: true, timeout: 8000, maximumAge: 60000 }
    );
  });
}
