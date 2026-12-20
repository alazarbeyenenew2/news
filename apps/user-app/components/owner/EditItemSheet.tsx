"use client";

import { useEffect, useState } from "react";
import { type Category, type Item, MAX_ITEM_EDITS } from "@medicine-finder/shared";
import { useRenter } from "@/lib/renter-provider";
import { Button } from "@/components/ui";

// EditItemSheet edits an item's details only — never its photos. The server
// allows at most MAX_ITEM_EDITS edits; after that the owner must delete and repost.
export function EditItemSheet({
  item,
  onClose,
  onSaved,
}: {
  item: Item;
  onClose: () => void;
  onSaved: () => void;
}) {
  const { api } = useRenter();
  const [categories, setCategories] = useState<Category[]>([]);
  const m = item.measurements || {};
  const [f, setF] = useState({
    name: item.name || "",
    category_id: item.category_id || "",
    occasion: item.occasion || "",
    color: item.color || "",
    fabric: item.fabric || "",
    condition: item.condition || "Excellent",
    size: item.size || "",
    price_per_day: item.price_per_day != null ? String(item.price_per_day) : "",
    deposit: item.deposit != null ? String(item.deposit) : "",
    chest: m.chest != null ? String(m.chest) : "",
    waist: m.waist != null ? String(m.waist) : "",
    length: m.length != null ? String(m.length) : "",
  });
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const left = Math.max(0, MAX_ITEM_EDITS - item.edit_count);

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
      await api.put(`/api/renter/items/${item.id}`, {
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
      });
      onSaved();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Could not save");
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 mx-auto flex max-w-md flex-col justify-end bg-black/40" onClick={onClose}>
      <div className="max-h-[90vh] overflow-y-auto rounded-t-3xl bg-white p-5" onClick={(e) => e.stopPropagation()}>
        <div className="mx-auto mb-4 h-1 w-10 rounded-full bg-stone-300" />
        <h2 className="font-serif text-lg font-semibold text-ink">Edit item</h2>
        <p className={`mb-4 mt-1 text-xs ${left <= 1 ? "text-amber-600" : "text-stone-500"}`}>
          {left} edit{left === 1 ? "" : "s"} left. After that you&apos;ll need to delete and post again. Photos can&apos;t be edited.
        </p>

        <div className="space-y-3">
          <Inp label="Name *" value={f.name} onChange={set("name")} />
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
            <Inp label="Occasion" value={f.occasion} onChange={set("occasion")} />
            <Inp label="Size" value={f.size} onChange={set("size")} />
            <Inp label="Color" value={f.color} onChange={set("color")} />
            <Inp label="Fabric" value={f.fabric} onChange={set("fabric")} />
            <Inp label="Price/day (ETB)" value={f.price_per_day} onChange={set("price_per_day")} type="number" />
            <Inp label="Deposit (ETB)" value={f.deposit} onChange={set("deposit")} type="number" />
          </div>
          <div className="grid grid-cols-3 gap-3">
            <Inp label="Chest (cm)" value={f.chest} onChange={set("chest")} type="number" />
            <Inp label="Waist (cm)" value={f.waist} onChange={set("waist")} type="number" />
            <Inp label="Length (cm)" value={f.length} onChange={set("length")} type="number" />
          </div>

          {err && <p className="text-sm text-red-600">{err}</p>}
          <Button full onClick={submit} disabled={saving}>
            {saving ? "Saving…" : "Save changes"}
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
  type = "text",
}: {
  label: string;
  value: string;
  onChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  type?: string;
}) {
  return (
    <label className="block">
      <span className="mb-1 block text-sm font-medium text-stone-600">{label}</span>
      <input
        type={type}
        value={value}
        onChange={onChange}
        className="w-full rounded-xl border border-stone-300 bg-white px-3 py-2.5 text-sm outline-none focus:border-brand"
      />
    </label>
  );
}
