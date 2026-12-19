'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Clock3, Loader2, Phone, Shield } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';
import { useLocale } from '@/hooks/useLocale';
import { api } from '@/lib/api';
import type { Product } from '@/types';

export function ContactOwnerButton({ product }: { product: Product }) {
  const { user } = useAuth();
  const { t } = useLocale();
  const ui = t.ui as any;
  const viewerID = user?.id;
  const [approvedContact, setApprovedContact] = useState<{ productID: number; userID: number; phone: string } | null>(null);
  const [pendingContact, setPendingContact] = useState<{ productID: number; userID: number } | null>(null);
  const [requesting, setRequesting] = useState(false);
  const [error, setError] = useState('');
  const phone = product.seller_phone_visibility === 'public'
    ? product.seller_phone || ''
    : product.seller_phone_visibility === 'approval'
      ? product.seller_phone || (approvedContact?.productID === product.id && approvedContact.userID === user?.id ? approvedContact.phone : '')
      : '';
  const requestPending = pendingContact?.productID === product.id && pendingContact.userID === user?.id;

  useEffect(() => {
    const token = user?.token;
    if (!token || viewerID === undefined || product.seller_phone_visibility !== 'approval') return;
    let active = true;
    api.getMyContactRequests(token).then(async requests => {
      const match = requests.find(request =>
        request.owner_id === product.seller_id && request.product_id === product.id
      );
      if (!active || !match) return;
      if (match.status === 'pending') {
        setPendingContact({ productID: product.id, userID: viewerID });
        return;
      }
      if (match.status === 'approved') {
        const access = await api.getApprovedContactPhone(match.id, token).catch(() => null);
        if (active && access?.phone) setApprovedContact({ productID: product.id, userID: viewerID, phone: access.phone });
      }
    }).catch(() => {});
    return () => { active = false; };
  }, [viewerID, user?.token, product.id, product.seller_id, product.seller_phone_visibility]);

  if (!product.seller_id || user?.id === product.seller_id) return null;

  if (phone) {
    return (
      <a href={`tel:${phone}`} className="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl bg-green-600 px-4 py-2 text-sm font-bold text-white hover:bg-green-700">
        <Phone size={15} aria-hidden="true" /> {ui.contact_call_owner}: {phone}
      </a>
    );
  }

  if (product.seller_phone_visibility === 'approval') {
    if (requestPending) {
      return <p className="inline-flex min-h-11 items-center gap-2 rounded-xl bg-zinc-100 px-4 py-2 text-xs font-semibold text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300"><Clock3 size={14} />{ui.contact_request_pending}</p>;
    }
    if (!user) {
      return <Link href="/auth?as=buyer" className="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl border border-[#1769E0] px-4 py-2 text-sm font-bold text-[#1769E0] hover:bg-blue-50 dark:hover:bg-blue-950/30"><Shield size={15} />{ui.contact_request_sign_in}</Link>;
    }
    return (
      <div className="space-y-1.5">
        <button
          type="button"
          disabled={requesting}
          onClick={async () => {
            setRequesting(true);
            setError('');
            try {
              await api.requestPhoneAccess(product.seller_id, product.id, user.token);
              setPendingContact({ productID: product.id, userID: user.id });
            } catch {
              setError(ui.contact_request_error);
            } finally {
              setRequesting(false);
            }
          }}
          className="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl border border-[#1769E0] px-4 py-2 text-sm font-bold text-[#1769E0] hover:bg-blue-50 disabled:opacity-50 dark:hover:bg-blue-950/30"
        >
          {requesting ? <Loader2 size={15} className="animate-spin" /> : <Shield size={15} />}
          {ui.contact_request_sent}
        </button>
        {error && <p className="text-xs text-red-600 dark:text-red-400" role="alert">{error}</p>}
      </div>
    );
  }

  return <p className="inline-flex min-h-11 items-center gap-2 rounded-xl bg-zinc-100 px-4 py-2 text-xs text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300"><Shield size={14} />{ui.contact_phone_unavailable}</p>;
}
