"use client";

import { useRouter } from "next/navigation";
import { useApp } from "@/lib/provider";
import { MedicineSearch } from "@/components/MedicineSearch";
import { Spinner } from "@/components/ui";

export default function HomePage() {
  const router = useRouter();
  const { ready, error } = useApp();

  function go(opts: { medicine?: { id: string }; text: string }) {
    const params = new URLSearchParams();
    if (opts.medicine) params.set("medicine_id", opts.medicine.id);
    params.set("q", opts.text);
    router.push(`/results?${params.toString()}`);
  }

  return (
    <main className="mx-auto max-w-md px-4 pb-16 pt-10">
      <div className="mb-8 text-center">
        <div className="mx-auto mb-3 flex h-14 w-14 items-center justify-center rounded-2xl bg-brand text-2xl">
          💊
        </div>
        <h1 className="text-2xl font-bold text-slate-900">Medicine Finder</h1>
        <p className="mt-1 text-sm text-slate-500">
          Find which nearby pharmacy has your medicine — with price and
          directions.
        </p>
      </div>

      {error && (
        <div className="mb-4 rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700">
          {error}
        </div>
      )}

      {!ready && !error ? (
        <Spinner label="Starting…" />
      ) : (
        <>
          <MedicineSearch autoFocus onPick={go} />
          <p className="mt-3 text-center text-xs text-slate-400">
            Type at least 2 letters. Pick a suggestion or press Enter to search.
          </p>
        </>
      )}
    </main>
  );
}
