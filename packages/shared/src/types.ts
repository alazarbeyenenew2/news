// Shared API types, mirroring the Go backend's JSON shapes.

export interface Medicine {
  id: string;
  generic_name: string;
  generic_name_am?: string;
  brand_name?: string;
  brand_name_am?: string;
  form?: string;
  strength?: string;
}

export interface DayHours {
  open: string;
  close: string;
}
export type OpeningHours = Partial<Record<Weekday, DayHours>>;
export type Weekday = "mon" | "tue" | "wed" | "thu" | "fri" | "sat" | "sun";

export type PharmacyStatus = "pending" | "approved" | "rejected" | "suspended";

export interface Subscription {
  id: string;
  pharmacy_id: string;
  status: "trial" | "active" | "past_due" | "expired" | "canceled";
  trial_ends_at?: string;
  current_period_end?: string;
  grace_until?: string;
}

export interface Pharmacy {
  id: string;
  owner_telegram_id: number;
  name: string;
  owner_name?: string;
  phone?: string;
  license_number?: string;
  license_photo_url?: string;
  storefront_photo_url?: string;
  lat?: number;
  lng?: number;
  address?: string;
  opening_hours?: OpeningHours;
  status: PharmacyStatus;
  rejection_reason?: string;
  is_listed: boolean;
  flagged: boolean;
  created_at: string;
  subscription?: Subscription;
}

export interface Product {
  id: string;
  pharmacy_id: string;
  medicine_id?: string;
  medicine?: Medicine;
  custom_name?: string;
  price?: number;
  currency: string;
  photo_url?: string;
  is_active: boolean;
  auto_hidden: boolean;
  updated_at: string;
}

export interface SearchResult {
  product: Product;
  pharmacy: Pharmacy;
  distance_m: number;
  is_open: boolean;
}

export interface SearchResponse {
  results: SearchResult[];
  radius_m: number; // radius the auto-expanding search settled on (metres)
  count: number;
  maxed_out: boolean; // reached the Ethiopia-wide cap with < min results
}

export interface NearbyPharmacy {
  pharmacy: Pharmacy;
  distance_m: number;
  is_open: boolean;
  product_count: number;
}

export interface NearbyPharmaciesResponse {
  pharmacies: NearbyPharmacy[];
  count: number;
}

export interface Payment {
  id: string;
  pharmacy_id: string;
  provider: string;
  provider_ref?: string;
  amount: number;
  currency: string;
  status: "pending" | "success" | "failed";
  period_start?: string;
  period_end?: string;
  receipt_url?: string;
  paid_at?: string;
  created_at: string;
}

export interface Overview {
  pharmacies_total: number;
  pharmacies_approved: number;
  pharmacies_listed: number;
  pharmacies_pending: number;
  paying_pharmacies: number;
  trial_pharmacies: number;
  revenue_total: number;
  revenue_30d: number;
  searches_30d: number;
  products_active: number;
}

export interface QueryCount {
  query: string;
  count: number;
}

export interface ReportSummary {
  product_id: string;
  product_name: string;
  pharmacy_id: string;
  pharmacy_name: string;
  status: string;
  report_count: number;
  opened_at: string;
}

export interface Admin {
  id: string;
  email: string;
  name?: string;
}

export function medicineLabel(m?: Medicine, fallback?: string): string {
  if (!m) return fallback || "Unknown";
  const brand = m.brand_name ? ` (${m.brand_name})` : "";
  const strength = m.strength ? ` ${m.strength}` : "";
  return `${m.generic_name}${strength}${brand}`;
}
