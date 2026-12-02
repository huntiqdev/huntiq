'use client';

import { useState, useEffect, useCallback } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import {
  KeyRound,
  CheckCircle2,
  XCircle,
  RefreshCw,
  Search,
  Phone,
  ShieldCheck,
  Clock,
  Copy,
  Check,
  AlertCircle,
  Filter,
  DollarSign,
  UserCheck,
  TrendingUp,
  Tag,
  ArrowRight,
  ShieldAlert,
  Unlock,
} from 'lucide-react';

interface OTPLogItem {
  id: number;
  phone: string;
  email?: string;
  code_encrypted?: string;
  plain_code?: string;
  code?: string;
  purpose: string;
  user_type: string;
  attempts: number;
  is_verified: boolean;
  expires_at: string;
  created_at: string;
}

interface FeePaymentClaim {
  product_id: number;
  seller_id: number;
  seller_name: string;
  seller_phone: string;
  title: string;
  price: number;
  listing_fee: number;
  payment_reference: string;
  payment_method: string;
  submitted_at: string;
}

interface UpgradeRequest {
  id: number;
  user_id: number;
  user_name?: string;
  user_phone?: string;
  business_name?: string;
  from_tier: string;
  requested_tier: string;
  amount?: number;
  payment_reference?: string;
  status: string;
  created_at: string;
}

