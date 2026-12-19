'use client';

import React, { useEffect, useState, useMemo } from 'react';
import { X, Shield, ShieldAlert, Check, UserPlus, Key, Mail, Phone, Lock, Sparkles, CheckSquare, Square, Building2, Globe, MapPin } from 'lucide-react';
import { api } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';

interface AdminRoleManagerModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

export const ETHIOPIAN_JURISDICTIONS = [
  { id: 'Addis Ababa', name: 'Addis Ababa (Chartered City)', type: 'city' },
  { id: 'Dire Dawa', name: 'Dire Dawa (Chartered City)', type: 'city' },
  { id: 'Oromia', name: 'Oromia National Regional State', type: 'region' },
  { id: 'Amhara', name: 'Amhara National Regional State', type: 'region' },
  { id: 'Tigray', name: 'Tigray National Regional State', type: 'region' },
  { id: 'Somali', name: 'Somali National Regional State', type: 'region' },
  { id: 'Afar', name: 'Afar National Regional State', type: 'region' },
  { id: 'Benishangul-Gumuz', name: 'Benishangul-Gumuz Regional State', type: 'region' },
  { id: 'Southern Nations', name: 'Southern Nations (SNNPR / Sidama / South West)', type: 'region' },
  { id: 'Gambela', name: 'Gambela National Regional State', type: 'region' },
  { id: 'Harari', name: 'Harari People National Regional State', type: 'region' },
];

interface RoleOption {
  id: string;
  name: string;
  desc: string;
  dept: string;
}

