"use client";

import { useEffect, useRef, useState } from "react";
import { Medicine } from "@medicine-finder/shared";
import { useApp } from "@/lib/provider";

interface Props {
  onPick: (m: Medicine) => void;
  placeholder?: string;
}

// Typeahead that resolves a product to a catalog medicine.
export function MedicineSearch({ onPick, placeholder }: Props) {
  const { api } = useApp();
  const [q, setQ] = useState("");
  const [results, setResults] = useState<Medicine[]>([]);
  const timer = useRef<ReturnType<typeof setTimeout>>();

  useEffect(() => {
    if (q.trim().length < 2) {
      setResults([]);
      return;
    }
    clearTimeout(timer.current);
    timer.current = setTimeout(async () => {
      try {
        setResults(
          await api.get<Medicine[]>(
            `/api/medicines/search?q=${encodeURIComponent(q)}`
          )
        );
      } catch {
        setResults([]);
      }
    }, 250);
    return () => clearTimeout(timer.current);
  }, [q, api]);

  return (
    <div>
      <input
        value={q}
        onChange={(e) => setQ(e.target.value)}
        placeholder={placeholder || "Search the medicine catalog…"}
        className="w-full rounded-xl border border-slate-200 px-3 py-2.5 outline-none focus:border-brand"
      />
      {results.length > 0 && (
        <ul className="mt-1 max-h-56 overflow-auto rounded-xl border border-slate-100 bg-white shadow">
          {results.map((m) => (
            <li key={m.id}>
              <button
                className="flex w-full flex-col items-start px-3 py-2 text-left hover:bg-slate-50"
                onClick={() => {
                  onPick(m);
                  setQ("");
                  setResults([]);
                }}
              >
                <span className="font-medium">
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
