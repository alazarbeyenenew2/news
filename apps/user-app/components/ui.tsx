"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { mediaUrl } from "@medicine-finder/shared";

export function Spinner({ label }: { label?: string }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 py-16 text-stone-500">
      <div className="h-8 w-8 animate-spin rounded-full border-4 border-brand-light border-t-brand" />
      {label && <p className="text-sm">{label}</p>}
    </div>
  );
}

export function Header({
  title,
  subtitle,
  back,
  right,
}: {
  title: string;
  subtitle?: string;
  back?: boolean;
  right?: React.ReactNode;
}) {
  const router = useRouter();
  return (
    <header className="sticky top-0 z-20 flex items-center gap-3 border-b border-stone-200/70 bg-cream/90 px-4 py-3 backdrop-blur">
      {back && (
        <button
          onClick={() => router.back()}
          className="-ml-1 rounded-full p-1.5 text-stone-600 hover:bg-stone-200/60"
          aria-label="Back"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M15 18l-6-6 6-6" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        </button>
      )}
      <div className="min-w-0 flex-1">
        <h1 className="truncate font-serif text-lg font-semibold text-ink">{title}</h1>
        {subtitle && <p className="truncate text-xs text-stone-500">{subtitle}</p>}
      </div>
      {right}
    </header>
  );
}

export function Stars({ rating, count }: { rating: number; count?: number }) {
  const full = Math.round(rating);
  return (
    <span className="inline-flex items-center gap-1 text-xs text-stone-600">
      <span className="text-gold">
        {"★".repeat(full)}
        <span className="text-stone-300">{"★".repeat(5 - full)}</span>
      </span>
      {rating > 0 && <span className="font-medium">{rating.toFixed(1)}</span>}
      {count !== undefined && count > 0 && <span className="text-stone-400">({count})</span>}
    </span>
  );
}

const badgeTones: Record<string, string> = {
  rented: "bg-stone-800/80 text-white",
  reserved: "bg-amber-500/90 text-white",
  cleaning: "bg-sky-500/90 text-white",
};

export function StatusBadge({ tone, label }: { tone: string; label: string }) {
  return (
    <span className={`rounded-full px-2 py-0.5 text-[11px] font-semibold ${badgeTones[tone] || "bg-stone-700 text-white"}`}>
      {label}
    </span>
  );
}

export function Chip({
  active,
  onClick,
  children,
}: {
  active?: boolean;
  onClick?: () => void;
  children: React.ReactNode;
}) {
  return (
    <button
      onClick={onClick}
      className={`whitespace-nowrap rounded-full border px-3.5 py-1.5 text-sm font-medium transition ${
        active
          ? "border-brand bg-brand text-white"
          : "border-stone-300 bg-white text-stone-700 hover:border-brand/40"
      }`}
    >
      {children}
    </button>
  );
}

export function Button({
  children,
  onClick,
  variant = "primary",
  full,
  type = "button",
  disabled,
}: {
  children: React.ReactNode;
  onClick?: () => void;
  variant?: "primary" | "outline" | "ghost";
  full?: boolean;
  type?: "button" | "submit";
  disabled?: boolean;
}) {
  const base =
    "inline-flex items-center justify-center gap-2 rounded-xl px-4 py-3 text-sm font-semibold transition disabled:opacity-50";
  const styles = {
    primary: "bg-brand text-white hover:bg-brand-dark",
    outline: "border border-stone-300 bg-white text-ink hover:border-brand/50",
    ghost: "text-brand hover:bg-brand-light",
  }[variant];
  return (
    <button type={type} onClick={onClick} disabled={disabled} className={`${base} ${styles} ${full ? "w-full" : ""}`}>
      {children}
    </button>
  );
}

// Image that fades in and falls back to a tasteful gradient with the item's
// initial if the photo fails to load (e.g. offline).
export function Img({
  src,
  alt,
  className,
}: {
  src?: string;
  alt: string;
  className?: string;
}) {
  const [failed, setFailed] = useState(false);
  const [loaded, setLoaded] = useState(false);
  if (!src || failed) {
    return (
      <div className={`flex items-center justify-center bg-gradient-to-br from-brand-light to-stone-200 ${className || ""}`}>
        <span className="font-serif text-3xl text-brand/50">{alt.slice(0, 1).toUpperCase()}</span>
      </div>
    );
  }
  return (
    <div className={`relative overflow-hidden ${className || ""}`}>
      {!loaded && <div className="shimmer absolute inset-0" />}
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={mediaUrl(src)}
        alt={alt}
        loading="lazy"
        onLoad={() => setLoaded(true)}
        onError={() => setFailed(true)}
        className={`h-full w-full object-cover transition-opacity duration-300 ${loaded ? "opacity-100" : "opacity-0"}`}
      />
    </div>
  );
}

export function HeartButton({
  active,
  onClick,
  size = 20,
}: {
  active: boolean;
  onClick: () => void;
  size?: number;
}) {
  return (
    <button
      onClick={(e) => {
        e.preventDefault();
        e.stopPropagation();
        onClick();
      }}
      aria-label={active ? "Remove from wishlist" : "Add to wishlist"}
      className="grid place-items-center rounded-full bg-white/85 p-1.5 shadow-sm backdrop-blur transition active:scale-90"
    >
      <svg
        width={size}
        height={size}
        viewBox="0 0 24 24"
        fill={active ? "#b23a66" : "none"}
        stroke={active ? "#b23a66" : "#57534e"}
        strokeWidth="2"
      >
        <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.6l-1-1a5.5 5.5 0 0 0-7.8 7.8l1 1L12 21l7.8-7.6 1-1a5.5 5.5 0 0 0 0-7.8z" />
      </svg>
    </button>
  );
}
