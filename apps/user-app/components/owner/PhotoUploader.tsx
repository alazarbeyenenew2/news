"use client";

import { useRef, useState } from "react";
import { useRenter } from "@/lib/renter-provider";
import { Img } from "@/components/ui";

// PhotoUploader uploads JPEG/PNG images to the API and reports the returned URL
// paths. `single` mode keeps one image (for a logo); otherwise up to `max`.
export function PhotoUploader({
  value,
  onChange,
  kind = "item",
  max = 8,
  single = false,
  label,
  hint,
}: {
  value: string[];
  onChange: (urls: string[]) => void;
  kind?: "item" | "logo" | "shop";
  max?: number;
  single?: boolean;
  label?: string;
  hint?: string;
}) {
  const { api } = useRenter();
  const inputRef = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const cap = single ? 1 : max;
  const full = value.length >= cap;

  const pick = async (files: FileList | null) => {
    if (!files || files.length === 0) return;
    setErr(null);
    setBusy(true);
    const next = single ? [] : [...value];
    const q = kind === "logo" ? "?kind=logo" : "";
    try {
      for (const file of Array.from(files)) {
        if (next.length >= cap) break;
        const form = new FormData();
        form.append("file", file);
        const res = await api.upload<{ url: string }>(`/api/renter/upload${q}`, form);
        next.push(res.url);
      }
      onChange(next);
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Upload failed");
    } finally {
      setBusy(false);
      if (inputRef.current) inputRef.current.value = "";
    }
  };

  const remove = (i: number) => onChange(value.filter((_, k) => k !== i));

  return (
    <div>
      {label && <p className="mb-1.5 text-sm font-medium text-stone-600">{label}</p>}
      <div className="flex flex-wrap gap-2">
        {value.map((url, i) => (
          <div key={url + i} className={`relative ${single ? "h-24 w-24" : "h-20 w-20"}`}>
            <Img src={url} alt="photo" className="h-full w-full rounded-xl border border-stone-200" />
            <button
              type="button"
              onClick={() => remove(i)}
              aria-label="Remove photo"
              className="absolute -right-1.5 -top-1.5 grid h-6 w-6 place-items-center rounded-full bg-stone-800 text-white shadow"
            >
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
                <path d="M6 6l12 12M18 6L6 18" />
              </svg>
            </button>
          </div>
        ))}

        {!full && (
          <button
            type="button"
            onClick={() => inputRef.current?.click()}
            disabled={busy}
            className={`grid ${single ? "h-24 w-24" : "h-20 w-20"} place-items-center rounded-xl border-2 border-dashed border-stone-300 text-stone-400 hover:border-brand/50 hover:text-brand disabled:opacity-50`}
          >
            {busy ? (
              <div className="h-5 w-5 animate-spin rounded-full border-2 border-brand-light border-t-brand" />
            ) : (
              <div className="flex flex-col items-center gap-0.5">
                <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
                  <path d="M12 5v14M5 12h14" />
                </svg>
                <span className="text-[10px]">Photo</span>
              </div>
            )}
          </button>
        )}
      </div>
      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png"
        multiple={!single}
        hidden
        onChange={(e) => pick(e.target.files)}
      />
      {err && <p className="mt-1 text-xs text-red-600">{err}</p>}
      {hint && !err && <p className="mt-1 text-xs text-stone-400">{hint}</p>}
    </div>
  );
}
