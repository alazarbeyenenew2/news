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
}

interface Props {
  center: { lat: number; lng: number };
  user?: { lat: number; lng: number };
  markers?: MapMarker[];
  route?: GeoJSON.Feature<GeoJSON.LineString> | null;
  onMarkerClick?: (id: string) => void;
  className?: string;
}

const TILE_URL =
  process.env.NEXT_PUBLIC_TILE_URL ||
  "https://tile.openstreetmap.org/{z}/{x}/{y}.png";

export function Map({
  center,
  user,
  markers = [],
  route,
  onMarkerClick,
  className,
}: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<MLMap | null>(null);
  const markerObjs = useRef<Marker[]>([]);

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
    });
    map.addControl(new maplibregl.NavigationControl(), "top-right");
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
      const el = document.createElement("div");
      el.className =
        "h-4 w-4 rounded-full border-2 border-white bg-blue-500 shadow";
      markerObjs.current.push(
        new maplibregl.Marker({ element: el })
          .setLngLat([user.lng, user.lat])
          .addTo(map)
      );
    }

    markers.forEach((mk) => {
      const el = document.createElement("div");
      el.style.cursor = "pointer";
      el.innerHTML = `<div style="font-size:26px;line-height:1;${
        mk.active ? "transform:scale(1.3)" : ""
      }">📍</div>`;
      el.title = mk.label || "";
      el.onclick = () => onMarkerClick?.(mk.id);
      markerObjs.current.push(
        new maplibregl.Marker({ element: el, anchor: "bottom" })
          .setLngLat([mk.lng, mk.lat])
          .addTo(map)
      );
    });

    // Fit bounds to markers + user.
    const pts = [...markers.map((m) => [m.lng, m.lat] as [number, number])];
    if (user) pts.push([user.lng, user.lat]);
    if (pts.length > 1) {
      const bounds = pts.reduce(
        (b, p) => b.extend(p),
        new maplibregl.LngLatBounds(pts[0], pts[0])
      );
      map.fitBounds(bounds, { padding: 60, maxZoom: 15, duration: 400 });
    } else if (pts.length === 1) {
      map.easeTo({ center: pts[0], zoom: 14 });
    }
  }, [markers, user, onMarkerClick]);

  // Update route line.
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;
    const apply = () => {
      const src = map.getSource("route") as maplibregl.GeoJSONSource | undefined;
      if (route) {
        if (src) src.setData(route);
        else {
          map.addSource("route", { type: "geojson", data: route });
          map.addLayer({
            id: "route",
            type: "line",
            source: "route",
            paint: { "line-color": "#0ea5a3", "line-width": 5 },
          });
        }
      } else if (src) {
        if (map.getLayer("route")) map.removeLayer("route");
        map.removeSource("route");
      }
    };
    if (map.isStyleLoaded()) apply();
    else map.once("load", apply);
  }, [route]);

  return <div ref={containerRef} className={className} />;
}
