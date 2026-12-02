import { fetchAPI, authHeaders } from './core';

export interface MembershipPlan {
  tier_code: 'normal' | 'gold' | 'premium' | 'ultra';
  tier_rank: number;
  display_name: string;
  description: string;
  monthly_price_etb: number;
  yearly_price_etb: number;
  requires_national_id: boolean;
  requires_national_id_otp: boolean;
  requires_payment: boolean;
  badge_label: string;
  badge_color: string;
  is_active: boolean;
}

export interface PlanCatalogItem {
  plan: MembershipPlan;
  entitlements: Record<string, any>;
}

export interface AccountEntitlements {
  user_id: number;
  membership_tier: 'normal' | 'gold' | 'premium' | 'ultra';
  tier_rank: number;
  next_progressive_tier: 'gold' | 'premium' | 'ultra' | null;
  display_name: string;
  legal_name?: string | null;
  legal_name_verified_at?: string | null;
  identity_verification_status: string;
  show_membership_badge: boolean;
  capabilities: string[];
  limits: Record<string, number>;
  rates: Record<string, number>;
  features: Record<string, boolean>;
  raw_entitlements?: Record<string, any>;
}

export interface MembershipUpgradeTransaction {
  id: number;
  upgrade_uid: string;
  idempotency_key: string;
  user_id: number;
  user_name?: string;
  user_phone?: string;
  from_tier: string;
  to_tier: string;
  status: string;
  amount: number;
  currency: string;
  duration_days: number;
  payment_order_id?: string;
  provider_code?: string;
  failure_reason?: string;
  created_at: string;
  updated_at: string;
  completed_at?: string;
}

export const membershipApi = {
  getMembershipPlans: () =>
    fetchAPI<{ plans: PlanCatalogItem[]; progressive_order: string[] }>('/membership/plans'),

  getMyEntitlements: (token?: string) =>
    fetchAPI<AccountEntitlements>('/entitlements/me', {
      headers: token ? authHeaders(token) : undefined,
    }),

  updateDisplayName: (display_name: string, token?: string) =>
    fetchAPI<{ message: string; display_name: string; entitlements: AccountEntitlements }>('/profile/display-name', {
      method: 'PUT',
      body: JSON.stringify({ display_name }),
      headers: token ? authHeaders(token) : undefined,
    }),

  setBadgeVisibility: (show_membership_badge: boolean, token?: string) =>
    fetchAPI<{ message: string; show_membership_badge: boolean; entitlements: AccountEntitlements }>('/membership/badge-visibility', {
      method: 'PUT',
      body: JSON.stringify({ show_membership_badge }),
      headers: token ? authHeaders(token) : undefined,
    }),

  initiateMembershipUpgrade: (
    data: {
      target_tier: 'gold' | 'premium' | 'ultra';
      provider_code?: 'telebirr' | 'ethio_telecom';
      duration_days?: number;
      payer_phone?: string;
      idempotency_key?: string;
    },
    token?: string
  ) =>
    fetchAPI<{
      upgrade: MembershipUpgradeTransaction;
      payment_order: any;
      provider_status: string;
      checkout_url?: string;
      message: string;
    }>('/membership/upgrades', {
      method: 'POST',
      body: JSON.stringify(data),
      headers: token ? authHeaders(token) : undefined,
    }),

  listMyUpgrades: (token?: string) =>
    fetchAPI<{ upgrades: MembershipUpgradeTransaction[] }>('/membership/upgrades', {
      headers: token ? authHeaders(token) : undefined,
    }),

  cancelMembershipUpgrade: (uid: string, reason = 'Cancelled by user', token?: string) =>
    fetchAPI<{ upgrade: MembershipUpgradeTransaction }>(`/membership/upgrades/${encodeURIComponent(uid)}/cancel`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
      headers: token ? authHeaders(token) : undefined,
    }),

  verifyNationalIDOTP: (
    data: { identity_session_uid: string; otp_session_uid?: string; code: string },
    token?: string
  ) =>
    fetchAPI<{ session: any; message: string }>('/identity/otp/verify', {
      method: 'POST',
      body: JSON.stringify(data),
      headers: token ? authHeaders(token) : undefined,
    }),

  verifyPhoneReconciliation: (
    data: { reconciliation_uid: string; old_phone_otp?: string; provider_otp?: string; otp_session_uid?: string },
    token?: string
  ) =>
    fetchAPI<{ reconciliation: any }>('/identity/reconciliation/verify', {
      method: 'POST',
      body: JSON.stringify(data),
      headers: token ? authHeaders(token) : undefined,
    }),

  // Admin Membership & Identity Governance
  adminListMembershipPlans: (token?: string) =>
    fetchAPI<{ plans: MembershipPlan[]; entitlements: any[] }>('/admin/membership/plans', {
      headers: token ? authHeaders(token) : undefined,
    }),

  adminUpdateMembershipPlan: (tier: string, data: Partial<MembershipPlan>, token?: string) =>
    fetchAPI<{ message: string }>(`/admin/membership/plans/${encodeURIComponent(tier)}`, {
      method: 'PUT',
      body: JSON.stringify(data),
      headers: token ? authHeaders(token) : undefined,
    }),

  adminUpsertEntitlement: (data: {
    tier_code: string;
    feature_key: string;
    bool_value?: boolean | null;
    int_value?: number | null;
    numeric_value?: number | null;
    text_value?: string | null;
    description?: string;
  }, token?: string) =>
    fetchAPI<{ message: string }>('/admin/membership/entitlements', {
      method: 'PUT',
      body: JSON.stringify(data),
      headers: token ? authHeaders(token) : undefined,
    }),

  adminListMembershipUpgrades: (status = 'all', page = 1, token?: string) =>
    fetchAPI<{ upgrades: MembershipUpgradeTransaction[]; total: number }>(
      `/admin/membership/upgrades?status=${encodeURIComponent(status)}&page=${page}&limit=30`,
      { headers: token ? authHeaders(token) : undefined }
    ),

  adminListIdentitySessions: (status = 'all', page = 1, token?: string) =>
    fetchAPI<{ sessions: any[]; total: number }>(
      `/admin/membership/identity-sessions?status=${encodeURIComponent(status)}&page=${page}&limit=30`,
      { headers: token ? authHeaders(token) : undefined }
    ),

  adminSetAccountStatus: (userId: number, is_active: boolean, reason: string, token?: string) =>
    fetchAPI<{ message: string }>(`/admin/membership/accounts/${userId}/status`, {
      method: 'PUT',
      body: JSON.stringify({ is_active, reason }),
      headers: token ? authHeaders(token) : undefined,
    }),
};

