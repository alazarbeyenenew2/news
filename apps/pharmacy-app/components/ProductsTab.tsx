"use client";

import { useEffect, useState } from "react";
import {
  Product,
  Medicine,
  medicineLabel,
  formatPrice,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { Button, Card, Spinner } from "@/components/ui";
import { MedicineSearch } from "@/components/MedicineSearch";

export function ProductsTab() {
  const { api } = useApp();
  const [products, setProducts] = useState<Product[] | null>(null);
  const [picked, setPicked] = useState<Medicine | null>(null);
  const [customName, setCustomName] = useState("");
  const [price, setPrice] = useState("");
  const [photo, setPhoto] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    try {
      setProducts(await api.get<Product[]>("/api/pharmacy/products"));
    } catch (e) {
      setError(e instanceof Error ? e.message : "Load failed");
    }
  }
  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function add() {
    if (!picked && !customName.trim()) {
      setError("Pick a medicine or type a name.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await api.post("/api/pharmacy/products", {
        medicine_id: picked?.id ?? null,
        custom_name: picked ? "" : customName.trim(),
        price: price ? Number(price) : null,
        photo_url: photo || "",
      });
      setPicked(null);
      setCustomName("");
      setPrice("");
      setPhoto("");
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not add");
    } finally {
      setBusy(false);
    }
  }

  async function toggle(p: Product) {
    await api.patch(`/api/pharmacy/products/${p.id}/active`, { active: !p.is_active });
    await load();
  }
  async function remove(p: Product) {
    await api.del(`/api/pharmacy/products/${p.id}`);
    await load();
  }
  async function updatePrice(p: Product, value: string) {
    await api.put(`/api/pharmacy/products/${p.id}`, {
      medicine_id: p.medicine_id ?? null,
      custom_name: p.custom_name ?? "",
      price: value ? Number(value) : null,
      photo_url: p.photo_url ?? "",
    });
    await load();
  }

  return (
    <div className="space-y-4">
      <Card>
        <p className="mb-2 text-sm font-semibold text-slate-700">Add a product</p>
        {picked ? (
          <div className="mb-2 flex items-center justify-between rounded-lg bg-brand-light/40 px-3 py-2">
            <span className="text-sm font-medium">{medicineLabel(picked)}</span>
            <button
              className="text-xs text-slate-500"
              onClick={() => setPicked(null)}
            >
              change
            </button>
          </div>
        ) : (
          <>
            <MedicineSearch onPick={setPicked} />
            <input
              value={customName}
              onChange={(e) => setCustomName(e.target.value)}
              placeholder="…or type a name not in the catalog"
              className="mt-2 w-full rounded-xl border border-slate-200 px-3 py-2 text-sm outline-none focus:border-brand"
            />
          </>
        )}
        <div className="mt-2 flex gap-2">
          <input
            value={price}
            onChange={(e) => setPrice(e.target.value)}
            inputMode="decimal"
            placeholder="Price (ETB)"
            className="w-32 rounded-xl border border-slate-200 px-3 py-2 text-sm outline-none focus:border-brand"
          />
          <input
            value={photo}
            onChange={(e) => setPhoto(e.target.value)}
            placeholder="Photo URL (optional)"
            className="flex-1 rounded-xl border border-slate-200 px-3 py-2 text-sm outline-none focus:border-brand"
          />
        </div>
        {error && <p className="mt-2 text-sm text-red-600">{error}</p>}
        <Button onClick={add} disabled={busy} className="mt-3 w-full">
          {busy ? "Adding…" : "Add product"}
        </Button>
      </Card>

      {!products ? (
        <Spinner />
      ) : products.length === 0 ? (
        <p className="py-6 text-center text-sm text-slate-400">
          No products yet. Add your first above.
        </p>
      ) : (
        <ul className="space-y-2">
          {products.map((p) => (
            <li key={p.id}>
              <Card>
                <div className="flex items-start justify-between gap-2">
                  <div className="flex-1">
                    <p className="font-medium text-slate-900">
                      {medicineLabel(p.medicine, p.custom_name)}
                    </p>
                    <div className="mt-1 flex items-center gap-2">
                      <span className="text-sm text-slate-500">
                        {formatPrice(p.price, p.currency)}
                      </span>
                      {p.auto_hidden && (
                        <span className="rounded bg-amber-100 px-1.5 py-0.5 text-xs text-amber-700">
                          auto-hidden
                        </span>
                      )}
                    </div>
                  </div>
                  <label className="flex cursor-pointer items-center gap-2">
                    <span className="text-xs text-slate-500">
                      {p.is_active ? "In stock" : "Hidden"}
                    </span>
                    <input
                      type="checkbox"
                      checked={p.is_active}
                      onChange={() => toggle(p)}
                      className="h-5 w-9 cursor-pointer appearance-none rounded-full bg-slate-300 transition checked:bg-brand relative before:absolute before:top-0.5 before:left-0.5 before:h-4 before:w-4 before:rounded-full before:bg-white before:transition checked:before:translate-x-4"
                    />
                  </label>
                </div>
                <div className="mt-2 flex items-center gap-2">
                  <input
                    defaultValue={p.price ?? ""}
                    inputMode="decimal"
                    onBlur={(e) =>
                      e.target.value !== String(p.price ?? "") &&
                      updatePrice(p, e.target.value)
                    }
                    className="w-28 rounded-lg border border-slate-200 px-2 py-1 text-sm"
                    placeholder="Update price"
                  />
                  <Button variant="ghost" onClick={() => remove(p)}>
                    Delete
                  </Button>
                </div>
              </Card>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
