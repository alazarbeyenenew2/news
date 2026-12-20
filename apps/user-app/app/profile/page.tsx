"use client";

import Link from "next/link";
import { useApp } from "@/lib/provider";
import { Header, Img } from "@/components/ui";

export default function ProfilePage() {
  const { tgUser, location, wishlist } = useApp();
  const name = [tgUser?.first_name, tgUser?.last_name].filter(Boolean).join(" ") || "Guest";

  return (
    <div>
      <Header title="Profile" />
      <div className="px-4 pt-4">
        <div className="flex items-center gap-4 rounded-2xl border border-stone-200 bg-white p-4 shadow-sm">
          <Img src={tgUser?.photo_url} alt={name} className="h-16 w-16 rounded-full" />
          <div>
            <p className="font-serif text-lg font-semibold text-ink">{name}</p>
            {tgUser?.username && <p className="text-sm text-stone-500">@{tgUser.username}</p>}
          </div>
        </div>

        <div className="mt-4 grid grid-cols-2 gap-3">
          <Stat label="Saved items" value={String(wishlist.size)} />
          <Stat label="Location" value={location ? "On" : "Off"} />
        </div>

        <div className="mt-4 divide-y divide-stone-100 overflow-hidden rounded-2xl border border-stone-200 bg-white">
          <Row href="/owner" label="Switch to shop owner" icon="🏪" />
          <Row href="/wishlist" label="Saved items" icon="🤍" />
          <Row href="/catalog" label="Browse all" icon="🛍️" />
          <Row label="My rentals" icon="📦" hint="Coming soon" />
          <Row label="Language" icon="🌐" hint="English" />
        </div>

        <Link href="/owner" className="mt-6 block rounded-2xl bg-gradient-to-br from-brand to-brand-dark p-4 text-center text-white">
          <p className="font-serif text-base font-semibold">Own a rental shop?</p>
          <p className="mt-1 text-xs text-white/85">List your clothes and reach customers nearby.</p>
          <p className="mt-2 inline-block rounded-full bg-white/20 px-3 py-1 text-xs font-semibold">Become a shop owner →</p>
        </Link>
        <p className="mt-6 text-center text-[11px] text-stone-400">Qeme · Rent occasion wear</p>
      </div>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-2xl border border-stone-200 bg-white p-4 text-center">
      <p className="font-serif text-2xl font-bold text-ink">{value}</p>
      <p className="text-xs text-stone-500">{label}</p>
    </div>
  );
}

function Row({ href, label, icon, hint }: { href?: string; label: string; icon: string; hint?: string }) {
  const content = (
    <div className="flex items-center gap-3 px-4 py-3.5">
      <span className="text-lg">{icon}</span>
      <span className="flex-1 text-sm font-medium text-ink">{label}</span>
      {hint && <span className="text-xs text-stone-400">{hint}</span>}
      {href && (
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#a8a29e" strokeWidth="2">
          <path d="M9 6l6 6-6 6" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      )}
    </div>
  );
  return href ? <Link href={href}>{content}</Link> : <div>{content}</div>;
}
