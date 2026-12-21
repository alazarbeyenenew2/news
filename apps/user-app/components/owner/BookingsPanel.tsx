"use client";

import { useCallback, useEffect, useState } from "react";
import { type Booking, priceLabel, bookingStatusLabel, formatDateRange } from "@medicine-finder/shared";
import { useRenter } from "@/lib/renter-provider";
import { Img, Spinner } from "@/components/ui";

const TONE: Record<string, string> = {
  pending: "bg-amber-100 text-amber-700",
  confirmed: "bg-green-100 text-green-700",
  picked_up: "bg-sky-100 text-sky-700",
  returned: "bg-stone-200 text-stone-600",
  cancelled: "bg-red-100 text-red-600",
};

// The action buttons offered for each booking status.
const ACTIONS: Record<string, { action: string; label: string; danger?: boolean }[]> = {
  pending: [
    { action: "confirm", label: "Confirm" },
    { action: "decline", label: "Decline", danger: true },
  ],
  confirmed: [{ action: "pickup", label: "Mark picked up" }],
  picked_up: [{ action: "return", label: "Mark returned" }],
};

export function BookingsPanel() {
  const { api } = useRenter();
  const [bookings, setBookings] = useState<Booking[] | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  const load = useCallback(() => {
    api.get<{ bookings: Booking[] }>("/api/renter/bookings").then((d) => setBookings(d.bookings)).catch(() => setBookings([]));
  }, [api]);

  useEffect(() => {
    load();
  }, [load]);

  const act = async (id: string, action: string) => {
    setBusy(id + action);
    try {
      await api.post(`/api/renter/bookings/${id}/${action}`);
      load();
    } catch (e) {
      alert(e instanceof Error ? e.message : "Action failed");
    } finally {
      setBusy(null);
    }
  };

  if (!bookings) return <Spinner />;
  if (bookings.length === 0) {
    return <p className="py-10 text-center text-sm text-stone-500">No bookings yet.</p>;
  }

  return (
    <div className="space-y-3">
      {bookings.map((b) => (
        <div key={b.id} className="rounded-2xl border border-stone-200 bg-white p-3">
          <div className="flex gap-3">
            <Img src={b.item_photo} alt={b.item_name || "item"} className="h-20 w-16 shrink-0 rounded-lg" />
            <div className="min-w-0 flex-1">
              <div className="flex items-start justify-between gap-2">
                <p className="clamp-1 text-sm font-semibold text-ink">{b.item_name}</p>
                <span className={`shrink-0 rounded-full px-2 py-0.5 text-[11px] font-semibold ${TONE[b.status] || "bg-stone-100 text-stone-600"}`}>
                  {bookingStatusLabel(b.status)}
                </span>
              </div>
              <p className="text-xs text-stone-500">
                {b.customer_name?.trim() || (b.customer_handle ? "@" + b.customer_handle : "Customer")}
              </p>
              <p className="mt-1 text-xs text-stone-600">
                {formatDateRange(b.start_date, b.end_date)} · {b.days} day{b.days === 1 ? "" : "s"}
              </p>
              <p className="text-sm font-semibold text-brand">
                {priceLabel(b.total, b.currency)} <span className="text-xs font-normal text-stone-400">total</span>
              </p>
            </div>
          </div>
          {ACTIONS[b.status] && (
            <div className="mt-2.5 flex gap-2 border-t border-stone-100 pt-2.5">
              {ACTIONS[b.status].map((a) => (
                <button
                  key={a.action}
                  onClick={() => act(b.id, a.action)}
                  disabled={busy === b.id + a.action}
                  className={`flex-1 rounded-lg py-2 text-xs font-semibold disabled:opacity-50 ${
                    a.danger ? "border border-stone-300 text-red-500" : "bg-brand text-white"
                  }`}
                >
                  {a.label}
                </button>
              ))}
            </div>
          )}
        </div>
      ))}
    </div>
  );
}
