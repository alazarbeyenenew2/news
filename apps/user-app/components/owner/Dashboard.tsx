"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { type Item, priceLabel, MAX_ITEM_EDITS } from "@medicine-finder/shared";
import { useRenter } from "@/lib/renter-provider";
import { Header, Img, Spinner } from "@/components/ui";
import { NewItemSheet } from "@/components/owner/NewItemSheet";
import { EditItemSheet } from "@/components/owner/EditItemSheet";
import { BookingsPanel } from "@/components/owner/BookingsPanel";

const STATUSES = ["available", "reserved", "rented", "cleaning", "repair", "hidden"];

export function Dashboard() {
  const { api, shop } = useRenter();
  const [items, setItems] = useState<Item[] | null>(null);
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<Item | null>(null);
  const [tab, setTab] = useState<"items" | "bookings">("items");

  const load = useCallback(() => {
    api.get<{ items: Item[] }>("/api/renter/items").then((d) => setItems(d.items)).catch(() => setItems([]));
  }, [api]);

  useEffect(() => {
    load();
  }, [load]);

  const setStatus = async (id: string, status: string) => {
    setItems((prev) => prev?.map((it) => (it.id === id ? { ...it, status: status as Item["status"] } : it)) ?? null);
    try {
      await api.patch(`/api/renter/items/${id}/status`, { status });
    } catch {
      load();
    }
  };

  const remove = async (id: string) => {
    try {
      await api.del(`/api/renter/items/${id}`);
      setItems((prev) => prev?.filter((it) => it.id !== id) ?? null);
    } catch (e) {
      alert(e instanceof Error ? e.message : "Could not delete (it may have active bookings).");
    }
  };

  const available = items?.filter((i) => i.status === "available").length ?? 0;
  const rented = items?.filter((i) => i.status === "rented").length ?? 0;

  return (
    <div>
      <Header
        title={shop?.name || "My shop"}
        subtitle={shop?.verified ? "Verified · Approved" : "Approved"}
        right={
          <Link href="/" className="text-xs font-medium text-brand">
            Shop view
          </Link>
        }
      />

      <div className="grid grid-cols-3 gap-2 px-4 pt-4">
        <Stat label="Items" value={String(items?.length ?? "—")} />
        <Stat label="Available" value={String(available)} />
        <Stat label="Rented" value={String(rented)} />
      </div>

      <div className="mt-4 flex gap-2 border-b border-stone-200 px-4">
        {(["items", "bookings"] as const).map((t) => (
          <button
            key={t}
            onClick={() => setTab(t)}
            className={`-mb-px border-b-2 px-2 pb-2 text-sm font-semibold capitalize ${
              tab === t ? "border-brand text-brand" : "border-transparent text-stone-400"
            }`}
          >
            {t}
          </button>
        ))}
      </div>

      {tab === "bookings" ? (
        <div className="px-4 py-4">
          <BookingsPanel />
        </div>
      ) : (
        <>
          <div className="px-4 pt-4">
            <button
              onClick={() => setAdding(true)}
              className="flex w-full items-center justify-center gap-2 rounded-xl bg-brand py-3 text-sm font-semibold text-white"
            >
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round">
                <path d="M12 5v14M5 12h14" />
              </svg>
              Post a new item
            </button>
          </div>

          <div className="px-4 py-4">
            {!items ? (
          <Spinner />
        ) : items.length === 0 ? (
          <p className="py-10 text-center text-sm text-stone-500">No items yet. Post your first one above.</p>
        ) : (
          <div className="space-y-3">
            {items.map((it) => (
              <div key={it.id} className="flex gap-3 rounded-2xl border border-stone-200 bg-white p-2.5">
                <Img src={it.photos?.[0]} alt={it.name} className="h-20 w-16 shrink-0 rounded-lg" />
                <div className="min-w-0 flex-1">
                  <p className="clamp-1 text-sm font-medium text-ink">{it.name}</p>
                  <p className="text-sm font-semibold text-brand">{priceLabel(it.price_per_day, it.currency)}<span className="text-xs font-normal text-stone-400">/day</span></p>
                  <div className="mt-1.5 flex items-center gap-2">
                    <select
                      value={it.status}
                      onChange={(e) => setStatus(it.id, e.target.value)}
                      className="rounded-lg border border-stone-300 bg-white px-2 py-1 text-xs capitalize text-stone-700"
                    >
                      {STATUSES.map((s) => (
                        <option key={s} value={s}>{s}</option>
                      ))}
                    </select>
                    {it.edit_count < MAX_ITEM_EDITS ? (
                      <button onClick={() => setEditing(it)} className="text-xs font-medium text-brand">
                        Edit
                      </button>
                    ) : (
                      <span className="text-[11px] text-stone-400">Edited {MAX_ITEM_EDITS}×</span>
                    )}
                    <button onClick={() => remove(it.id)} className="text-xs font-medium text-red-500">
                      Delete
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
          </div>
        </>
      )}

      {adding && (
        <NewItemSheet
          onClose={() => setAdding(false)}
          onCreated={() => {
            setAdding(false);
            load();
          }}
        />
      )}

      {editing && (
        <EditItemSheet
          item={editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            load();
          }}
        />
      )}
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl border border-stone-200 bg-white p-3 text-center">
      <p className="font-serif text-xl font-bold text-ink">{value}</p>
      <p className="text-[11px] text-stone-500">{label}</p>
    </div>
  );
}
