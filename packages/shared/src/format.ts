import type { OpeningHours, Weekday } from "./types";

export function formatDistance(meters: number): string {
  if (meters < 1000) return `${Math.round(meters)} m`;
  return `${(meters / 1000).toFixed(1)} km`;
}

export function formatPrice(amount?: number, currency = "ETB"): string {
  if (amount == null) return "—";
  return `${currency} ${amount.toLocaleString(undefined, {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  })}`;
}

const DAY_ORDER: Weekday[] = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"];
const DAY_LABEL: Record<Weekday, string> = {
  mon: "Mon",
  tue: "Tue",
  wed: "Wed",
  thu: "Thu",
  fri: "Fri",
  sat: "Sat",
  sun: "Sun",
};

export function formatHours(oh?: OpeningHours): string {
  if (!oh) return "Hours not set";
  const parts = DAY_ORDER.filter((d) => oh[d]).map(
    (d) => `${DAY_LABEL[d]} ${oh[d]!.open}–${oh[d]!.close}`
  );
  return parts.length ? parts.join(", ") : "Hours not set";
}

export const DAYS = DAY_ORDER;
export const DAY_LABELS = DAY_LABEL;

const BOOKING_LABEL: Record<string, string> = {
  pending: "Pending",
  confirmed: "Confirmed",
  picked_up: "Picked up",
  returned: "Returned",
  cancelled: "Cancelled",
};

export function bookingStatusLabel(s: string): string {
  return BOOKING_LABEL[s] || s;
}

export function formatDateRange(start: string, end: string): string {
  const opts: Intl.DateTimeFormatOptions = { month: "short", day: "numeric" };
  const s = new Date(start + "T00:00:00").toLocaleDateString(undefined, opts);
  if (start === end) return s;
  const e = new Date(end + "T00:00:00").toLocaleDateString(undefined, opts);
  return `${s} – ${e}`;
}

export function timeAgo(iso: string): string {
  const d = new Date(iso).getTime();
  const diff = Date.now() - d;
  const mins = Math.floor(diff / 60000);
  if (mins < 1) return "just now";
  if (mins < 60) return `${mins}m ago`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return `${hrs}h ago`;
  return `${Math.floor(hrs / 24)}d ago`;
}
