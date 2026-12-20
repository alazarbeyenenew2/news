"use client";

import { useState } from "react";
import { useApp } from "@/lib/provider";
import { Button, Field } from "@/components/ui";

export function PharmacyLogin() {
  const { loginWithPassword } = useApp();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [err, setErr] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setErr(null);
    try {
      await loginWithPassword(email.trim(), password);
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Sign-in failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="mx-auto flex min-h-[80vh] max-w-md flex-col justify-center px-5">
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900">Pharmacy sign in</h1>
        <p className="mt-1 text-sm text-slate-500">
          Sign in to manage your pharmacy and stock.
        </p>
      </div>

      <form onSubmit={submit} className="space-y-4">
        <Field
          label="Email"
          type="email"
          autoComplete="username"
          required
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          placeholder="you@example.com"
        />
        <Field
          label="Password"
          type="password"
          autoComplete="current-password"
          required
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          placeholder="••••••••"
        />
        {err && (
          <div className="rounded-xl bg-red-50 px-3 py-2 text-sm text-red-700">
            {err}
          </div>
        )}
        <Button type="submit" disabled={busy} className="w-full">
          {busy ? "Signing in…" : "Sign in"}
        </Button>
      </form>

      <p className="mt-6 text-center text-xs text-slate-400">
        Pharmacies normally open this inside Telegram. Email sign-in is for
        testing seeded accounts.
      </p>
    </main>
  );
}
