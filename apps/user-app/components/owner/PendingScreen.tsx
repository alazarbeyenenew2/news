"use client";

import Link from "next/link";
import { useRenter } from "@/lib/renter-provider";
import { Header, Button } from "@/components/ui";

export function PendingScreen() {
  const { shop, reload } = useRenter();
  return (
    <div>
      <Header title="Shop owner" back />
      <div className="flex flex-col items-center px-6 py-16 text-center">
        <div className="grid h-20 w-20 place-items-center rounded-full bg-amber-100 text-4xl">⏳</div>
        <h2 className="mt-5 font-serif text-xl font-semibold text-ink">Awaiting approval</h2>
        <p className="mt-2 max-w-xs text-sm text-stone-500">
          <span className="font-medium text-ink">{shop?.name}</span> has been submitted. An admin will
          review it shortly. You&apos;ll be able to post items once it&apos;s approved.
        </p>
        {shop?.status === "rejected" && (
          <p className="mt-3 rounded-xl bg-red-50 px-3 py-2 text-sm text-red-600">
            Your application was not approved. Please contact support.
          </p>
        )}
        <div className="mt-6 flex gap-3">
          <Button variant="outline" onClick={() => reload()}>Refresh status</Button>
          <Link href="/">
            <Button variant="ghost">Back to shopping</Button>
          </Link>
        </div>
      </div>
    </div>
  );
}
