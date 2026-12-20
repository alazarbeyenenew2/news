"use client";

import { useEffect, useState } from "react";
import { type Category } from "@medicine-finder/shared";
import { useRenter } from "@/lib/renter-provider";
import { Button } from "@/components/ui";
import { PhotoUploader } from "@/components/owner/PhotoUploader";

export function NewItemSheet({ onClose, onCreated }: { onClose: () => void; onCreated: () => void }) {
  const { api } = useRenter();
  const [categories, setCategories] = useState<Category[]>([]);
  const [f, setF] = useState({
    name: "",
    category_id: "",
    occasion: "",
    color: "",
    fabric: "",
    condition: "Excellent",
    size: "",
    price_per_day: "",
    deposit: "",
    chest: "",
    waist: "",
    length: "",
  });
  const [photos, setPhotos] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    api.get<{ categories: Category[] }>("/api/categories").then((d) => setCategories(d.categories)).catch(() => {});
  }, [api]);

  const set = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
    setF({ ...f, [k]: e.target.value });

  const num = (v: string) => (v.trim() === "" ? 0 : Number(v));

  const submit = async () => {
    if (!f.name.trim()) {
      setErr("Item name is required");
      return;
    }
    setSaving(true);
    setErr(null);
    try {
      await api.post("/api/renter/items", {
        name: f.name.trim(),
        category_id: f.category_id || undefined,
        occasion: f.occasion.trim(),
        color: f.color.trim(),
        fabric: f.fabric.trim(),
        condition: f.condition,
        size: f.size.trim(),
        price_per_day: num(f.price_per_day),
        deposit: num(f.deposit),
        chest: num(f.chest),
        waist: num(f.waist),
        length: num(f.length),
        photos,
      });
      onCreated();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Could not post item");
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 mx-auto flex max-w-md flex-col justify-end bg-black/40" onClick={onClose}>
      <div className="max-h-[90vh] overflow-y-auto rounded-t-3xl bg-white p-5" onClick={(e) => e.stopPropagation()}>
        <div className="mx-auto mb-4 h-1 w-10 rounded-full bg-stone-300" />
        <h2 className="mb-4 font-serif text-lg font-semibold text-ink">Post a new item</h2>

        <div className="space-y-3">
          <Inp label="Name *" value={f.name} onChange={set("name")} placeholder="e.g. Royal Habesha Kemis" />
          <label className="block">
            <span className="mb-1 block text-sm font-medium text-stone-600">Category</span>
            <select value={f.category_id} onChange={set("category_id")} className="w-full rounded-xl border border-stone-300 bg-white px-3 py-2.5 text-sm">
              <option value="">Select…</option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>{c.name}</option>
              ))}
            </select>
          </label>
          <div className="grid grid-cols-2 gap-3">
            <Inp label="Occasion" value={f.occasion} onChange={set("occasion")} placeholder="Wedding" />
            <Inp label="Size" value={f.size} onChange={set("size")} placeholder="M" />
            <Inp label="Color" value={f.color} onChange={set("color")} placeholder="Ivory" />
            <Inp label="Fabric" value={f.fabric} onChange={set("fabric")} placeholder="Silk" />
            <Inp label="Price/day (ETB)" value={f.price_per_day} onChange={set("price_per_day")} type="number" />
            <Inp label="Deposit (ETB)" value={f.deposit} onChange={set("deposit")} type="number" />
          </div>
          <div className="grid grid-cols-3 gap-3">
            <Inp label="Chest (cm)" value={f.chest} onChange={set("chest")} type="number" />
            <Inp label="Waist (cm)" value={f.waist} onChange={set("waist")} type="number" />
            <Inp label="Length (cm)" value={f.length} onChange={set("length")} type="number" />
          </div>
          <PhotoUploader
            value={photos}
            onChange={setPhotos}
            max={8}
            label="Photos"
            hint="Upload up to 8 JP/PNG images — the first is the cover. Photos can't be changed after posting."
          />

          {err && <p className="text-sm text-red-600">{err}</p>}
          <Button full onClick={submit} disabled={saving}>
            {saving ? "Posting…" : "Post item"}
          </Button>
        </div>
      </div>
    </div>
  );
}

function Inp({
  label,
  value,
  onChange,
  placeholder,
  type = "text",
}: {
  label: string;
  value: string;
  onChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  placeholder?: string;
  type?: string;
}) {
  return (
    <label className="block">
      <span className="mb-1 block text-sm font-medium text-stone-600">{label}</span>
      <input
        type={type}
        value={value}
        onChange={onChange}
        placeholder={placeholder}
        className="w-full rounded-xl border border-stone-300 bg-white px-3 py-2.5 text-sm outline-none focus:border-brand"
      />
    </label>
  );
}
