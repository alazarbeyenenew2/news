"use client";

import { useState } from "react";
import {
  OpeningHours,
  Weekday,
  DAYS,
  DAY_LABELS,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { Button, Card, Field } from "@/components/ui";
import { LocationPicker } from "@/components/LocationPicker";

const DEFAULT_CENTER = { lat: 9.0108, lng: 38.7613 }; // Bole, Addis Ababa

export function RegistrationForm() {
  const { api, refresh } = useApp();
  const [form, setForm] = useState({
    name: "",
    owner_name: "",
    phone: "",
    license_number: "",
    license_photo_url: "",
    storefront_photo_url: "",
    address: "",
  });
  const [loc, setLoc] = useState(DEFAULT_CENTER);
  const [days, setDays] = useState<Record<Weekday, boolean>>({
    mon: true, tue: true, wed: true, thu: true, fri: true, sat: true, sun: false,
  });
  const [open, setOpen] = useState("08:00");
  const [close, setClose] = useState("20:00");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function set(k: keyof typeof form) {
    return (e: React.ChangeEvent<HTMLInputElement>) =>
      setForm((f) => ({ ...f, [k]: e.target.value }));
  }

  function useMyLocation() {
    navigator.geolocation?.getCurrentPosition(
      (p) => setLoc({ lat: p.coords.latitude, lng: p.coords.longitude }),
      () => setError("Could not get your location — set it on the map.")
    );
  }

  async function submit() {
    if (!form.name.trim()) {
      setError("Pharmacy name is required.");
      return;
    }
    const opening_hours: OpeningHours = {};
    DAYS.forEach((d) => {
      if (days[d]) opening_hours[d] = { open, close };
    });
    setSaving(true);
    setError(null);
    try {
      await api.post("/api/pharmacy", { ...form, lat: loc.lat, lng: loc.lng, opening_hours });
      await refresh();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Registration failed");
      setSaving(false);
    }
  }

  return (
    <div className="space-y-4">
      <div>
        <h2 className="text-xl font-bold text-slate-900">
          Register your pharmacy
        </h2>
        <p className="text-sm text-slate-500">
          Your account stays inactive until an admin approves it.
        </p>
      </div>

      {error && (
        <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
          {error}
        </div>
      )}

      <Card>
        <div className="space-y-3">
          <Field label="Pharmacy name" value={form.name} onChange={set("name")} />
          <Field label="Owner name" value={form.owner_name} onChange={set("owner_name")} />
          <Field label="Phone" value={form.phone} onChange={set("phone")} placeholder="09…" />
          <Field label="Address" value={form.address} onChange={set("address")} />
        </div>
      </Card>

      <Card>
        <p className="mb-2 text-sm font-semibold text-slate-700">Verification</p>
        <div className="space-y-3">
          <Field
            label="License number"
            value={form.license_number}
            onChange={set("license_number")}
          />
          <Field
            label="License photo URL"
            value={form.license_photo_url}
            onChange={set("license_photo_url")}
            hint="Upload support comes later; paste an image URL for now."
          />
          <Field
            label="Storefront photo URL"
            value={form.storefront_photo_url}
            onChange={set("storefront_photo_url")}
            hint="Helps customers recognise your shop on the street."
          />
        </div>
      </Card>

      <Card>
        <div className="mb-2 flex items-center justify-between">
          <p className="text-sm font-semibold text-slate-700">Location</p>
          <Button variant="ghost" onClick={useMyLocation}>
            📍 Use my location
          </Button>
        </div>
        <LocationPicker
          value={loc}
          onChange={setLoc}
          className="h-56 w-full overflow-hidden rounded-xl"
        />
        <p className="mt-1 text-xs text-slate-400">
          Tap or drag the pin to your exact shop location.
        </p>
      </Card>

      <Card>
        <p className="mb-2 text-sm font-semibold text-slate-700">Opening hours</p>
        <div className="mb-3 flex flex-wrap gap-1.5">
          {DAYS.map((d) => (
            <button
              key={d}
              onClick={() => setDays((s) => ({ ...s, [d]: !s[d] }))}
              className={`rounded-lg px-2.5 py-1 text-sm ${
                days[d]
                  ? "bg-brand text-white"
                  : "bg-slate-100 text-slate-500"
              }`}
            >
              {DAY_LABELS[d]}
            </button>
          ))}
        </div>
        <div className="flex items-center gap-2 text-sm">
          <span className="text-slate-500">Open</span>
          <input
            type="time"
            value={open}
            onChange={(e) => setOpen(e.target.value)}
            className="rounded-lg border border-slate-200 px-2 py-1"
          />
          <span className="text-slate-500">Close</span>
          <input
            type="time"
            value={close}
            onChange={(e) => setClose(e.target.value)}
            className="rounded-lg border border-slate-200 px-2 py-1"
          />
        </div>
      </Card>

      <Button onClick={submit} disabled={saving} className="w-full py-3">
        {saving ? "Submitting…" : "Submit for approval"}
      </Button>
    </div>
  );
}
