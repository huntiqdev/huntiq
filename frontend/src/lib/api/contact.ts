import { authHeaders, fetchAPI } from './core';

export type PhoneVisibility = 'private' | 'approval' | 'public';

export interface ContactPreferences {
  phone_visibility: PhoneVisibility;
  phone_request_requires_verified: boolean;
  updated_at?: string;
}

export interface ContactRequest {
  id: number;
  owner_id: number;
  requester_id: number;
  requester_display_name?: string;
  product_id?: number | null;
  product_title?: string;
  status: 'pending' | 'approved' | 'rejected' | 'revoked' | 'expired';
  created_at: string;
  expires_at: string;
}

export const contactApi = {
  getContactPreferences: (token: string) =>
    fetchAPI<ContactPreferences>('/contact-preferences', { headers: authHeaders(token) }),
  updateContactPreferences: (prefs: ContactPreferences, token: string) =>
    fetchAPI<ContactPreferences>('/contact-preferences', {
      method: 'PUT', body: JSON.stringify(prefs), headers: authHeaders(token),
    }),
  requestPhoneAccess: (ownerID: number, productID: number | undefined, token: string) =>
    fetchAPI<ContactRequest>('/contact-requests', {
      method: 'POST', body: JSON.stringify({ owner_id: ownerID, product_id: productID }), headers: authHeaders(token),
    }),
  getIncomingContactRequests: (token: string) =>
    fetchAPI<ContactRequest[]>('/contact-requests/incoming', { headers: authHeaders(token) }).then(r => r ?? []),
  getMyContactRequests: (token: string) =>
    fetchAPI<ContactRequest[]>('/contact-requests/mine', { headers: authHeaders(token) }).then(r => r ?? []),
  resolveContactRequest: (id: number, decision: 'approved' | 'rejected', token: string) =>
    fetchAPI<ContactRequest>(`/contact-requests/${id}/decision`, {
      method: 'PUT', body: JSON.stringify({ decision }), headers: authHeaders(token),
    }),
  getApprovedContactPhone: (id: number, token: string) =>
    fetchAPI<{ phone: string }>(`/contact-requests/${id}/phone`, { headers: authHeaders(token) }),
};
