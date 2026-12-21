"use client";

import { useAdmin } from "@/lib/provider";
import { Card } from "@/components/ui";

export function Settings() {
  const { admin, logout } = useAdmin();

  return (
    <div className="max-w-xl">
      <h1 className="mb-1 text-xl font-bold text-ink">Settings</h1>
      <p className="mb-4 text-sm text-slate-500">Admin account and platform notes.</p>

      <div className="space-y-4">
        <Card title="Signed in as">
          <p className="text-sm text-ink">{admin?.email || "admin"}</p>
          {admin?.name && <p className="text-xs text-slate-400">{admin.name}</p>}
        </Card>

        <Card title="Shop approvals">
          <p className="text-sm text-slate-600">
            New shops register from the Telegram Mini App and stay <span className="font-medium">pending</span> until
            approved here. Owners whose Telegram username is in <code className="rounded bg-slate-100 px-1 text-xs">SUPER_OWNER_USERNAMES</code>{" "}
            are approved automatically.
          </p>
        </Card>

        <Card title="Session">
          <button onClick={logout} className="rounded-lg bg-red-500 px-4 py-2 text-sm font-medium text-white hover:bg-red-600">
            Sign out
          </button>
        </Card>
      </div>
    </div>
  );
}