const ENTERPRISE_ROLES: RoleOption[] = [
  // Dept 1: Executive & Governance
  { id: 'gov_compliance_officer', name: 'Gov Compliance Officer', desc: 'Review operational, verification, safety, appeal and audit-log records', dept: 'Executive Governance' },
  { id: 'legal_counsel', name: 'Legal Counsel', desc: 'Review trust-and-safety cases, appeals and seller-verification records', dept: 'Executive Governance' },
  { id: 'hr_director', name: 'HR & Staff Director', desc: 'View administrator logs, notifications and operations information', dept: 'Executive Governance' },

  // Dept 2: Cybersecurity & SOC Defense
  { id: 'ciso', name: 'Chief Info Security Officer', desc: 'Review security logs, trust-and-safety cases and operations views', dept: 'Cybersecurity & SOC' },
  { id: 'security_admin', name: 'Security Administrator', desc: 'Review security events, trust-and-safety cases and operations views', dept: 'Cybersecurity & SOC' },
  { id: 'soc_analyst', name: 'SOC Threat Analyst', desc: 'Review security logs and reported trust-and-safety cases', dept: 'Cybersecurity & SOC' },
  { id: 'fraud_investigator', name: 'Fraud & AML Investigator', desc: 'Review transaction records, safety cases and verification records', dept: 'Cybersecurity & SOC' },
  { id: 'compliance_auditor', name: 'Compliance Auditor', desc: 'View audit, transaction, financial-report and operations data', dept: 'Cybersecurity & SOC' },

  // Dept 3: Banking, Treasury & Financial Operations
  { id: 'finance_director', name: 'Finance & Treasury Director', desc: 'Review finance planning, transaction, referral and withdrawal data', dept: 'Finance & Treasury' },
  { id: 'transaction_auditor', name: 'Transaction Auditor', desc: 'Review recorded transactions and reconciliation data where available', dept: 'Finance & Treasury' },
  { id: 'tax_controller', name: 'Tax Reporting Controller', desc: 'Review configured tax assumptions and financial reporting inputs', dept: 'Finance & Treasury' },
  { id: 'escrow_reconciler', name: 'Payment Reconciliation Analyst', desc: 'Compare transaction and provider records where integration data is available', dept: 'Finance & Treasury' },
  { id: 'finance_support_agent', name: 'Finance Support Agent', desc: 'Respond to payment-status questions and route adjustment requests for review', dept: 'Finance & Treasury' },

  // Dept 4: VIP Concierge & Growth Services
  { id: 'vip_account_director', name: 'VIP Account Director', desc: 'Manage seller accounts, membership upgrades and referral views', dept: 'VIP & Growth' },
  { id: 'gold_concierge', name: 'Gold Concierge', desc: 'Manage seller records, seller upgrades, listings and premium-user records', dept: 'VIP & Growth' },
  { id: 'premium_concierge', name: 'Premium Concierge', desc: 'Manage seller and buyer upgrades, listings, banners and premium-user records', dept: 'VIP & Growth' },
  { id: 'referral_director', name: 'Referral Director', desc: 'Manage referral records, withdrawals and related analytics', dept: 'VIP & Growth' },
  { id: 'retention_specialist', name: 'Retention Specialist', desc: 'Review seller, premium-user and category-trend data', dept: 'VIP & Growth' },

  // Dept 5: Marketplace Operations & KYC Verification
  { id: 'operations_admin', name: 'Operations Administrator', desc: 'Review operational issues, listings, seller verification and appeals', dept: 'Marketplace Operations' },
  { id: 'kyc_verification_officer', name: 'KYC Verification Officer', desc: 'Review seller verification records and trust-and-safety cases', dept: 'Marketplace Operations' },
  { id: 'product_inspection_officer', name: 'Product Inspection Officer', desc: 'Review pending listing and product records', dept: 'Marketplace Operations' },
  { id: 'dispute_refund_officer', name: 'Refund Review Officer', desc: 'Review recorded refund requests and related transaction exceptions', dept: 'Marketplace Operations' },
  { id: 'appeals_officer', name: 'Appeals Hearing Officer', desc: 'Sanctions review, suspension appeals & due process', dept: 'Marketplace Operations' },

  // Dept 6: Catalog, Taxonomy, Logistics & Support
  { id: 'platform_admin', name: 'Platform Administrator', desc: 'Manage configured platform settings, taxonomy, locations and content', dept: 'Catalog & Infrastructure' },
  { id: 'taxonomy_architect', name: 'Taxonomy Architect', desc: 'Category hierarchy, attribute schemas & catalog tags', dept: 'Catalog & Taxonomy' },
  { id: 'gis_location_specialist', name: 'GIS Location Specialist', desc: 'Manage configured location records and view analytics', dept: 'Logistics & GIS' },
  { id: 'content_moderator', name: 'Content & Media Moderator', desc: 'Review listing content and images against moderation policy', dept: 'Moderation & Safety' },
  { id: 'moderator', name: 'Listing Moderator', desc: 'Review listing queues and apply moderation policy', dept: 'Moderation & Safety' },
  { id: 'customer_support_lead', name: 'Customer Support Lead', desc: 'Review seller, appeal and product records', dept: 'Support & Helpdesk' },
  { id: 'support_agent', name: 'Support Agent', desc: 'Review seller records and appeals', dept: 'Support & Helpdesk' },
];

const AVAILABLE_PERMISSIONS = [
  { id: 'dashboard', name: 'Admin Overview', desc: 'View the administrator dashboard' },
  { id: 'pending', name: 'Listing Moderation', desc: 'Review and approve/reject pending listings' },
  { id: 'products', name: 'All Products', desc: 'View and manage all marketplace listings' },
  { id: 'sold', name: 'Sold Listings', desc: 'View sold listing records' },
  { id: 'sellers', name: 'Seller Management', desc: 'View sellers, activate/deactivate accounts' },
  { id: 'analytics', name: 'Analytics', desc: 'View platform analytics and charts' },
  { id: 'settings', name: 'System Settings', desc: 'Modify platform settings and fee rates' },
  { id: 'transactions', name: 'Transactions', desc: 'View and update transaction status' },
  { id: 'notifications', name: 'Notifications', desc: 'View and manage admin notifications' },
  { id: 'categories', name: 'Categories', desc: 'Manage category tree and attributes' },
  { id: 'seller_verification', name: 'Seller Verification', desc: 'Review identity and business documents' },
  { id: 'trust_safety', name: 'Trust & Safety', desc: 'Manage abuse reports and enforcement' },
  { id: 'refunds', name: 'Refund Review', desc: 'Review refund requests and record a processing reference' },
  { id: 'appeals', name: 'Account Appeals', desc: 'Review ban/suspension appeals' },
  { id: 'operations', name: 'Operations Monitor', desc: 'View background jobs and system health' },
  { id: 'seller_upgrades', name: 'Seller Upgrades', desc: 'Approve/reject seller tier upgrade requests' },
  { id: 'buyer_upgrades', name: 'Buyer Upgrades', desc: 'Approve/reject buyer tier upgrade requests' },
  { id: 'locations', name: 'Locations & GIS', desc: 'Manage administrative locations and GPS boundaries' },
  { id: 'profit', name: 'Profit Analytics', desc: 'View financial planning and historical profit' },
  { id: 'finance', name: 'Financial Planning Reports', desc: 'View finance planning and reporting data' },
  { id: 'finance:manage', name: 'Finance Planning Management', desc: 'Modify finance planning assumptions' },
  { id: 'referrals', name: 'Referral Records', desc: 'View and manage referral records' },
  { id: 'withdrawals', name: 'Referral Withdrawal Reviews', desc: 'Review referral withdrawal requests and record decisions' },
  { id: 'logs', name: 'Security Logs', desc: 'Inspect security audit logs and events' },
  { id: 'premium_users', name: 'Premium Subscribers', desc: 'Manage VIP and premium memberships' },
  { id: 'banners', name: 'Marketing Banners', desc: 'Manage platform promotional banners' },
  { id: 'category_trends', name: 'Category Trends', desc: 'View category trend data' },
];

