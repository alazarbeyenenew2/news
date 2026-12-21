"use client";

import { useEffect, useRef } from "react";
import maplibregl, { Map as MLMap, Marker } from "maplibre-gl";
import "maplibre-gl/dist/maplibre-gl.css";

export interface MapMarker {
  id: string;
  lat: number;
  lng: number;
  label?: string;
  active?: boolean;
  kind?: "match" | "context";
  price?: string; // short price label for match pins, e.g. "ETB 60"
  isOpen?: boolean;
}

interface Props {
  center: { lat: number; lng: number };
  user?: { lat: number; lng: number };
  markers?: MapMarker[];
  route?: GeoJSON.Feature<GeoJSON.LineString> | null;
  onMarkerClick?: (id: string) => void;
  onMapClick?: (lat: number, lng: number) => void; // tap to place a pin
  selectedId?: string | null;
  searching?: boolean; // show a radar pulse at the user location
  fit?: boolean; // auto-fit bounds to markers (default true)
  fitRoute?: boolean; // frame the whole route when one is present
  showLocate?: boolean; // floating button that recentres on the user
  className?: string;
}

// OpenStreetMap standard tiles — free and open source, no API key.
const TILE_URL =
  process.env.NEXT_PUBLIC_TILE_URL ||
  "https://tile.openstreetmap.org/{z}/{x}/{y}.png";

function userEl(searching?: boolean): HTMLDivElement {
  const el = document.createElement("div");
  el.className = "mf-user";
  el.innerHTML = `
    ${searching ? '<span class="mf-radar"></span><span class="mf-radar mf-radar2"></span>' : ""}
    <span class="mf-dot"></span>`;
  return el;
}

function pharmacyEl(mk: MapMarker, selected: boolean): HTMLDivElement {
  const el = document.createElement("div");
  el.style.cursor = "pointer";
  el.title = mk.label || "";
  if (mk.kind === "context") {
    // Muted dot for pharmacies without the medicine.
    el.innerHTML = `<span class="mf-ctx ${selected ? "mf-ctx-sel" : ""}"></span>`;
    return el;
  }
  // Match pin: teardrop with a shopping-bag glyph and a price pill.
  const scale = selected ? "mf-pin-sel" : "";
  el.innerHTML = `
    <div class="mf-pin ${scale}">
      ${mk.price ? `<span class="mf-price">${mk.price}</span>` : ""}
      <span class="mf-pin-body">
        <svg viewBox="0 0 24 24" width="30" height="30" aria-hidden="true">
          <path d="M12 2C7.6 2 4 5.6 4 10c0 5.6 7 11.4 7.3 11.6.4.3 1 .3 1.4 0C13 21.4 20 15.6 20 10c0-4.4-3.6-8-8-8z"
                fill="${selected ? "#8f2c50" : "#b23a66"}" stroke="#ffffff" stroke-width="1.5"/>
          <g fill="none" stroke="#ffffff" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
            <path d="M8.5 8.5h7l.6 6.2a1 1 0 0 1-1 1.1H8.9a1 1 0 0 1-1-1.1z"/>
            <path d="M10 8.5a2 2 0 0 1 4 0"/>
          </g>
        </svg>
      </span>
    </div>`;
  return el;
}

