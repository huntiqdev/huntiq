'use client';

import { useState, useEffect, useCallback, type FormEvent } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import {
  CheckCircle2,
  XCircle,
  RefreshCw,
  ShieldCheck,
  AlertCircle,
  UserCheck,
  TrendingUp,
  Tag,
} from 'lucide-react';
import type { AdminApprovalPolicy, AdminApprovalRequest } from '@/lib/api/admin';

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

export default function AdminApprovalsPage() {
  const { user, hasAdminPermission } = useAuth();
  const [activeTab, setActiveTab] = useState<'high_risk' | 'listing_fees' | 'seller_upgrades' | 'buyer_upgrades'>('high_risk');

  // ── Manual Payment Approvals State ──
  const [feeClaims, setFeeClaims] = useState<FeePaymentClaim[]>([]);
  const [loadingFees, setLoadingFees] = useState(false);
  const [sellerUpgrades, setSellerUpgrades] = useState<UpgradeRequest[]>([]);
  const [buyerUpgrades, setBuyerUpgrades] = useState<UpgradeRequest[]>([]);
  const [loadingUpgrades, setLoadingUpgrades] = useState(false);
  const [actionInProgress, setActionInProgress] = useState<number | null>(null);
  const [approvalPolicies, setApprovalPolicies] = useState<AdminApprovalPolicy[]>([]);
  const [approvalRequests, setApprovalRequests] = useState<AdminApprovalRequest[]>([]);
  const [loadingApprovals, setLoadingApprovals] = useState(false);
  const [approvalStatus, setApprovalStatus] = useState('pending');
  const [selectedAction, setSelectedAction] = useState('');
  const [targetId, setTargetId] = useState('');
  const [requestReason, setRequestReason] = useState('');
  const [evidenceReference, setEvidenceReference] = useState('');
  const [creatingApproval, setCreatingApproval] = useState(false);
  const [decisionDraft, setDecisionDraft] = useState<{ requestId: number; decision: 'approve' | 'reject' } | null>(null);
  const [decisionReason, setDecisionReason] = useState('');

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
  // 1. Fetch Listing Fee Payments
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
  // 2. Fetch Tier Upgrade Payments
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

  const fetchApprovals = useCallback(async () => {
    if (!user?.token) return;
    setLoadingApprovals(true);
    try {
      const [policies, requests] = await Promise.all([
        api.adminListApprovalPolicies(user.token),
        api.adminListApprovalRequests(approvalStatus, user.token),
      ]);
      setApprovalPolicies(policies);
      setApprovalRequests(requests);
      setSelectedAction((current) => current || policies.find((policy) => policy.can_request)?.action_key || '');
    } catch (err: any) {
      flashError(err.message || 'Failed to load approval requests');
    } finally {
      setLoadingApprovals(false);
    }
  }, [approvalStatus, user]);

  // Initial load
  useEffect(() => {
    if (activeTab === 'high_risk') {
      fetchApprovals();
    } else if (activeTab === 'listing_fees') {
      fetchFeeClaims();
    } else {
      fetchUpgrades();
    }
  }, [activeTab, fetchApprovals, fetchFeeClaims, fetchUpgrades]);

  const handleCreateApproval = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!user?.token || !selectedAction) return;
    setCreatingApproval(true);
    try {
      await api.adminCreateApprovalRequest({
        action_key: selectedAction,
        target_id: targetId,
        reason: requestReason,
        evidence: evidenceReference.trim() ? [evidenceReference.trim()] : [],
        idempotency_key: crypto.randomUUID(),
      }, user.token);
      setTargetId('');
      setRequestReason('');
      setEvidenceReference('');
      flashSuccess('Approval request submitted. Its recorded state is confirmed by the server.');
      await fetchApprovals();
    } catch (err: any) {
      flashError(err.message || 'Failed to submit approval request');
    } finally {
      setCreatingApproval(false);
    }
  };

  const handleApprovalDecision = async (request: AdminApprovalRequest, decision: 'approve' | 'reject', reason: string) => {
    if (!user?.token) return;
    setActionInProgress(request.id);
    try {
      const updated = await api.adminDecideApprovalRequest(request.id, decision, reason.trim(), user.token);
      setApprovalRequests((current) => current.map((item) => item.id === updated.id ? updated : item));
      setDecisionDraft(null);
      setDecisionReason('');
      flashSuccess(`Request #${request.id} is now ${updated.status}.`);
    } catch (err: any) {
      flashError(err.message || 'Failed to record approval decision');
    } finally {
      setActionInProgress(null);
    }
  };

  // ── Actions ──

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
              <span>Finance & Governance</span>
            </div>
            <h1 className="text-2xl font-bold text-white tracking-tight">
              Administrative Approvals
            </h1>
            <p className="text-sm text-zinc-400 mt-1 max-w-2xl">
              Review domain queues and independent high-risk approval decisions. Each workflow is enforced by the backend.
            </p>
          </div>

          <div className="flex items-center gap-3">
            <button
              onClick={() => {
                if (activeTab === 'high_risk') fetchApprovals();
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
          onClick={() => setActiveTab('high_risk')}
          className={`flex items-center gap-2 px-4 py-2.5 rounded-xl font-medium text-sm transition-all ${
            activeTab === 'high_risk'
              ? 'bg-amber-400 text-zinc-950 shadow-lg shadow-amber-500/20 font-semibold'
              : 'bg-zinc-900/60 text-zinc-400 hover:text-white hover:bg-zinc-800 border border-zinc-800'
          }`}
        >
          <ShieldCheck className="w-4 h-4" />
          <span>High-risk approvals</span>
          {approvalRequests.filter((request) => request.status === 'pending').length > 0 && (
            <span className="text-xs px-2 py-0.5 rounded-full bg-black/10">
              {approvalRequests.filter((request) => request.status === 'pending').length}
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

      {activeTab === 'high_risk' && (
        <section className="space-y-5" aria-labelledby="high-risk-approvals-heading">
          <div className="rounded-2xl border border-amber-500/20 bg-amber-500/5 p-4 text-sm text-amber-100">
            These records capture independent approval decisions. An approved request does not itself execute a refund, financial adjustment, account restriction, or other target action.
          </div>

          {approvalPolicies.some((policy) => policy.can_request) && (
            <form onSubmit={handleCreateApproval} className="grid gap-4 rounded-2xl border border-zinc-800 bg-zinc-900/60 p-5 md:grid-cols-2">
              <div className="md:col-span-2">
                <h2 className="text-lg font-semibold text-white">Request a controlled action</h2>
                <p className="mt-1 text-sm text-zinc-400">The backend selects the risk level and required approver count from the active policy.</p>
              </div>
              <label className="space-y-1 text-sm text-zinc-300">
                <span>Action</span>
                <select required value={selectedAction} onChange={(event) => setSelectedAction(event.target.value)} className="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-white">
                  {approvalPolicies.filter((policy) => policy.can_request).map((policy) => (
                    <option key={policy.action_key} value={policy.action_key}>{policy.action_key.replaceAll('.', ' ')}</option>
                  ))}
                </select>
              </label>
              <label className="space-y-1 text-sm text-zinc-300">
                <span>Target type (set by policy)</span>
                <span className="block rounded-lg border border-zinc-800 bg-zinc-950 px-3 py-2 text-zinc-400">{approvalPolicies.find((policy) => policy.action_key === selectedAction)?.target_type || 'Select an action'}</span>
              </label>
              <label className="space-y-1 text-sm text-zinc-300">
                <span>Target reference</span>
                <input required maxLength={160} value={targetId} onChange={(event) => setTargetId(event.target.value)} placeholder="Internal record ID" className="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-white placeholder:text-zinc-600" />
              </label>
              <label className="space-y-1 text-sm text-zinc-300">
                <span>Evidence reference (optional)</span>
                <input maxLength={500} value={evidenceReference} onChange={(event) => setEvidenceReference(event.target.value)} placeholder="Secure document or case reference" className="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-white placeholder:text-zinc-600" />
              </label>
              <label className="space-y-1 text-sm text-zinc-300 md:col-span-2">
                <span>Reason</span>
                <textarea required minLength={5} maxLength={2000} rows={3} value={requestReason} onChange={(event) => setRequestReason(event.target.value)} className="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-white" />
              </label>
              <div className="md:col-span-2">
                <button disabled={creatingApproval || !selectedAction} className="rounded-lg bg-amber-400 px-4 py-2 font-semibold text-zinc-950 disabled:cursor-not-allowed disabled:opacity-50">
                  {creatingApproval ? 'Submitting…' : 'Submit approval request'}
                </button>
              </div>
            </form>
          )}

          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 id="high-risk-approvals-heading" className="text-lg font-semibold text-white">Approval history</h2>
            <label className="flex items-center gap-2 text-sm text-zinc-400">
              Status
              <select value={approvalStatus} onChange={(event) => setApprovalStatus(event.target.value)} className="rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-white">
                <option value="pending">Pending</option>
                <option value="approved">Approved</option>
                <option value="rejected">Rejected</option>
                <option value="">All</option>
                <option value="consumed">Consumed</option>
              </select>
            </label>
          </div>

          {loadingApprovals ? (
            <div className="flex items-center justify-center gap-3 rounded-xl border border-zinc-800 bg-zinc-900/60 p-10 text-zinc-400"><Spinner className="h-6 w-6 text-amber-400" /> Loading approval records…</div>
          ) : approvalRequests.length === 0 ? (
            <div className="rounded-xl border border-zinc-800 bg-zinc-900/60 p-10 text-center text-zinc-400">
              <ShieldCheck className="mx-auto mb-2 h-8 w-8 text-zinc-600" />
              No approval requests are available for your permissions and selected status.
            </div>
          ) : (
            <div className="space-y-4">
              {approvalRequests.map((request) => {
                const canDecide = hasAdminPermission('admin.approvals.decide') &&
                  hasAdminPermission(request.approval_permission) && Number(user?.id) !== request.requester_admin_id;
                return (
                  <article key={request.id} className="rounded-xl border border-zinc-800 bg-zinc-900/60 p-5">
                    <div className="flex flex-wrap items-start justify-between gap-3">
                      <div>
                        <p className="font-semibold text-white">{request.action_key.replaceAll('.', ' ')} <span className="font-mono text-xs text-zinc-500">#{request.id}</span></p>
                        <p className="mt-1 text-sm text-zinc-400">Target: {request.target_type} / {request.target_id} · Requested by admin #{request.requester_admin_id}</p>
                      </div>
                      <div className="flex items-center gap-2 text-xs">
                        <span className="rounded-full border border-amber-500/30 bg-amber-500/10 px-2.5 py-1 uppercase text-amber-300">{request.risk_level}</span>
                        <span className="rounded-full border border-zinc-700 bg-zinc-800 px-2.5 py-1 capitalize text-zinc-200">{request.status}</span>
                        <span className="rounded-full border border-zinc-700 px-2.5 py-1 text-zinc-300">{request.approval_count}/{request.required_approvals} approvals</span>
                      </div>
                    </div>
                    <p className="mt-3 whitespace-pre-wrap text-sm text-zinc-300">{request.reason}</p>
                    {request.evidence.length > 0 && <p className="mt-2 break-all text-xs text-zinc-500">Evidence: {request.evidence.join(', ')}</p>}
                    <p className="mt-2 font-mono text-xs text-zinc-600">Correlation: {request.correlation_id}</p>
                    {request.decisions.length > 0 && (
                      <ul className="mt-4 space-y-2 border-t border-zinc-800 pt-3">
                        {request.decisions.map((decision) => (
                          <li key={`${request.id}-${decision.approver_admin_id}`} className="text-xs text-zinc-400">
                            Admin #{decision.approver_admin_id} {decision.decision}d: {decision.reason}
                          </li>
                        ))}
                      </ul>
                    )}
                    {request.status === 'pending' && canDecide && (
                      decisionDraft?.requestId === request.id ? (
                        <form onSubmit={(event) => {
                          event.preventDefault();
                          void handleApprovalDecision(request, decisionDraft.decision, decisionReason);
                        }} className="mt-4 space-y-3 rounded-lg border border-zinc-800 bg-zinc-950/60 p-4">
                          <label className="block space-y-1 text-sm text-zinc-300">
                            <span>Reason to {decisionDraft.decision}</span>
                            <textarea required minLength={5} maxLength={2000} rows={3} value={decisionReason} onChange={(event) => setDecisionReason(event.target.value)} className="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-white" />
                          </label>
                          <div className="flex gap-2">
                            <button type="submit" disabled={actionInProgress === request.id} className={`rounded-lg px-3 py-2 text-sm font-semibold disabled:opacity-50 ${decisionDraft.decision === 'approve' ? 'bg-emerald-500 text-zinc-950' : 'bg-red-500 text-white'}`}>
                              {actionInProgress === request.id ? 'Saving…' : `Confirm ${decisionDraft.decision}`}
                            </button>
                            <button type="button" onClick={() => setDecisionDraft(null)} className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-300">Cancel</button>
                          </div>
                        </form>
                      ) : (
                        <div className="mt-4 flex gap-2">
                          <button onClick={() => { setDecisionDraft({ requestId: request.id, decision: 'approve' }); setDecisionReason(''); }} className="rounded-lg bg-emerald-500 px-3 py-2 text-sm font-semibold text-zinc-950">Approve</button>
                          <button onClick={() => { setDecisionDraft({ requestId: request.id, decision: 'reject' }); setDecisionReason(''); }} className="rounded-lg border border-red-500/30 px-3 py-2 text-sm font-semibold text-red-300">Reject</button>
                        </div>
                      )
                    )}
                  </article>
                );
              })}
            </div>
          )}
        </section>
      )}

      {/* ─────────────────────────────────────────────────────────────
          LISTING FEE APPROVALS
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
          SELLER TIER UPGRADE APPROVALS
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
          BUYER TIER UPGRADE APPROVALS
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
