"use client";

import { useEffect, useRef, useState } from "react";
import { Medicine, medicineLabel } from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";

interface Props {
  onPick: (opts: { medicine?: Medicine; text: string }) => void;
  autoFocus?: boolean;
}

export function MedicineSearch({ onPick, autoFocus }: Props) {
  const { api } = useApp();
  const [q, setQ] = useState("");
  const [results, setResults] = useState<Medicine[]>([]);
  const [open, setOpen] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>();

  useEffect(() => {
    if (q.trim().length < 2) {
      setResults([]);
      return;
    }
    clearTimeout(timer.current);
    timer.current = setTimeout(async () => {
      try {
        const meds = await api.get<Medicine[]>(
          `/api/medicines/search?q=${encodeURIComponent(q)}`
        );
        setResults(meds);
        setOpen(true);
      } catch {
        setResults([]);
      }
    }, 250);
    return () => clearTimeout(timer.current);
  }, [q, api]);

  return (
    <div className="relative">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (q.trim()) onPick({ text: q.trim() });
        }}
      >
        <input
          autoFocus={autoFocus}
          value={q}
          onChange={(e) => setQ(e.target.value)}
          onFocus={() => results.length && setOpen(true)}
          placeholder="Search medicine (Amharic or English)…"
          className="w-full rounded-xl border border-slate-200 bg-white px-4 py-3 text-base shadow-sm outline-none focus:border-brand"
        />
      </form>

      {open && results.length > 0 && (
        <ul className="absolute z-20 mt-1 max-h-72 w-full overflow-auto rounded-xl border border-slate-100 bg-white shadow-lg">
          {results.map((m) => (
            <li key={m.id}>
              <button
                className="flex w-full flex-col items-start gap-0.5 px-4 py-2.5 text-left hover:bg-slate-50"
                onClick={() => {
                  setOpen(false);
                  setQ(medicineLabel(m));
                  onPick({ medicine: m, text: m.generic_name });
                }}
              >
                <span className="font-medium text-slate-900">
                  {m.generic_name}
                  {m.strength ? ` ${m.strength}` : ""}
                </span>
                <span className="text-xs text-slate-500">
                  {[m.brand_name, m.generic_name_am, m.form]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
