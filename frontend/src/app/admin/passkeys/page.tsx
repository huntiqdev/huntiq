'use client';

import { Fingerprint } from 'lucide-react';
import { AdminPasskeyManager } from '@/components/admin/enterprise/AdminPasskeyManager';

export default function AdminPasskeysPage() {
  return (
    <div className="mx-auto w-full max-w-5xl space-y-6 p-4 sm:p-6">
      <header className="flex items-center gap-3">
        <div className="rounded-xl border border-blue-500/20 bg-blue-500/10 p-3 text-blue-400">
          <Fingerprint size={22} />
        </div>
        <div>
          <h1 className="text-2xl font-black text-white">Passkeys & Authenticators</h1>
          <p className="text-sm text-slate-400">Manage the WebAuthn credentials used to secure your administrator account.</p>
        </div>
      </header>
      <AdminPasskeyManager />
    </div>
  );
}