export const ultraApi = {
  listWorkspaces: (token?: string) =>
    fetchAPI<{ workspaces: any[] }>('/ultra/workspaces', { headers: token ? authHeaders(token) : undefined }),
  createWorkspace: (data: { name: string; slug?: string }, token?: string) =>
    fetchAPI<any>('/ultra/workspaces', { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  listDomains: (wsId: number, token?: string) =>
    fetchAPI<{ domains: any[] }>(`/ultra/workspaces/${wsId}/domains`, { headers: token ? authHeaders(token) : undefined }),
  addDomain: (wsId: number, domain: string, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/domains`, { method: 'POST', body: JSON.stringify({ domain }), headers: token ? authHeaders(token) : undefined }),
  verifyDomain: (wsId: number, domainId: number, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/domains/${domainId}/verify`, { method: 'POST', headers: token ? authHeaders(token) : undefined }),
  listStaff: (wsId: number, token?: string) =>
    fetchAPI<{ staff: any[] }>(`/ultra/workspaces/${wsId}/staff`, { headers: token ? authHeaders(token) : undefined }),
  addStaff: (wsId: number, data: { phone: string; role_name: string; permissions: string[] }, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/staff`, { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  revokeStaff: (wsId: number, userId: number, token?: string) =>
    fetchAPI<{ message: string }>(`/ultra/workspaces/${wsId}/staff/${userId}`, { method: 'DELETE', headers: token ? authHeaders(token) : undefined }),
  listAPIKeys: (wsId: number, token?: string) =>
    fetchAPI<{ api_keys: any[] }>(`/ultra/workspaces/${wsId}/api-keys`, { headers: token ? authHeaders(token) : undefined }),
  createAPIKey: (wsId: number, data: { name: string; scopes: string[] }, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/api-keys`, { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  revokeAPIKey: (wsId: number, keyId: number, token?: string) =>
    fetchAPI<{ message: string }>(`/ultra/workspaces/${wsId}/api-keys/${keyId}`, { method: 'DELETE', headers: token ? authHeaders(token) : undefined }),
  listWebhooks: (wsId: number, token?: string) =>
    fetchAPI<{ webhooks: any[] }>(`/ultra/workspaces/${wsId}/webhooks`, { headers: token ? authHeaders(token) : undefined }),
  createWebhook: (wsId: number, data: { target_url: string; secret?: string; events: string[] }, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/webhooks`, { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  listPaymentRequests: (wsId: number, token?: string) =>
    fetchAPI<{ payment_requests: any[] }>(`/ultra/workspaces/${wsId}/payment-requests`, { headers: token ? authHeaders(token) : undefined }),
  createPaymentRequest: (wsId: number, data: { customer_name: string; customer_phone: string; amount: number; description: string; provider_code?: string }, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/payment-requests`, { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  listDeliveryIntegrations: (wsId: number, token?: string) =>
    fetchAPI<{ delivery_integrations: any[] }>(`/ultra/workspaces/${wsId}/delivery-integrations`, { headers: token ? authHeaders(token) : undefined }),
  createDeliveryIntegration: (wsId: number, data: { provider_name: string; provider_type: string; webhook_url?: string }, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/delivery-integrations`, { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  listCRM: (wsId: number, token?: string) =>
    fetchAPI<{ customers: any[] }>(`/ultra/workspaces/${wsId}/crm`, { headers: token ? authHeaders(token) : undefined }),
  createCRM: (wsId: number, data: { full_name: string; phone?: string; email?: string; segment?: string; notes?: string }, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/crm`, { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  listAutomations: (wsId: number, token?: string) =>
    fetchAPI<{ automations: any[] }>(`/ultra/workspaces/${wsId}/automations`, { headers: token ? authHeaders(token) : undefined }),
  createAutomation: (wsId: number, data: { name: string; trigger_event: string; action_type: string }, token?: string) =>
    fetchAPI<any>(`/ultra/workspaces/${wsId}/automations`, { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  listAuditLogs: (wsId: number, token?: string) =>
    fetchAPI<{ audit_logs: any[] }>(`/ultra/workspaces/${wsId}/audit-logs`, { headers: token ? authHeaders(token) : undefined }),
};
