"use client";

import { useEffect, useRef } from "react";
import maplibregl, { Map as MLMap, Marker } from "maplibre-gl";
import "maplibre-gl/dist/maplibre-gl.css";

const TILE_URL =
  process.env.NEXT_PUBLIC_TILE_URL ||
  "https://tile.openstreetmap.org/{z}/{x}/{y}.png";

interface Props {
  value: { lat: number; lng: number };
  onChange: (v: { lat: number; lng: number }) => void;
  className?: string;
}

// A map with a single draggable pin for picking the pharmacy's location.
export function LocationPicker({ value, onChange, className }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<MLMap | null>(null);
  const markerRef = useRef<Marker | null>(null);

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
      center: [value.lng, value.lat],
      zoom: 14,
    });
    const marker = new maplibregl.Marker({ draggable: true, color: "#4f46e5" })
      .setLngLat([value.lng, value.lat])
      .addTo(map);
    marker.on("dragend", () => {
      const ll = marker.getLngLat();
      onChange({ lat: ll.lat, lng: ll.lng });
    });
    map.on("click", (e) => {
      marker.setLngLat(e.lngLat);
      onChange({ lat: e.lngLat.lat, lng: e.lngLat.lng });
    });
    mapRef.current = map;
    markerRef.current = marker;
    return () => {
      map.remove();
      mapRef.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Keep marker in sync when value changes externally (e.g. "use my location").
  useEffect(() => {
    markerRef.current?.setLngLat([value.lng, value.lat]);
    mapRef.current?.easeTo({ center: [value.lng, value.lat] });
  }, [value.lat, value.lng]);

  return <div ref={containerRef} className={className} />;
}
