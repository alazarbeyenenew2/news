"use client";

import { useRenter } from "@/lib/renter-provider";
import { Spinner } from "@/components/ui";
import { RegisterForm } from "@/components/owner/RegisterForm";
import { PendingScreen } from "@/components/owner/PendingScreen";
import { Dashboard } from "@/components/owner/Dashboard";

export default function OwnerPage() {
  const { ready, shop, error } = useRenter();

  if (!ready) return <Spinner label="Opening shop owner mode…" />;
  if (error) return <p className="p-6 text-center text-sm text-red-600">{error}</p>;
  if (!shop) return <RegisterForm />;
  if (shop.status !== "approved") return <PendingScreen />;
  return <Dashboard />;
}
