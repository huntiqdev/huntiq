import { fetchAPI, authHeaders } from './core';
import type { IdentityVerification } from '@/types';

export const identityApi = {
  verifyIdentity: (data: {
    fin: string;
    credential_type?: string;
    target_tier?: string;
    consent_given: boolean;
  }, token?: string) =>
    fetchAPI<{ verification?: IdentityVerification; session?: any; provider_status?: string; redirect_url?: string; message: string }>('/identity/verify', {
      method: 'POST',
      body: JSON.stringify(data),
      headers: token ? authHeaders(token) : undefined,
    }),

  getMyIdentityStatus: (params?: { track?: 'seller' | 'buyer'; target_tier?: 'gold' | 'premium' | 'ultra' }, token?: string) => {
    const qs = new URLSearchParams();
    if (params?.track) qs.set('track', params.track);
    if (params?.target_tier) qs.set('target_tier', params.target_tier);
    const suffix = qs.toString() ? `?${qs.toString()}` : '';
    return fetchAPI<{
      status: string;
      identity_verified: boolean;
      identity_verification_status?: string;
      display_name?: string;
      legal_name?: string | null;
      legal_name_verified_at?: string | null;
      identity_provider_reference?: string | null;
      membership_tier?: string;
      show_membership_badge?: boolean;
      id_masked?: string;
      full_legal_name?: string;
      provider_code?: string;
      auth_reference?: string;
      phone_matched?: boolean;
      verified_at?: string;
      account_phone?: string;
      integrated_phone_verified?: boolean;
      integrated_verified_phone?: string;
      can_carry_over_for_premium?: boolean;
      current_tier?: string;
      latest_session?: any;
      reconciliation_session?: any;
    }>(`/identity/status${suffix}`, {
      headers: token ? authHeaders(token) : undefined,
    });
  },

  adminListPendingIdentity: (page: number = 1, limit: number = 50) =>
    fetchAPI<{ verifications: IdentityVerification[]; total: number }>(
      `/admin/identity/pending?page=${page}&limit=${limit}`
    ),

  adminResolveIdentityException: (id: number, status: 'verified' | 'rejected', reason: string) =>
    fetchAPI<{ message: string }>(`/admin/identity/${id}/resolve`, {
      method: 'PUT',
      body: JSON.stringify({ status, reason }),
    }),
};