const DEPARTMENTS = [
  'All',
  'Executive Governance',
  'Cybersecurity & SOC',
  'Finance & Treasury',
  'VIP & Growth',
  'Marketplace Operations',
  'Catalog & Infrastructure',
  'Support & Helpdesk',
];

export function AdminRoleManagerModal({ isOpen, onClose, onSuccess }: AdminRoleManagerModalProps) {
  const { user, isPlatformOwner } = useAuth();
  const [name, setName] = useState('');
  const [phone, setPhone] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [selectedDept, setSelectedDept] = useState<string>('All');
  const [adminRole, setAdminRole] = useState<string>('operations_admin');
  const [selectedPermissions, setSelectedPermissions] = useState<string[]>([]);
  const [rolePermissionDefaults, setRolePermissionDefaults] = useState<Record<string, string[]>>({});
  const [loadingPermissionDefaults, setLoadingPermissionDefaults] = useState(false);
  const [permissionDefaultsError, setPermissionDefaultsError] = useState<string | null>(null);
  const [scopeType, setScopeType] = useState<'national' | 'regional'>('national');
  const [scopeRegion, setScopeRegion] = useState<string>('Addis Ababa');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!isOpen || !isPlatformOwner || !user?.token) return;
    let active = true;
    setLoadingPermissionDefaults(true);
    setPermissionDefaultsError(null);
    api.adminGetRolePermissionDefaults(user.token)
      .then((result) => {
        if (!active) return;
        setRolePermissionDefaults(result.roles || {});
        setSelectedPermissions(result.roles?.operations_admin || []);
      })
      .catch((err: any) => {
        if (!active) return;
        setPermissionDefaultsError(err?.message || 'Could not load canonical role permissions.');
      })
      .finally(() => {
        if (active) setLoadingPermissionDefaults(false);
      });
    return () => { active = false; };
  }, [isOpen, isPlatformOwner, user?.token]);

  if (!isOpen) return null;

  const handleRoleSelect = (role: RoleOption) => {
    setAdminRole(role.id);
    if (isPlatformOwner) setSelectedPermissions(rolePermissionDefaults[role.id] || []);
  };

  const togglePermission = (id: string) => {
    setSelectedPermissions((prev) =>
      prev.includes(id) ? prev.filter((p) => p !== id) : [...prev, id]
    );
  };

  const filteredRoles = selectedDept === 'All'
    ? ENTERPRISE_ROLES
    : ENTERPRISE_ROLES.filter(r => r.dept.toLowerCase().includes(selectedDept.toLowerCase()) || (selectedDept.includes('Catalog') && r.dept.includes('Catalog')));

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user?.token) return;
    if (isPlatformOwner && permissionDefaultsError) {
      setError('Role permission defaults must load before custom permissions can be provisioned.');
      return;
    }
    setError(null);
    setSubmitting(true);

    try {
      await api.adminCreateAdmin(
        {
          name,
          phone,
          email,
          password,
          admin_role: adminRole,
          scope_type: scopeType,
          scope_region: scopeType === 'regional' ? scopeRegion : 'ALL',
          ...(isPlatformOwner ? { permissions: selectedPermissions } : {}),
        },
        user.token
      );

      onSuccess();
      onClose();
    } catch (err: any) {
      setError(err?.message || 'Failed to create administrative account.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/80 backdrop-blur-md transition-opacity">
      <div className="w-full max-w-3xl bg-zinc-950 border border-zinc-800 rounded-3xl shadow-2xl overflow-hidden flex flex-col max-h-[92vh] animate-in zoom-in-95">

        {/* Header */}
        <div className="p-5 bg-zinc-900 border-b border-zinc-800 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="p-2.5 bg-orange-600/10 text-orange-500 rounded-xl border border-orange-500/20">
              <UserPlus size={20} />
            </div>
            <div>
              <h2 className="text-base font-extrabold text-white">Provision Enterprise Administrative Account</h2>
              <p className="text-xs text-zinc-400">Deploy specialized personas across 6 enterprise governance departments</p>
            </div>
          </div>

          <button onClick={onClose} className="text-zinc-400 hover:text-white p-2 rounded-xl hover:bg-zinc-800">
            <X size={20} />
          </button>
        </div>

        {error && (
          <div className="m-5 p-3 bg-red-500/10 border border-red-500/30 text-red-400 rounded-xl text-xs font-bold flex items-center gap-2">
            <ShieldAlert size={16} />
            {error}
          </div>
        )}

        {/* Form Body */}
        <form onSubmit={handleSubmit} className="p-6 flex-1 overflow-y-auto space-y-5">

          {/* Department Filter Tabs */}
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <label className="block text-xs font-bold text-zinc-300 uppercase tracking-wider">
                1. Select Governance Department:
              </label>
              <span className="text-[11px] text-zinc-500 font-mono">
                {filteredRoles.length} Roles in Scope
              </span>
            </div>

            <div className="flex flex-wrap gap-1.5 p-1 bg-zinc-900/80 border border-zinc-800/80 rounded-xl">
              {DEPARTMENTS.map((dept) => (
                <button
                  key={dept}
                  type="button"
                  onClick={() => setSelectedDept(dept)}
                  className={`px-3 py-1.5 rounded-lg text-xs font-bold transition-all ${selectedDept === dept
                    ? 'bg-orange-600 text-white shadow-md'
                    : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800/60'
                    }`}
                >
                  {dept}
                </button>
              ))}
            </div>
          </div>

          {/* Role Grid */}
          <div className="space-y-2">
            <label className="block text-xs font-bold text-zinc-300 uppercase tracking-wider">
              2. Select Specialized Role Persona:
            </label>
            <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-2 max-h-56 overflow-y-auto pr-1">
              {filteredRoles.map((role) => {
                const isSelected = adminRole === role.id;
                return (
                  <button
                    key={role.id}
                    type="button"
                    onClick={() => handleRoleSelect(role)}
                    disabled={isPlatformOwner && loadingPermissionDefaults}
                    className={`p-3 rounded-xl border text-left transition-all ${isSelected
                      ? 'bg-orange-600/15 border-orange-500 text-white shadow-md'
                      : 'bg-zinc-900/70 border-zinc-800/80 text-zinc-400 hover:bg-zinc-800 hover:text-white'
                      }`}
                  >
                    <div className="flex items-center gap-1.5 font-bold text-xs text-white">
                      <Shield size={14} className={isSelected ? 'text-orange-400' : 'text-zinc-500'} />
                      <span className="truncate">{role.name}</span>
                    </div>
                    <div className="text-[10px] text-orange-400/80 font-medium mt-0.5">{role.dept}</div>
                    <p className="text-[10px] text-zinc-400 mt-1 line-clamp-2 leading-snug">{role.desc}</p>
                  </button>
                );
              })}
            </div>
            <p className="text-[10px] text-zinc-500 italic mt-1">
              * Note: Platform Owner & Super Admin are Tier-0 root governance and can only be provisioned via the secure offline bootstrap utility.
            </p>
          </div>

          {/* Account Details */}
          <div className="space-y-3 pt-1">
            <label className="block text-xs font-bold text-zinc-300 uppercase tracking-wider">
              3. Administrative Credentials:
            </label>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-semibold text-zinc-400 mb-1">Full Staff Name:</label>
                <input
                  type="text"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="e.g. Dawit Haile"
                  className="w-full bg-zinc-900 border border-zinc-800 rounded-xl p-3 text-sm text-white focus:outline-none focus:border-orange-500"
                  required
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-zinc-400 mb-1">Phone Number:</label>
                <input
                  type="text"
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                  placeholder="0911234567"
                  className="w-full bg-zinc-900 border border-zinc-800 rounded-xl p-3 text-sm text-white focus:outline-none focus:border-orange-500"
                  required
                />
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-semibold text-zinc-400 mb-1">Staff Email Address:</label>
                <input
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="staff@huntiq.et"
                  className="w-full bg-zinc-900 border border-zinc-800 rounded-xl p-3 text-sm text-white focus:outline-none focus:border-orange-500"
                  required
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-zinc-400 mb-1">Access Password:</label>
                <input
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="••••••••••••"
                  className="w-full bg-zinc-900 border border-zinc-800 rounded-xl p-3 text-sm text-white focus:outline-none focus:border-orange-500"
                  required
                />
              </div>
            </div>
          </div>

          {/* Jurisdictional Scoping ("Divide and Conquer") */}
          <div className="space-y-3 pt-2">
            <div className="flex items-center justify-between">
              <label className="block text-xs font-bold text-zinc-300 uppercase tracking-wider">
                4. Jurisdictional Scope & Regional Assignment:
              </label>
              <span className="text-[10px] text-zinc-500 font-mono">
                9 Regions + 2 Chartered Cities
              </span>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
              <div
                onClick={() => setScopeType('national')}
                className={`p-3 rounded-xl border cursor-pointer transition-all flex items-start gap-3 ${scopeType === 'national'
                  ? 'bg-orange-950/20 border-orange-500 text-white'
                  : 'bg-zinc-900/60 border-zinc-800 text-zinc-400 hover:bg-zinc-800'
                  }`}
              >
                <div className="p-2 rounded-lg bg-orange-600/10 text-orange-400 shrink-0">
                  <Globe size={18} />
                </div>
                <div>
                  <div className="text-xs font-bold text-white flex items-center gap-1.5">
                    🌐 National Scope (Pan-Ethiopia)
                  </div>
                  <div className="text-[10px] text-zinc-400 mt-0.5 leading-snug">
                    Full countrywide operational authority across all 9 regions and 2 city administrations.
                  </div>
                </div>
              </div>

              <div
                onClick={() => setScopeType('regional')}
                className={`p-3 rounded-xl border cursor-pointer transition-all flex items-start gap-3 ${scopeType === 'regional'
                  ? 'bg-orange-950/20 border-orange-500 text-white'
                  : 'bg-zinc-900/60 border-zinc-800 text-zinc-400 hover:bg-zinc-800'
                  }`}
              >
                <div className="p-2 rounded-lg bg-blue-600/10 text-blue-400 shrink-0">
                  <MapPin size={18} />
                </div>
                <div>
                  <div className="text-xs font-bold text-white flex items-center gap-1.5">
                    📍 Regional Desk Scope
                  </div>
                  <div className="text-[10px] text-zinc-400 mt-0.5 leading-snug">
                    Partitioned authority dedicated to a specific regional state or city administration.
                  </div>
                </div>
              </div>
            </div>

            {scopeType === 'regional' && (
              <div className="p-3 bg-zinc-900/90 border border-zinc-800 rounded-xl space-y-2 animate-fadeIn">
                <label className="block text-xs font-semibold text-zinc-300">
                  Select Regional Administrative Jurisdiction:
                </label>
                <select
                  value={scopeRegion}
                  onChange={(e) => setScopeRegion(e.target.value)}
                  className="w-full bg-zinc-950 border border-zinc-700 rounded-xl p-2.5 text-xs text-white focus:outline-none focus:border-orange-500 font-medium"
                >
                  <optgroup label="Chartered City Administrations">
                    <option value="Addis Ababa">Addis Ababa City Administration</option>
                    <option value="Dire Dawa">Dire Dawa City Administration</option>
                  </optgroup>
                  <optgroup label="National Regional States">
                    <option value="Oromia">Oromia National Regional State</option>
                    <option value="Amhara">Amhara National Regional State</option>
                    <option value="Tigray">Tigray National Regional State</option>
                    <option value="Somali">Somali National Regional State</option>
                    <option value="Afar">Afar National Regional State</option>
                    <option value="Benishangul-Gumuz">Benishangul-Gumuz Regional State</option>
                    <option value="Southern Nations">Southern Nations (SNNPR / Sidama / South West)</option>
                    <option value="Gambela">Gambela National Regional State</option>
                    <option value="Harari">Harari People National Regional State</option>
                  </optgroup>
                </select>
                <p className="text-[10px] text-zinc-400">
                  * Regional access is limited to operations with explicit geographic filtering; other admin operations are blocked.
                </p>
              </div>
            )}
          </div>

          {/* Custom permissions are an owner-only capability; backend role defaults remain authoritative for delegated provisioning. */}
          {isPlatformOwner ? <div className="space-y-3 pt-2">
            <div className="flex items-center justify-between">
              <label className="block text-xs font-bold text-zinc-300 uppercase tracking-wider">
                5. Granular RBAC Permissions ({selectedPermissions.length} Active):
              </label>
              <button
                type="button"
                onClick={() => {
                  setSelectedPermissions(rolePermissionDefaults[adminRole] || []);
                }}
                disabled={loadingPermissionDefaults || !!permissionDefaultsError}
                className="text-[11px] text-orange-400 hover:text-orange-300 font-bold underline"
              >
                Reset to Role Defaults
              </button>
            </div>

            {loadingPermissionDefaults ? <p className="text-xs text-zinc-400">Loading canonical backend role permissions…</p> : permissionDefaultsError ? <p className="text-xs text-red-400">{permissionDefaultsError}</p> : <div className="grid grid-cols-1 md:grid-cols-2 gap-2 max-h-48 overflow-y-auto pr-1">
              {AVAILABLE_PERMISSIONS.map((perm) => {
                const isSelected = selectedPermissions.includes(perm.id);
                return (
                  <div
                    key={perm.id}
                    onClick={() => togglePermission(perm.id)}
                    className={`p-2.5 rounded-xl border cursor-pointer transition-all flex items-start gap-2.5 ${isSelected
                      ? 'bg-orange-950/20 border-orange-500/40 text-white'
                      : 'bg-zinc-900/60 border-zinc-800 text-zinc-400 hover:bg-zinc-800'
                      }`}
                  >
                    <div className="mt-0.5 text-orange-400 shrink-0">
                      {isSelected ? <CheckSquare size={15} /> : <Square size={15} />}
                    </div>
                    <div>
                      <div className="text-xs font-bold text-zinc-200">{perm.name}</div>
                      <div className="text-[10px] text-zinc-400 leading-tight mt-0.5">{perm.desc}</div>
                    </div>
                  </div>
                );
              })}
            </div>}
          </div> : <p className="rounded-xl border border-zinc-800 bg-zinc-900/60 p-3 text-xs text-zinc-400">This account will receive the selected backend role defaults. Custom permissions can only be assigned by a Platform Owner.</p>}

          {/* Footer Submit */}
          <div className="pt-4 border-t border-zinc-800 flex items-center justify-end gap-3">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2.5 bg-zinc-900 hover:bg-zinc-800 text-zinc-300 rounded-xl text-xs font-bold"
            >
              Cancel
            </button>

            <button
              type="submit"
              disabled={submitting || (isPlatformOwner && loadingPermissionDefaults)}
              className="px-6 py-2.5 bg-gradient-to-r from-orange-600 to-amber-600 hover:from-orange-500 hover:to-amber-500 text-white rounded-xl text-xs font-black shadow-lg shadow-orange-600/20 transition-all flex items-center gap-1.5"
            >
              {submitting ? 'Creating Account...' : 'Provision Admin Account'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
