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

// ===================================================================
// Clothing Rental Platform
// ===================================================================

export interface Category {
  id: string;
  name: string;
  name_am?: string;
  slug: string;
  icon?: string;
  sort: number;
}

export type ShopStatus = "pending" | "approved" | "rejected" | "suspended";

export interface Shop {
  id: string;
  owner_telegram_id: number;
  name: string;
  owner_name?: string;
  phone?: string;
  lat?: number;
  lng?: number;
  address?: string;
  logo_url?: string;
  banner_url?: string;
  rating: number;
  rating_count: number;
  status: ShopStatus;
  verified: boolean;
  photos?: string[];
  created_at: string;
}

export interface Measurements {
  chest?: number;
  waist?: number;
  hips?: number;
  length?: number;
}

export type ItemStatus =
  | "available"
  | "reserved"
  | "rented"
  | "cleaning"
  | "repair"
  | "hidden";

export interface Item {
  id: string;
  shop_id: string;
  category_id?: string;
  name: string;
  name_am?: string;
  description?: string;
  occasion?: string;
  color?: string;
  fabric?: string;
  condition?: string;
  size?: string;
  measurements?: Measurements;
  price_per_day?: number;
  deposit?: number;
  currency: string;
  status: ItemStatus;
  rating: number;
  rating_count: number;
  featured: boolean;
  edit_count: number;
  photos?: string[];
  shop?: Shop;
  category?: Category;
  wishlisted?: boolean;
  created_at: string;
}

// MAX_ITEM_EDITS mirrors the backend: an item may be edited this many times
// before the owner must delete it and post again.
export const MAX_ITEM_EDITS = 3;

export type BookingStatus =
  | "pending"
  | "confirmed"
  | "picked_up"
  | "returned"
  | "cancelled";

export interface Booking {
  id: string;
  item_id: string;
  shop_id: string;
  start_date: string;
  end_date: string;
  days: number;
  rental_fee?: number;
  deposit?: number;
  service_fee?: number;
  total?: number;
  status: BookingStatus;
  created_at: string;
  item_name?: string;
  item_photo?: string;
  currency?: string;
  shop_name?: string;
  customer_name?: string;
  customer_handle?: string;
}

export interface Review {
  id: string;
  item_id?: string;
  author_name?: string;
  rating: number;
  comment?: string;
  created_at: string;
}

export interface NearbyShop {
  shop: Shop;
  distance_m: number;
  item_count: number;
}

export interface HomeFeed {
  categories: Category[];
  trending: Item[];
  new_arrivals: Item[];
  featured: Item[];
  nearby_shops: NearbyShop[];
}

export function priceLabel(amount?: number, currency = "ETB"): string {
  if (amount === undefined || amount === null) return "—";
  return `${currency} ${Math.round(amount).toLocaleString()}`;
}

export function distanceLabel(m: number): string {
  if (m < 950) return `${Math.round(m / 10) * 10} m`;
  return `${(m / 1000).toFixed(m < 9500 ? 1 : 0)} km`;
}

// Customer-visible status badges for an item.
export function itemBadge(status: ItemStatus): { label: string; tone: string } | null {
  switch (status) {
    case "rented":
      return { label: "Rented", tone: "rented" };
    case "reserved":
      return { label: "Reserved", tone: "reserved" };
    case "cleaning":
      return { label: "Cleaning", tone: "cleaning" };
    default:
      return null;
  }
}
