"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { type Booking, priceLabel, bookingStatusLabel, formatDateRange } from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { Header, Img, Spinner } from "@/components/ui";

const TONE: Record<string, string> = {
  pending: "bg-amber-100 text-amber-700",
  confirmed: "bg-green-100 text-green-700",
  picked_up: "bg-sky-100 text-sky-700",
  returned: "bg-stone-200 text-stone-600",
  cancelled: "bg-red-100 text-red-600",
};

export default function BookingsPage() {
  const { api, ready } = useApp();
  const [bookings, setBookings] = useState<Booking[] | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  const load = useCallback(() => {
    api.get<{ bookings: Booking[] }>("/api/bookings").then((d) => setBookings(d.bookings)).catch(() => setBookings([]));
  }, [api]);

  useEffect(() => {
    if (ready) load();
  }, [ready, load]);

  const cancel = async (id: string) => {
    setBusy(id);
    try {
      await api.post(`/api/bookings/${id}/cancel`);
      load();
    } catch (e) {
      alert(e instanceof Error ? e.message : "Could not cancel");
    } finally {
      setBusy(null);
    }
  };

  return (
    <div className="pb-24">
      <Header title="My rentals" />
      {!bookings ? (
        <Spinner label="Loading…" />
      ) : bookings.length === 0 ? (
        <div className="px-6 py-16 text-center">
          <p className="text-sm text-stone-500">You haven&apos;t booked anything yet.</p>
          <Link href="/catalog" className="mt-3 inline-block rounded-xl bg-brand px-5 py-2.5 text-sm font-semibold text-white">
            Browse items
          </Link>
        </div>
      ) : (
        <div className="space-y-3 px-4 pt-4">
          {bookings.map((b) => (
            <div key={b.id} className="flex gap-3 rounded-2xl border border-stone-200 bg-white p-3">
              <Link href={`/item/${b.item_id}`}>
                <Img src={b.item_photo} alt={b.item_name || "item"} className="h-24 w-20 shrink-0 rounded-xl" />
              </Link>
              <div className="min-w-0 flex-1">
                <div className="flex items-start justify-between gap-2">
                  <p className="clamp-1 text-sm font-semibold text-ink">{b.item_name}</p>
                  <span className={`shrink-0 rounded-full px-2 py-0.5 text-[11px] font-semibold ${TONE[b.status] || "bg-stone-100 text-stone-600"}`}>
                    {bookingStatusLabel(b.status)}
                  </span>
                </div>
                {b.shop_name && <p className="text-xs text-stone-400">{b.shop_name}</p>}
                <p className="mt-1 text-xs text-stone-600">
                  {formatDateRange(b.start_date, b.end_date)} · {b.days} day{b.days === 1 ? "" : "s"}
                </p>
                <p className="mt-0.5 text-sm font-semibold text-brand">
                  {priceLabel(b.total, b.currency)}{" "}
                  <span className="text-xs font-normal text-stone-400">total at pickup</span>
                </p>
                {(b.status === "pending" || b.status === "confirmed") && (
                  <button
                    onClick={() => cancel(b.id)}
                    disabled={busy === b.id}
                    className="mt-1.5 text-xs font-medium text-red-500 disabled:opacity-50"
                  >
                    Cancel booking
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
