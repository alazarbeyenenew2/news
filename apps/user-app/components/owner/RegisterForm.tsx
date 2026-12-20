"use client";

import { useEffect, useState } from "react";
import { useRenter } from "@/lib/renter-provider";
import { getCurrentLocation, LatLng } from "@/lib/geo";
import { Map, MapMarker } from "@/components/Map";
import { Header, Button } from "@/components/ui";
import { PhotoUploader } from "@/components/owner/PhotoUploader";

export function RegisterForm() {
  const { register, superOwner } = useRenter();
  const [name, setName] = useState("");
  const [ownerName, setOwnerName] = useState("");
  const [phone, setPhone] = useState("");
  const [address, setAddress] = useState("");
  const [logo, setLogo] = useState<string[]>([]);
  const [gallery, setGallery] = useState<string[]>([]);
  const [loc, setLoc] = useState<LatLng | null>(null);
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    getCurrentLocation().then(setLoc);
  }, []);

  const submit = async () => {
    if (!name.trim()) {
      setErr("Shop name is required");
      return;
    }
    setSaving(true);
    setErr(null);
    try {
      await register({
        name: name.trim(),
        owner_name: ownerName.trim() || undefined,
        phone: phone.trim() || undefined,
        address: address.trim() || undefined,
        logo_url: logo[0] || undefined,
        photos: gallery,
        lat: loc?.lat,
        lng: loc?.lng,
      });
      // provider reloads; page re-renders to pending/dashboard.
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Could not register");
      setSaving(false);
    }
  };

  const markers: MapMarker[] = loc ? [{ id: "shop", lat: loc.lat, lng: loc.lng, kind: "match" }] : [];

  return (
    <div className="pb-8">
      <Header title="Become a shop owner" subtitle="List your clothes for rent" back />
      <div className="space-y-4 px-4 pt-4">
        <div className="rounded-2xl bg-brand-light p-3 text-sm text-brand-dark">
          {superOwner
            ? "✓ Your account is pre-approved — your shop goes live as soon as you register."
            : "After you submit, an admin reviews your shop before it goes live."}
        </div>

        <Field label="Shop name *" value={name} onChange={setName} placeholder="e.g. Addis Elegance Rentals" />
        <Field label="Owner name" value={ownerName} onChange={setOwnerName} placeholder="Your name" />
        <Field label="Phone" value={phone} onChange={setPhone} placeholder="+2519…" type="tel" />
        <Field label="Address" value={address} onChange={setAddress} placeholder="Bole, near Edna Mall" />

        <PhotoUploader value={logo} onChange={setLogo} kind="logo" single label="Shop logo" />
        <PhotoUploader
          value={gallery}
          onChange={setGallery}
          kind="shop"
          max={8}
          label="Shop photos"
          hint="Add photos of your storefront and samples so customers recognise you."
        />

        <div>
          <p className="mb-1.5 text-sm font-medium text-stone-600">Shop location — tap the map to set the pin</p>
          <div className="overflow-hidden rounded-2xl border border-stone-200">
            <Map
              center={loc ?? { lat: 9.0108, lng: 38.7613 }}
              markers={markers}
              onMapClick={(lat, lng) => setLoc({ lat, lng })}
              fit={false}
              className="h-56 w-full"
            />
          </div>
          <button
            onClick={() => getCurrentLocation().then(setLoc)}
            className="mt-2 text-xs font-medium text-brand"
          >
            Use my current location
          </button>
        </div>

        {err && <p className="text-sm text-red-600">{err}</p>}
        <Button full onClick={submit} disabled={saving}>
          {saving ? "Submitting…" : "Submit shop"}
        </Button>
      </div>
    </div>
  );
}

function Field({
  label,
  value,
  onChange,
  placeholder,
  type = "text",
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  type?: string;
}) {
  return (
    <label className="block">
      <span className="mb-1 block text-sm font-medium text-stone-600">{label}</span>
      <input
        type={type}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className="w-full rounded-xl border border-stone-300 bg-white px-3.5 py-2.5 text-sm outline-none focus:border-brand"
      />
    </label>
  );
}
