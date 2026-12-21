"use client";

import { useCallback, useEffect, useState } from "react";
import { type Item, type Shop, mediaUrl, priceLabel } from "@medicine-finder/shared";
import { useAdmin } from "@/lib/provider";
import { Badge, Button, Spinner } from "@/components/ui";

const FILTERS = ["pending", "approved", "rejected", ""] as const;
const FILTER_LABEL: Record<string, string> = {
  pending: "Pending",
  approved: "Approved",
  rejected: "Rejected",
  "": "All",
};

export function Shops() {
  const { api } = useAdmin();
  const [status, setStatus] = useState<string>("pending");
  const [shops, setShops] = useState<Shop[] | null>(null);
  const [openId, setOpenId] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  const load = useCallback(() => {
    setShops(null);
    const q = status ? `?status=${status}` : "";
    api.get<{ shops: Shop[] }>(`/api/admin/shops${q}`).then((d) => setShops(d.shops)).catch(() => setShops([]));
  }, [api, status]);

  useEffect(() => {
    load();
  }, [load]);

  const act = async (id: string, action: "approve" | "reject") => {
    setBusy(id + action);
    try {
      await api.post(`/api/admin/shops/${id}/${action}`);
      setOpenId(null);
      load();
    } catch (e) {
      alert(e instanceof Error ? e.message : "Action failed");
    } finally {
      setBusy(null);
    }
  };

  return (
    <div>
      <h1 className="mb-1 text-xl font-bold text-ink">Shops</h1>
      <p className="mb-4 text-sm text-slate-500">Review and approve rental shops.</p>

      <div className="mb-4 flex gap-2">
        {FILTERS.map((f) => (
          <button
            key={f || "all"}
            onClick={() => setStatus(f)}
            className={`rounded-full px-3.5 py-1.5 text-sm font-medium ${
              status === f ? "bg-brand text-white" : "border border-slate-300 bg-white text-slate-600 hover:bg-slate-50"
            }`}
          >
            {FILTER_LABEL[f]}
          </button>
        ))}
      </div>

      {!shops ? (
        <Spinner label="Loading shops…" />
      ) : shops.length === 0 ? (
        <p className="py-10 text-center text-sm text-slate-500">No {FILTER_LABEL[status].toLowerCase()} shops.</p>
      ) : (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white">
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-left text-xs uppercase tracking-wide text-slate-400">
              <tr>
                <th className="px-4 py-2.5">Shop</th>
                <th className="px-4 py-2.5">Owner</th>
                <th className="px-4 py-2.5">Status</th>
                <th className="px-4 py-2.5 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {shops.map((sh) => (
                <tr key={sh.id} className="hover:bg-slate-50">
                  <td className="px-4 py-2.5">
                    <button onClick={() => setOpenId(sh.id)} className="flex items-center gap-2 text-left font-medium text-ink hover:text-brand">
                      <Thumb url={sh.logo_url} alt={sh.name} />
                      <span>
                        {sh.name}
                        {sh.verified && <span className="ml-1 text-brand" title="Verified">✓</span>}
                        {sh.address && <span className="block text-xs font-normal text-slate-400">{sh.address}</span>}
                      </span>
                    </button>
                  </td>
                  <td className="px-4 py-2.5 text-slate-600">
                    {sh.owner_name || "—"}
                    {sh.phone && <span className="block text-xs text-slate-400">{sh.phone}</span>}
                  </td>
                  <td className="px-4 py-2.5"><Badge status={sh.status} /></td>
                  <td className="px-4 py-2.5">
                    <div className="flex justify-end gap-2">
                      {sh.status !== "approved" && (
                        <Button onClick={() => act(sh.id, "approve")} disabled={busy === sh.id + "approve"}>
                          Approve
                        </Button>
                      )}
                      {sh.status !== "rejected" && (
                        <Button variant="danger" onClick={() => act(sh.id, "reject")} disabled={busy === sh.id + "reject"}>
                          Reject
                        </Button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {openId && (
        <ShopDrawer
          id={openId}
          onClose={() => setOpenId(null)}
          onAct={act}
          busy={busy}
        />
      )}
    </div>
  );
}

function Thumb({ url, alt }: { url?: string; alt: string }) {
  if (!url) {
    return (
      <span className="grid h-8 w-8 place-items-center rounded-lg bg-brand-light text-xs font-semibold text-brand">
        {alt.slice(0, 1).toUpperCase()}
      </span>
    );
  }
  // eslint-disable-next-line @next/next/no-img-element
  return <img src={mediaUrl(url)} alt={alt} className="h-8 w-8 rounded-lg object-cover" />;
}

function ShopDrawer({
  id,
  onClose,
  onAct,
  busy,
}: {
  id: string;
  onClose: () => void;
  onAct: (id: string, action: "approve" | "reject") => void;
  busy: string | null;
}) {
  const { api } = useAdmin();
  const [data, setData] = useState<{ shop: Shop; items: Item[] } | null>(null);

  useEffect(() => {
    api.get<{ shop: Shop; items: Item[] }>(`/api/admin/shops/${id}`).then(setData).catch(() => {});
  }, [api, id]);

  return (
    <div className="fixed inset-0 z-50 flex justify-end bg-black/30" onClick={onClose}>
      <div className="h-full w-full max-w-lg overflow-y-auto bg-white p-6 shadow-xl" onClick={(e) => e.stopPropagation()}>
        {!data ? (
          <Spinner label="Loading shop…" />
        ) : (
          <>
            <div className="mb-4 flex items-start justify-between">
              <div className="flex items-center gap-3">
                <Thumb url={data.shop.logo_url} alt={data.shop.name} />
                <div>
                  <h2 className="text-lg font-bold text-ink">{data.shop.name}</h2>
                  <Badge status={data.shop.status} />
                </div>
              </div>
              <button onClick={onClose} className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100" aria-label="Close">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
                  <path d="M6 6l12 12M18 6L6 18" />
                </svg>
              </button>
            </div>

            <dl className="mb-4 space-y-1 text-sm">
              <Row k="Owner" v={data.shop.owner_name} />
              <Row k="Phone" v={data.shop.phone} />
              <Row k="Address" v={data.shop.address} />
              <Row k="Location" v={data.shop.lat != null ? `${data.shop.lat.toFixed(4)}, ${data.shop.lng?.toFixed(4)}` : undefined} />
            </dl>

            {data.shop.photos && data.shop.photos.length > 0 && (
              <div className="mb-4">
                <p className="mb-1.5 text-xs font-semibold uppercase tracking-wide text-slate-400">Shop photos</p>
                <div className="flex gap-2 overflow-x-auto">
                  {data.shop.photos.map((p, i) => (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img key={p + i} src={mediaUrl(p)} alt="" className="h-24 w-24 shrink-0 rounded-lg border border-slate-200 object-cover" />
                  ))}
                </div>
              </div>
            )}

            <div className="mb-4">
              <p className="mb-1.5 text-xs font-semibold uppercase tracking-wide text-slate-400">
                {data.items.length} item{data.items.length === 1 ? "" : "s"}
              </p>
              <div className="grid grid-cols-3 gap-2">
                {data.items.map((it) => (
                  <div key={it.id} className="rounded-lg border border-slate-200 p-1.5">
                    {/* eslint-disable-next-line @next/next/no-img-element */}
                    <img src={mediaUrl(it.photos?.[0])} alt={it.name} className="mb-1 h-20 w-full rounded object-cover bg-slate-100" />
                    <p className="truncate text-xs font-medium text-ink">{it.name}</p>
                    {it.price_per_day != null && (
                      <p className="text-xs text-brand">{priceLabel(it.price_per_day, it.currency)}/day</p>
                    )}
                  </div>
                ))}
                {data.items.length === 0 && <p className="col-span-3 py-4 text-center text-xs text-slate-400">No items yet.</p>}
              </div>
            </div>

            <div className="sticky bottom-0 flex gap-2 border-t border-slate-100 bg-white pt-3">
              {data.shop.status !== "approved" && (
                <Button className="flex-1 py-2.5" onClick={() => onAct(data.shop.id, "approve")} disabled={busy === data.shop.id + "approve"}>
                  Approve shop
                </Button>
              )}
              {data.shop.status !== "rejected" && (
                <Button variant="danger" className="flex-1 py-2.5" onClick={() => onAct(data.shop.id, "reject")} disabled={busy === data.shop.id + "reject"}>
                  Reject
                </Button>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  );
}

function Row({ k, v }: { k: string; v?: string }) {
  if (!v) return null;
  return (
    <div className="flex gap-2">
      <dt className="w-20 shrink-0 text-slate-400">{k}</dt>
      <dd className="text-slate-700">{v}</dd>
    </div>
  );
}
