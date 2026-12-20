"use client";

import { useEffect, useState } from "react";
import {
  Subscription,
  Payment,
  formatPrice,
} from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";
import { Button, Card, Spinner, StatusBadge } from "@/components/ui";

interface Checkout {
  amount: number;
  currency: string;
  checkout_url: string;
  instructions: string;
}

function fmtDate(iso?: string) {
  return iso ? new Date(iso).toLocaleDateString() : "—";
}

export function SubscriptionTab() {
  const { api } = useApp();
  const [sub, setSub] = useState<Subscription | null>(null);
  const [payments, setPayments] = useState<Payment[]>([]);
  const [checkout, setCheckout] = useState<Checkout | null>(null);
  const [loading, setLoading] = useState(true);

  async function load() {
    const [s, p] = await Promise.all([
      api.get<Subscription>("/api/pharmacy/subscription"),
      api.get<Payment[]>("/api/pharmacy/payments"),
    ]);
    setSub(s);
    setPayments(p);
    setLoading(false);
  }
  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function pay(provider: "telebirr" | "chapa") {
    const c = await api.post<Checkout>("/api/pharmacy/payments/checkout", {
      provider,
    });
    setCheckout(c);
  }

  if (loading) return <Spinner />;

  const endDate =
    sub?.status === "trial" ? sub.trial_ends_at : sub?.current_period_end;

  return (
    <div className="space-y-4">
      <Card>
        <div className="flex items-center justify-between">
          <p className="text-sm font-semibold text-slate-700">Subscription</p>
          {sub && <StatusBadge status={sub.status} />}
        </div>
        <p className="mt-2 text-sm text-slate-600">
          {sub?.status === "trial" ? "Trial ends" : "Renews / expires"}:{" "}
          <span className="font-medium">{fmtDate(endDate)}</span>
        </p>
        {sub && ["past_due", "expired"].includes(sub.status) && (
          <p className="mt-1 text-sm text-red-600">
            Your pharmacy is hidden from search until you renew.
          </p>
        )}

        <div className="mt-3 flex gap-2">
          <Button onClick={() => pay("telebirr")} className="flex-1">
            Pay with Telebirr
          </Button>
          <Button onClick={() => pay("chapa")} variant="outline" className="flex-1">
            Pay with Chapa
          </Button>
        </div>

        {checkout && (
          <div className="mt-3 rounded-lg bg-slate-50 px-3 py-2 text-sm">
            <p className="font-medium">
              Amount due: {formatPrice(checkout.amount, checkout.currency)} / month
            </p>
            {checkout.checkout_url ? (
              <a
                href={checkout.checkout_url}
                className="mt-1 inline-block text-brand-dark underline"
              >
                Continue to payment →
              </a>
            ) : (
              <p className="mt-1 text-slate-500">{checkout.instructions}</p>
            )}
          </div>
        )}
      </Card>

      <Card>
        <p className="mb-2 text-sm font-semibold text-slate-700">
          Payment history
        </p>
        {payments.length === 0 ? (
          <p className="text-sm text-slate-400">No payments yet.</p>
        ) : (
          <ul className="divide-y divide-slate-100 text-sm">
            {payments.map((p) => (
              <li key={p.id} className="flex justify-between py-2">
                <span>
                  {fmtDate(p.paid_at || p.created_at)} · {p.provider}
                </span>
                <span className="flex items-center gap-2">
                  {formatPrice(p.amount, p.currency)}
                  <StatusBadge status={p.status} />
                </span>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}