export function Map({
  center,
  user,
  markers = [],
  route,
  onMarkerClick,
  onMapClick,
  selectedId,
  searching,
  fit = true,
  fitRoute = false,
  showLocate = false,
  className,
}: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<MLMap | null>(null);
  const markerObjs = useRef<Marker[]>([]);
  const rafRef = useRef<number | null>(null);
  const clickRef = useRef(onMapClick);
  clickRef.current = onMapClick;

  const recenter = () => {
    const map = mapRef.current;
    if (!map || !user) return;
    map.easeTo({ center: [user.lng, user.lat], zoom: 15.5, duration: 500 });
  };

  // Init map once.
  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;
    const map = new maplibregl.Map({
      container: containerRef.current,
      style: {
        version: 8,
        sources: {
          osm: {
            type: "raster",
            tiles: [TILE_URL],
            tileSize: 256,
            attribution: "© OpenStreetMap contributors",
          },
        },
        layers: [{ id: "osm", type: "raster", source: "osm" }],
      },
      center: [center.lng, center.lat],
      zoom: 13,
      attributionControl: false,
    });
    map.addControl(new maplibregl.NavigationControl({ showCompass: false }), "top-right");
    map.on("click", (e) => clickRef.current?.(e.lngLat.lat, e.lngLat.lng));
    mapRef.current = map;
    return () => {
      map.remove();
      mapRef.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Update markers.
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;
    markerObjs.current.forEach((m) => m.remove());
    markerObjs.current = [];

    if (user) {
      markerObjs.current.push(
        new maplibregl.Marker({ element: userEl(searching) })
          .setLngLat([user.lng, user.lat])
          .addTo(map)
      );
    }

    markers.forEach((mk) => {
      const selected = mk.id === selectedId;
      const el = pharmacyEl(mk, selected);
      el.onclick = () => onMarkerClick?.(mk.id);
      markerObjs.current.push(
        new maplibregl.Marker({ element: el, anchor: mk.kind === "context" ? "center" : "bottom" })
          .setLngLat([mk.lng, mk.lat])
          .addTo(map)
      );
    });

    if (!fit) return;
    const pts = [...markers.map((m) => [m.lng, m.lat] as [number, number])];
    if (user) pts.push([user.lng, user.lat]);
    if (pts.length > 1) {
      const bounds = pts.reduce(
        (b, p) => b.extend(p),
        new maplibregl.LngLatBounds(pts[0], pts[0])
      );
      map.fitBounds(bounds, { padding: { top: 70, left: 50, right: 50, bottom: 260 }, maxZoom: 15, duration: 500 });
    } else if (pts.length === 1) {
      map.easeTo({ center: pts[0], zoom: 14 });
    }
  }, [markers, user, onMarkerClick, selectedId, searching, fit]);

  // Pan to the selected marker.
  useEffect(() => {
    const map = mapRef.current;
    if (!map || !selectedId) return;
    const mk = markers.find((m) => m.id === selectedId);
    if (mk) map.easeTo({ center: [mk.lng, mk.lat], duration: 400, padding: { bottom: 260, top: 0, left: 0, right: 0 } });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedId]);

  // Update route line.
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;
    if (rafRef.current) cancelAnimationFrame(rafRef.current);

    const apply = () => {
      const src = map.getSource("route") as maplibregl.GeoJSONSource | undefined;
      if (route) {
        const full = route.geometry.coordinates as [number, number][];
        if (!src) {
          map.addSource("route", {
            type: "geojson",
            data: emptyLine(full[0]),
          });
          // White casing under a Google-blue route line.
          map.addLayer({
            id: "route-casing",
            type: "line",
            source: "route",
            layout: { "line-cap": "round", "line-join": "round" },
            paint: { "line-color": "#ffffff", "line-width": 9, "line-opacity": 0.9 },
          });
          map.addLayer({
            id: "route",
            type: "line",
            source: "route",
            layout: { "line-cap": "round", "line-join": "round" },
            paint: { "line-color": "#1a73e8", "line-width": 5.5 },
          });
        }

        // Frame the whole route before drawing it in.
        if (fitRoute && full.length > 1) {
          const bounds = full.reduce(
            (b, p) => b.extend(p),
            new maplibregl.LngLatBounds(full[0], full[0])
          );
          map.fitBounds(bounds, {
            padding: { top: 90, left: 48, right: 48, bottom: 320 },
            maxZoom: 16,
            duration: 500,
          });
        }

        // Animate the line growing from start to destination.
        animateDraw(map, full, rafRef);
      } else if (src) {
        if (map.getLayer("route")) map.removeLayer("route");
        if (map.getLayer("route-casing")) map.removeLayer("route-casing");
        map.removeSource("route");
      }
    };
    if (map.isStyleLoaded()) apply();
    else map.once("load", apply);
  }, [route, fitRoute]);

  useEffect(() => () => {
    if (rafRef.current) cancelAnimationFrame(rafRef.current);
  }, []);

  return (
    <div className={`relative ${className || ""}`}>
      {/* h-full (not absolute inset-0): maplibre-gl.css forces
          position:relative on the map element, which would cancel inset-0. */}
      <div ref={containerRef} className="h-full w-full" />
      {showLocate && (
        <button
          onClick={recenter}
          aria-label="Recentre on my location"
          className="absolute bottom-4 right-3 z-10 grid h-11 w-11 place-items-center rounded-full bg-white text-brand shadow-lg active:scale-95"
        >
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <circle cx="12" cy="12" r="3.5" />
            <path d="M12 2v3M12 19v3M2 12h3M19 12h3" strokeLinecap="round" />
          </svg>
        </button>
      )}
    </div>
  );
}

function emptyLine(start: [number, number]): GeoJSON.Feature<GeoJSON.LineString> {
  return {
    type: "Feature",
    properties: {},
    geometry: { type: "LineString", coordinates: [start] },
  };
}

// Reveal the route by progressively feeding coordinates into the source,
// giving a quick "drawing" effect like modern map apps.
function animateDraw(
  map: MLMap,
  coords: [number, number][],
  rafRef: { current: number | null }
) {
  const src = map.getSource("route") as maplibregl.GeoJSONSource | undefined;
  if (!src) return;
  if (coords.length < 2) {
    src.setData({ type: "Feature", properties: {}, geometry: { type: "LineString", coordinates: coords } });
    return;
  }
  const duration = Math.min(900, 300 + coords.length * 4);
  const start = performance.now();
  const tick = (now: number) => {
    const t = Math.min(1, (now - start) / duration);
    const ease = 1 - Math.pow(1 - t, 3);
    const count = Math.max(2, Math.floor(ease * coords.length));
    src.setData({
      type: "Feature",
      properties: {},
      geometry: { type: "LineString", coordinates: coords.slice(0, count) },
    });
    if (t < 1) rafRef.current = requestAnimationFrame(tick);
    else rafRef.current = null;
  };
  rafRef.current = requestAnimationFrame(tick);
}