export default function AdminDevApprovalsPage() {
  const { user } = useAuth();
  const [activeTab, setActiveTab] = useState<'otp' | 'listing_fees' | 'seller_upgrades' | 'buyer_upgrades'>('otp');

  // ── OTP State ──
  const [otpLogs, setOtpLogs] = useState<OTPLogItem[]>([]);
  const [loadingOtp, setLoadingOtp] = useState(false);
  const [otpSearchPhone, setOtpSearchPhone] = useState('');
  const [otpStatusFilter, setOtpStatusFilter] = useState<'all' | 'pending' | 'verified' | 'expired'>('all');
  const [copiedOtpId, setCopiedOtpId] = useState<number | null>(null);
  const [unblockingPhone, setUnblockingPhone] = useState<string | null>(null);

  // ── Manual Payment Approvals State ──
  const [feeClaims, setFeeClaims] = useState<FeePaymentClaim[]>([]);
  const [loadingFees, setLoadingFees] = useState(false);
  const [sellerUpgrades, setSellerUpgrades] = useState<UpgradeRequest[]>([]);
  const [buyerUpgrades, setBuyerUpgrades] = useState<UpgradeRequest[]>([]);
  const [loadingUpgrades, setLoadingUpgrades] = useState(false);
  const [actionInProgress, setActionInProgress] = useState<number | null>(null);

  // ── Feedback alerts ──
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');

  const flashSuccess = (msg: string) => {
    setSuccessMsg(msg);
    setTimeout(() => setSuccessMsg(''), 4000);
  };

  const flashError = (msg: string) => {
    setErrorMsg(msg);
    setTimeout(() => setErrorMsg(''), 5000);
  };

  // ─────────────────────────────────────────────────────────────
  // 1. Fetch OTP Records
  // ─────────────────────────────────────────────────────────────
  const fetchOTPs = useCallback(async () => {
    if (!user?.token) return;
    setLoadingOtp(true);
    try {
      const params: Record<string, string> = { limit: '100' };
      if (otpSearchPhone.trim()) params.phone = otpSearchPhone.trim();
      if (otpStatusFilter !== 'all') params.status = otpStatusFilter;

      const res = await api.adminGetOTPLogs(params, user.token);
      setOtpLogs(res?.logs || []);
    } catch (err: any) {
      console.error('Failed to load OTP records', err);
      flashError(err.message || 'Failed to load OTP records');
    } finally {
      setLoadingOtp(false);
    }
  }, [user, otpSearchPhone, otpStatusFilter]);

  // ─────────────────────────────────────────────────────────────
  // 2. Fetch Listing Fee Payments
  // ─────────────────────────────────────────────────────────────
  const fetchFeeClaims = useCallback(async () => {
    if (!user?.token) return;
    setLoadingFees(true);
    try {
      const res = await api.adminGetPendingFeePayments(user.token);
      setFeeClaims(res || []);
    } catch (err: any) {
      console.error('Failed to load listing fees', err);
      flashError(err.message || 'Failed to load listing fees');
    } finally {
      setLoadingFees(false);
    }
  }, [user]);

  // ─────────────────────────────────────────────────────────────
  // 3. Fetch Tier Upgrade Payments
  // ─────────────────────────────────────────────────────────────
  const fetchUpgrades = useCallback(async () => {
    if (!user?.token) return;
    setLoadingUpgrades(true);
    try {
      const [sRes, bRes] = await Promise.allSettled([
        api.adminListUpgradeRequests('pending', user.token),
        api.adminListBuyerUpgradeRequests('pending', user.token),
      ]);
      if (sRes.status === 'fulfilled') {
        setSellerUpgrades(sRes.value || []);
      }
      if (bRes.status === 'fulfilled') {
        const val: any = bRes.value;
        setBuyerUpgrades(Array.isArray(val) ? val : (val?.requests || []));
      }
    } catch (err: any) {
      console.error('Failed to load tier upgrades', err);
      flashError(err.message || 'Failed to load tier upgrades');
    } finally {
      setLoadingUpgrades(false);
    }
  }, [user]);

  // Initial load
  useEffect(() => {
    if (activeTab === 'otp') {
      fetchOTPs();
    } else if (activeTab === 'listing_fees') {
      fetchFeeClaims();
    } else {
      fetchUpgrades();
    }
  }, [activeTab, fetchOTPs, fetchFeeClaims, fetchUpgrades]);

  // ── Actions ──

  const copyCode = (code: string, id: number) => {
    navigator.clipboard.writeText(code);
    setCopiedOtpId(id);
    setTimeout(() => setCopiedOtpId(null), 2000);
  };

  const handleUnblockPhone = async (phone: string) => {
    if (!user?.token) return;
    setUnblockingPhone(phone);
    try {
      const res = await fetch(`/api/dev/otp/unblock?phone=${encodeURIComponent(phone)}`, { credentials: 'include' });
      if (res.ok) {
        flashSuccess(`Phone ${phone} successfully unblocked.`);
        fetchOTPs();
      } else {
        const data = await res.json().catch(() => ({}));
        flashError(data.error || 'Failed to unblock phone');
      }
    } catch (err: any) {
      flashError(err.message || 'Network error unblocking phone');
    } finally {
      setUnblockingPhone(null);
    }
  };

  const handleVerifyFee = async (productId: number) => {
    if (!user?.token) return;
    setActionInProgress(productId);
    try {
      await api.adminVerifyFeePayment(productId, user.token);
      flashSuccess(`Listing fee approved for Product #${productId}! Listing is now LIVE.`);
      setFeeClaims((prev) => prev.filter((c) => c.product_id !== productId));
    } catch (err: any) {
      flashError(err.message || 'Failed to verify fee payment');
    } finally {
      setActionInProgress(null);
    }
  };

  const handleRejectFee = async (productId: number) => {
    if (!user?.token) return;
    const reason = prompt('Reason for rejecting fee payment:');
    if (!reason) return;
    setActionInProgress(productId);
    try {
      await api.adminRejectFeePayment(productId, reason, user.token);
      flashSuccess(`Listing fee payment claim #${productId} rejected.`);
      setFeeClaims((prev) => prev.filter((c) => c.product_id !== productId));
    } catch (err: any) {
      flashError(err.message || 'Failed to reject fee payment');
    } finally {
      setActionInProgress(null);
    }
  };

  const handleApproveSellerUpgrade = async (id: number) => {
    if (!user?.token) return;
    setActionInProgress(id);
    try {
      await api.adminApproveUpgrade(id, user.token);
      flashSuccess(`Seller upgrade request #${id} approved!`);
      setSellerUpgrades((prev) => prev.filter((u) => u.id !== id));
    } catch (err: any) {
      flashError(err.message || 'Failed to approve upgrade');
    } finally {
      setActionInProgress(null);
    }
  };

  const handleRejectSellerUpgrade = async (id: number) => {
    if (!user?.token) return;
    const reason = prompt('Rejection reason:');
    if (!reason) return;
    setActionInProgress(id);
    try {
      await api.adminRejectUpgrade(id, reason, user.token);
      flashSuccess(`Seller upgrade request #${id} rejected.`);
      setSellerUpgrades((prev) => prev.filter((u) => u.id !== id));
    } catch (err: any) {
      flashError(err.message || 'Failed to reject upgrade');
    } finally {
      setActionInProgress(null);
    }
  };

  const handleApproveBuyerUpgrade = async (id: number) => {
    if (!user?.token) return;
    setActionInProgress(id);
    try {
      await api.adminApproveBuyerUpgrade(id, user.token);
      flashSuccess(`Buyer upgrade request #${id} approved!`);
      setBuyerUpgrades((prev) => prev.filter((u) => u.id !== id));
    } catch (err: any) {
      flashError(err.message || 'Failed to approve buyer upgrade');
    } finally {
      setActionInProgress(null);
    }
  };

  return (
    <div className="space-y-6 max-w-7xl mx-auto pb-12">
      {/* Top Banner */}
      <div className="bg-gradient-to-r from-amber-500/10 via-zinc-900 to-emerald-500/10 border border-amber-500/20 rounded-2xl p-6 shadow-xl">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-2 text-amber-400 font-semibold text-xs tracking-wider uppercase mb-1">
              <ShieldCheck className="w-4 h-4 text-amber-400" />
              <span>Development & Manual Operations Station</span>
            </div>
            <h1 className="text-2xl font-bold text-white tracking-tight">
              OTP Codes & Manual Payment Approvals
            </h1>
            <p className="text-sm text-zinc-400 mt-1 max-w-2xl">
              Inspect active registration OTP codes for dev testing and manually review, approve, or reject seller listing fees and membership upgrade payments.
            </p>
          </div>

          <div className="flex items-center gap-3">
            <button
              onClick={() => {
                if (activeTab === 'otp') fetchOTPs();
                else if (activeTab === 'listing_fees') fetchFeeClaims();
                else fetchUpgrades();
              }}
              className="inline-flex items-center gap-2 px-4 py-2.5 bg-zinc-800 hover:bg-zinc-700 text-zinc-200 text-sm font-medium rounded-xl border border-zinc-700 shadow transition-colors"
            >
              <RefreshCw className="w-4 h-4" />
              <span>Refresh</span>
            </button>
          </div>
        </div>
      </div>

      {/* Flash Messages */}
      {successMsg && (
        <div className="p-4 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-400 text-sm font-medium flex items-center gap-3 animate-in fade-in">
          <CheckCircle2 className="w-5 h-5 flex-shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}
      {errorMsg && (
        <div className="p-4 rounded-xl bg-red-500/15 border border-red-500/30 text-red-400 text-sm font-medium flex items-center gap-3 animate-in fade-in">
          <AlertCircle className="w-5 h-5 flex-shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}

      {/* Navigation Tabs */}
      <div className="flex flex-wrap items-center gap-2 border-b border-zinc-800 pb-3">
        <button
          onClick={() => setActiveTab('otp')}
          className={`flex items-center gap-2 px-4 py-2.5 rounded-xl font-medium text-sm transition-all ${
            activeTab === 'otp'
              ? 'bg-amber-500 text-zinc-950 shadow-lg shadow-amber-500/20 font-semibold'
              : 'bg-zinc-900/60 text-zinc-400 hover:text-white hover:bg-zinc-800 border border-zinc-800'
          }`}
        >
          <KeyRound className="w-4 h-4" />
          <span>Registration & Login OTPs</span>
          {otpLogs.length > 0 && (
            <span className={`text-xs px-2 py-0.5 rounded-full ${activeTab === 'otp' ? 'bg-amber-600/30 text-zinc-950 font-bold' : 'bg-zinc-800 text-zinc-400'}`}>
              {otpLogs.length}
            </span>
          )}
        </button>

        <button
          onClick={() => setActiveTab('listing_fees')}
          className={`flex items-center gap-2 px-4 py-2.5 rounded-xl font-medium text-sm transition-all ${
            activeTab === 'listing_fees'
              ? 'bg-emerald-500 text-zinc-950 shadow-lg shadow-emerald-500/20 font-semibold'
              : 'bg-zinc-900/60 text-zinc-400 hover:text-white hover:bg-zinc-800 border border-zinc-800'
          }`}
        >
          <Tag className="w-4 h-4" />
          <span>Listing Fee Approvals</span>
          {feeClaims.length > 0 && (
            <span className={`text-xs px-2 py-0.5 rounded-full ${activeTab === 'listing_fees' ? 'bg-emerald-600/30 text-zinc-950 font-bold' : 'bg-emerald-500/20 text-emerald-400'}`}>
              {feeClaims.length}
            </span>
          )}
        </button>

        <button
          onClick={() => setActiveTab('seller_upgrades')}
          className={`flex items-center gap-2 px-4 py-2.5 rounded-xl font-medium text-sm transition-all ${
            activeTab === 'seller_upgrades'
              ? 'bg-blue-500 text-white shadow-lg shadow-blue-500/20 font-semibold'
              : 'bg-zinc-900/60 text-zinc-400 hover:text-white hover:bg-zinc-800 border border-zinc-800'
          }`}
        >
          <TrendingUp className="w-4 h-4" />
          <span>Seller Tier Upgrades</span>
          {sellerUpgrades.length > 0 && (
            <span className={`text-xs px-2 py-0.5 rounded-full ${activeTab === 'seller_upgrades' ? 'bg-blue-600/40 text-white font-bold' : 'bg-blue-500/20 text-blue-400'}`}>
              {sellerUpgrades.length}
            </span>
          )}
        </button>

        <button
          onClick={() => setActiveTab('buyer_upgrades')}
          className={`flex items-center gap-2 px-4 py-2.5 rounded-xl font-medium text-sm transition-all ${
            activeTab === 'buyer_upgrades'
              ? 'bg-purple-500 text-white shadow-lg shadow-purple-500/20 font-semibold'
              : 'bg-zinc-900/60 text-zinc-400 hover:text-white hover:bg-zinc-800 border border-zinc-800'
          }`}
        >
          <UserCheck className="w-4 h-4" />
          <span>Buyer Tier Upgrades</span>
          {buyerUpgrades.length > 0 && (
            <span className={`text-xs px-2 py-0.5 rounded-full ${activeTab === 'buyer_upgrades' ? 'bg-purple-600/40 text-white font-bold' : 'bg-purple-500/20 text-purple-400'}`}>
              {buyerUpgrades.length}
            </span>
          )}
        </button>
      </div>

      {/* ─────────────────────────────────────────────────────────────
          TAB 1: OTP CODES VIEWER
         ───────────────────────────────────────────────────────────── */}
      {activeTab === 'otp' && (
        <div className="space-y-4">
          {/* Filter Bar */}
          <div className="flex flex-col sm:flex-row items-center gap-3 bg-zinc-900/50 p-3.5 rounded-xl border border-zinc-800">
            <div className="relative flex-1 w-full">
              <Search className="w-4 h-4 text-zinc-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                type="text"
                placeholder="Search by phone number (e.g. 0911...)..."
                value={otpSearchPhone}
                onChange={(e) => setOtpSearchPhone(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && fetchOTPs()}
                className="w-full bg-zinc-950 border border-zinc-800 rounded-lg pl-10 pr-4 py-2 text-sm text-white placeholder-zinc-500 focus:outline-none focus:border-amber-500 transition-colors"
              />
            </div>

            <div className="flex items-center gap-2 w-full sm:w-auto">
              <Filter className="w-4 h-4 text-zinc-500 ml-1" />
              <select
                value={otpStatusFilter}
                onChange={(e) => setOtpStatusFilter(e.target.value as any)}
                className="bg-zinc-950 border border-zinc-800 rounded-lg px-3 py-2 text-sm text-zinc-300 focus:outline-none focus:border-amber-500"
              >
                <option value="all">All Statuses</option>
                <option value="pending">Pending (Active)</option>
                <option value="verified">Verified</option>
                <option value="expired">Expired</option>
              </select>

              <button
                onClick={fetchOTPs}
                className="px-4 py-2 bg-amber-500 hover:bg-amber-600 text-zinc-950 font-semibold text-sm rounded-lg transition-colors shadow"
              >
                Search
              </button>
            </div>
          </div>

          {/* OTP Table */}
          <div className="bg-zinc-900/60 rounded-xl border border-zinc-800 overflow-hidden shadow-lg">
            {loadingOtp ? (
              <div className="p-12 flex flex-col items-center justify-center gap-3 text-zinc-400">
                <Spinner className="w-7 h-7 text-amber-500" />
                <span className="text-sm">Fetching OTP logs...</span>
              </div>
            ) : otpLogs.length === 0 ? (
              <div className="p-12 text-center text-zinc-400">
                <KeyRound className="w-10 h-10 text-zinc-600 mx-auto mb-2 opacity-50" />
                <p className="font-medium text-zinc-300">No OTP codes found</p>
                <p className="text-xs text-zinc-500 mt-1">
                  Trigger an OTP from register or login page to inspect active codes.
                </p>
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse text-sm">
                  <thead>
                    <tr className="border-b border-zinc-800 bg-zinc-950/60 text-zinc-400 text-xs uppercase font-medium">
                      <th className="py-3 px-4">Phone / User</th>
                      <th className="py-3 px-4">OTP Code (Dev Peek)</th>
                      <th className="py-3 px-4">Purpose</th>
                      <th className="py-3 px-4">Role</th>
                      <th className="py-3 px-4">Status</th>
                      <th className="py-3 px-4">Expires</th>
                      <th className="py-3 px-4 text-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-800/60 text-zinc-300">
                    {otpLogs.map((log) => {
                      const displayCode = log.plain_code || log.code || '******';
                      const isExpired = new Date(log.expires_at) < new Date();
                      return (
                        <tr key={log.id} className="hover:bg-zinc-800/30 transition-colors">
                          <td className="py-3 px-4 font-mono font-medium text-white">
                            <div className="flex items-center gap-2">
                              <Phone className="w-3.5 h-3.5 text-zinc-500" />
                              <span>{log.phone}</span>
                            </div>
                            {log.email && (
                              <span className="text-xs text-zinc-500 block">{log.email}</span>
                            )}
                          </td>

                          <td className="py-3 px-4">
                            <div className="inline-flex items-center gap-2 bg-amber-500/10 border border-amber-500/30 px-3 py-1.5 rounded-lg">
                              <span className="font-mono text-base font-bold text-amber-400 tracking-wider">
                                {displayCode}
                              </span>
                              <button
                                onClick={() => copyCode(displayCode, log.id)}
                                title="Copy OTP code"
                                className="text-zinc-400 hover:text-white transition-colors p-1"
                              >
                                {copiedOtpId === log.id ? (
                                  <Check className="w-3.5 h-3.5 text-emerald-400" />
                                ) : (
                                  <Copy className="w-3.5 h-3.5" />
                                )}
                              </button>
                            </div>
                          </td>

                          <td className="py-3 px-4">
                            <span className="capitalize px-2 py-0.5 rounded text-xs bg-zinc-800 text-zinc-300 border border-zinc-700">
                              {log.purpose}
                            </span>
                          </td>

                          <td className="py-3 px-4 text-xs capitalize text-zinc-400">
                            {log.user_type || 'user'}
                          </td>

                          <td className="py-3 px-4">
                            {log.is_verified ? (
                              <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                                <CheckCircle2 className="w-3 h-3" />
                                Verified
                              </span>
                            ) : isExpired ? (
                              <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium bg-zinc-800 text-zinc-400 border border-zinc-700">
                                <Clock className="w-3 h-3" />
                                Expired
                              </span>
                            ) : (
                              <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium bg-amber-500/10 text-amber-400 border border-amber-500/20">
                                <KeyRound className="w-3 h-3" />
                                Active (Pending)
                              </span>
                            )}
                          </td>

                          <td className="py-3 px-4 text-xs text-zinc-400 font-mono">
                            {new Date(log.expires_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                          </td>

                          <td className="py-3 px-4 text-right">
                            <button
                              onClick={() => handleUnblockPhone(log.phone)}
                              disabled={unblockingPhone === log.phone}
                              title="Reset 5-attempt rate limit and unblock phone"
                              className="inline-flex items-center gap-1 text-xs px-2.5 py-1 bg-zinc-800 hover:bg-zinc-700 text-zinc-300 rounded border border-zinc-700 transition-colors"
                            >
                              <Unlock className="w-3 h-3 text-zinc-400" />
                              <span>{unblockingPhone === log.phone ? 'Resetting...' : 'Reset Limit'}</span>
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      )}

      {/* ─────────────────────────────────────────────────────────────
          TAB 2: LISTING FEE APPROVALS
         ───────────────────────────────────────────────────────────── */}
      {activeTab === 'listing_fees' && (
        <div className="space-y-4">
          <div className="bg-zinc-900/60 rounded-xl border border-zinc-800 overflow-hidden shadow-lg">
            {loadingFees ? (
              <div className="p-12 flex flex-col items-center justify-center gap-3 text-zinc-400">
                <Spinner className="w-7 h-7 text-emerald-500" />
                <span className="text-sm">Fetching pending listing fee claims...</span>
              </div>
            ) : feeClaims.length === 0 ? (
              <div className="p-12 text-center text-zinc-400">
                <CheckCircle2 className="w-10 h-10 text-emerald-500 mx-auto mb-2 opacity-60" />
                <p className="font-medium text-zinc-300">No pending listing fee payments</p>
                <p className="text-xs text-zinc-500 mt-1">
                  All seller listing fee claims have been verified and processed.
                </p>
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse text-sm">
                  <thead>
                    <tr className="border-b border-zinc-800 bg-zinc-950/60 text-zinc-400 text-xs uppercase font-medium">
                      <th className="py-3 px-4">Product ID / Title</th>
                      <th className="py-3 px-4">Seller</th>
                      <th className="py-3 px-4">Product Price</th>
                      <th className="py-3 px-4">Fee Required</th>
                      <th className="py-3 px-4">Payment Ref</th>
                      <th className="py-3 px-4">Submitted</th>
                      <th className="py-3 px-4 text-right">Approve / Reject</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-800/60 text-zinc-300">
                    {feeClaims.map((claim) => (
                      <tr key={claim.product_id} className="hover:bg-zinc-800/30 transition-colors">
                        <td className="py-3 px-4">
                          <span className="font-mono text-xs text-zinc-500 block">#{claim.product_id}</span>
                          <span className="font-medium text-white line-clamp-1">{claim.title}</span>
                        </td>

                        <td className="py-3 px-4">
                          <span className="font-medium text-zinc-200 block">{claim.seller_name || `Seller #${claim.seller_id}`}</span>
                          <span className="text-xs text-zinc-500 font-mono">{claim.seller_phone}</span>
                        </td>

                        <td className="py-3 px-4 font-mono font-medium text-zinc-300">
                          {Number(claim.price).toLocaleString()} ETB
                        </td>

                        <td className="py-3 px-4 font-mono font-semibold text-emerald-400">
                          {Number(claim.listing_fee).toLocaleString()} ETB
                        </td>

                        <td className="py-3 px-4">
                          <div className="inline-flex items-center gap-1.5 px-2.5 py-1 bg-zinc-950 rounded border border-zinc-800 font-mono text-xs text-amber-300">
                            <span>{claim.payment_reference || 'MANUAL-PENDING'}</span>
                          </div>
                          {claim.payment_method && (
                            <span className="text-[10px] uppercase text-zinc-500 block mt-0.5 font-semibold">
                              {claim.payment_method}
                            </span>
                          )}
                        </td>

                        <td className="py-3 px-4 text-xs text-zinc-400">
                          {new Date(claim.submitted_at).toLocaleDateString()}
                        </td>

                        <td className="py-3 px-4 text-right">
                          <div className="flex items-center justify-end gap-2">
                            <button
                              onClick={() => handleVerifyFee(claim.product_id)}
                              disabled={actionInProgress === claim.product_id}
                              className="px-3 py-1.5 bg-emerald-500 hover:bg-emerald-600 text-zinc-950 font-semibold text-xs rounded-lg transition-colors shadow flex items-center gap-1"
                            >
                              <CheckCircle2 className="w-3.5 h-3.5" />
                              <span>Verify & Approve</span>
                            </button>

                            <button
                              onClick={() => handleRejectFee(claim.product_id)}
                              disabled={actionInProgress === claim.product_id}
                              className="px-3 py-1.5 bg-zinc-800 hover:bg-red-500/20 text-zinc-300 hover:text-red-400 border border-zinc-700 hover:border-red-500/30 text-xs rounded-lg transition-colors flex items-center gap-1"
                            >
                              <XCircle className="w-3.5 h-3.5" />
                              <span>Reject</span>
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      )}

      {/* ─────────────────────────────────────────────────────────────
          TAB 3: SELLER TIER UPGRADE APPROVALS
         ───────────────────────────────────────────────────────────── */}
      {activeTab === 'seller_upgrades' && (
        <div className="space-y-4">
          <div className="bg-zinc-900/60 rounded-xl border border-zinc-800 overflow-hidden shadow-lg">
            {loadingUpgrades ? (
              <div className="p-12 flex flex-col items-center justify-center gap-3 text-zinc-400">
                <Spinner className="w-7 h-7 text-blue-500" />
                <span className="text-sm">Fetching seller upgrade requests...</span>
              </div>
            ) : sellerUpgrades.length === 0 ? (
              <div className="p-12 text-center text-zinc-400">
                <CheckCircle2 className="w-10 h-10 text-blue-500 mx-auto mb-2 opacity-60" />
                <p className="font-medium text-zinc-300">No pending seller upgrades</p>
                <p className="text-xs text-zinc-500 mt-1">
                  All seller tier subscription requests have been approved.
                </p>
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse text-sm">
                  <thead>
                    <tr className="border-b border-zinc-800 bg-zinc-950/60 text-zinc-400 text-xs uppercase font-medium">
                      <th className="py-3 px-4">Request #</th>
                      <th className="py-3 px-4">User / Business</th>
                      <th className="py-3 px-4">Current Tier</th>
                      <th className="py-3 px-4">Requested Tier</th>
                      <th className="py-3 px-4">Fee / Reference</th>
                      <th className="py-3 px-4">Submitted</th>
                      <th className="py-3 px-4 text-right">Approve / Reject</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-800/60 text-zinc-300">
                    {sellerUpgrades.map((req) => (
                      <tr key={req.id} className="hover:bg-zinc-800/30 transition-colors">
                        <td className="py-3 px-4 font-mono font-medium text-zinc-400">
                          #{req.id}
                        </td>

                        <td className="py-3 px-4">
                          <span className="font-medium text-white block">{req.user_name || req.business_name || `User #${req.user_id}`}</span>
                          <span className="text-xs text-zinc-500 font-mono">{req.user_phone}</span>
                        </td>

                        <td className="py-3 px-4">
                          <span className="capitalize px-2 py-0.5 rounded text-xs bg-zinc-800 text-zinc-400 border border-zinc-700">
                            {req.from_tier}
                          </span>
                        </td>

                        <td className="py-3 px-4">
                          <span className="capitalize px-2.5 py-1 rounded-md text-xs font-semibold bg-blue-500/15 text-blue-400 border border-blue-500/30">
                            {req.requested_tier}
                          </span>
                        </td>

                        <td className="py-3 px-4">
                          <span className="font-mono text-emerald-400 font-semibold block">
                            {req.amount ? `${Number(req.amount).toLocaleString()} ETB` : 'Paid / Manual'}
                          </span>
                          <span className="font-mono text-xs text-zinc-500">
                            {req.payment_reference || 'REF-VERIFIED'}
                          </span>
                        </td>

                        <td className="py-3 px-4 text-xs text-zinc-400">
                          {new Date(req.created_at).toLocaleDateString()}
                        </td>

                        <td className="py-3 px-4 text-right">
                          <div className="flex items-center justify-end gap-2">
                            <button
                              onClick={() => handleApproveSellerUpgrade(req.id)}
                              disabled={actionInProgress === req.id}
                              className="px-3 py-1.5 bg-blue-500 hover:bg-blue-600 text-white font-semibold text-xs rounded-lg transition-colors shadow flex items-center gap-1"
                            >
                              <CheckCircle2 className="w-3.5 h-3.5" />
                              <span>Approve</span>
                            </button>

                            <button
                              onClick={() => handleRejectSellerUpgrade(req.id)}
                              disabled={actionInProgress === req.id}
                              className="px-3 py-1.5 bg-zinc-800 hover:bg-red-500/20 text-zinc-300 hover:text-red-400 border border-zinc-700 hover:border-red-500/30 text-xs rounded-lg transition-colors flex items-center gap-1"
                            >
                              <XCircle className="w-3.5 h-3.5" />
                              <span>Reject</span>
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      )}

      {/* ─────────────────────────────────────────────────────────────
          TAB 4: BUYER TIER UPGRADE APPROVALS
         ───────────────────────────────────────────────────────────── */}
      {activeTab === 'buyer_upgrades' && (
        <div className="space-y-4">
          <div className="bg-zinc-900/60 rounded-xl border border-zinc-800 overflow-hidden shadow-lg">
            {loadingUpgrades ? (
              <div className="p-12 flex flex-col items-center justify-center gap-3 text-zinc-400">
                <Spinner className="w-7 h-7 text-purple-500" />
                <span className="text-sm">Fetching buyer upgrade requests...</span>
              </div>
            ) : buyerUpgrades.length === 0 ? (
              <div className="p-12 text-center text-zinc-400">
                <CheckCircle2 className="w-10 h-10 text-purple-500 mx-auto mb-2 opacity-60" />
                <p className="font-medium text-zinc-300">No pending buyer upgrades</p>
                <p className="text-xs text-zinc-500 mt-1">
                  All buyer VIP tier upgrade requests have been approved.
                </p>
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse text-sm">
                  <thead>
                    <tr className="border-b border-zinc-800 bg-zinc-950/60 text-zinc-400 text-xs uppercase font-medium">
                      <th className="py-3 px-4">Request #</th>
                      <th className="py-3 px-4">Buyer ID</th>
                      <th className="py-3 px-4">Current Tier</th>
                      <th className="py-3 px-4">Requested VIP Tier</th>
                      <th className="py-3 px-4">Amount / Reference</th>
                      <th className="py-3 px-4">Submitted</th>
                      <th className="py-3 px-4 text-right">Approve</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-800/60 text-zinc-300">
                    {buyerUpgrades.map((req) => (
                      <tr key={req.id} className="hover:bg-zinc-800/30 transition-colors">
                        <td className="py-3 px-4 font-mono font-medium text-zinc-400">
                          #{req.id}
                        </td>

                        <td className="py-3 px-4 font-medium text-white">
                          Buyer #{req.user_id}
                        </td>

                        <td className="py-3 px-4">
                          <span className="capitalize px-2 py-0.5 rounded text-xs bg-zinc-800 text-zinc-400 border border-zinc-700">
                            {req.from_tier || 'regular'}
                          </span>
                        </td>

                        <td className="py-3 px-4">
                          <span className="capitalize px-2.5 py-1 rounded-md text-xs font-semibold bg-purple-500/15 text-purple-400 border border-purple-500/30">
                            {req.requested_tier}
                          </span>
                        </td>

                        <td className="py-3 px-4">
                          <span className="font-mono text-emerald-400 font-semibold block">
                            {req.amount ? `${Number(req.amount).toLocaleString()} ETB` : 'Paid'}
                          </span>
                        </td>

                        <td className="py-3 px-4 text-xs text-zinc-400">
                          {new Date(req.created_at).toLocaleDateString()}
                        </td>

                        <td className="py-3 px-4 text-right">
                          <button
                            onClick={() => handleApproveBuyerUpgrade(req.id)}
                            disabled={actionInProgress === req.id}
                            className="px-3.5 py-1.5 bg-purple-500 hover:bg-purple-600 text-white font-semibold text-xs rounded-lg transition-colors shadow flex items-center gap-1 ml-auto"
                          >
                            <CheckCircle2 className="w-3.5 h-3.5" />
                            <span>Approve VIP</span>
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
