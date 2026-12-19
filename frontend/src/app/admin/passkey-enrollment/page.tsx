'use client';

import { AdminPasskeyManager } from '@/components/admin/enterprise/AdminPasskeyManager';

export default function AdminPasskeyEnrollmentPage() {
  return (
    <div className="mx-auto max-w-3xl space-y-5 py-6">
      <header className="space-y-2">
        <p className="text-xs font-bold uppercase tracking-widest text-orange-400">Required account setup</p>
        <h1 className="text-2xl font-black text-white">Register an administrator passkey</h1>
        <p className="text-sm text-zinc-400">
          This temporary session can only register your first passkey. You will need to sign in again with that passkey before opening any admin workspace.
        </p>
      </header>
      <AdminPasskeyManager />
    </div>
  );
}
