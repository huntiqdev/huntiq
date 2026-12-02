'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import {
  Briefcase, Globe, Users, Key, Webhook, CreditCard, Truck,
  Contact, Zap, FileText, Lock, RefreshCw, Plus, Trash2, CheckCircle2, AlertCircle,
} from 'lucide-react';

type Tab = 'domains' | 'staff' | 'api_keys' | 'webhooks' | 'billing' | 'delivery' | 'crm' | 'automations' | 'audit';

export default function UltraEnterprisePage() {
  const { user, canAccessUltra } = useAuth();
  const [workspaces, setWorkspaces] = useState<any[]>([]);
  const [activeWs, setActiveWs] = useState<any>(null);
  const [tab, setTab] = useState<Tab>('domains');
  const [loading, setLoading] = useState(true);
  const [wsName, setWsName] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  // Module states
  const [domains, setDomains] = useState<any[]>([]);
  const [newDomain, setNewDomain] = useState('');
  const [staff, setStaff] = useState<any[]>([]);
  const [staffPhone, setStaffPhone] = useState('');
  const [staffRole, setStaffRole] = useState('operator');
  const [apiKeys, setApiKeys] = useState<any[]>([]);
  const [keyName, setKeyName] = useState('');
  const [revealedKey, setRevealedKey] = useState('');
  const [webhooks, setWebhooks] = useState<any[]>([]);
  const [hookUrl, setHookUrl] = useState('');
  const [paymentReqs, setPaymentReqs] = useState<any[]>([]);
  const [payCustName, setPayCustName] = useState('');
  const [payAmount, setPayAmount] = useState('');
  const [deliveries, setDeliveries] = useState<any[]>([]);
  const [delivName, setDelivName] = useState('');
  const [crm, setCrm] = useState<any[]>([]);
  const [crmName, setCrmName] = useState('');
  const [crmPhone, setCrmPhone] = useState('');
  const [automations, setAutomations] = useState<any[]>([]);
  const [autoName, setAutoName] = useState('');
  const [auditLogs, setAuditLogs] = useState<any[]>([]);

  const loadWorkspaces = async () => {
    if (!user?.token) return;
    setLoading(true);
    try {
      const res = await api.ultra.listWorkspaces(user.token);
      const list = res.workspaces ?? [];
      setWorkspaces(list);
      if (list.length > 0 && !activeWs) {
        setActiveWs(list[0]);
      }
    } catch (e: any) {
      setErr(e?.message ?? 'Failed to load workspaces');
    } finally {
      setLoading(false);
    }
  };

  const loadWorkspaceModules = async (wsId: number) => {
    if (!user?.token) return;
    const [d, s, k, w, p, dv, c, a, au] = await Promise.allSettled([
      api.ultra.listDomains(wsId, user.token),
      api.ultra.listStaff(wsId, user.token),
      api.ultra.listAPIKeys(wsId, user.token),
      api.ultra.listWebhooks(wsId, user.token),
      api.ultra.listPaymentRequests(wsId, user.token),
      api.ultra.listDeliveryIntegrations(wsId, user.token),
      api.ultra.listCRM(wsId, user.token),
      api.ultra.listAutomations(wsId, user.token),
      api.ultra.listAuditLogs(wsId, user.token),
    ]);
    if (d.status === 'fulfilled') setDomains(d.value.domains ?? []);
    if (s.status === 'fulfilled') setStaff(s.value.staff ?? []);
    if (k.status === 'fulfilled') setApiKeys(k.value.api_keys ?? []);
    if (w.status === 'fulfilled') setWebhooks(w.value.webhooks ?? []);
    if (p.status === 'fulfilled') setPaymentReqs(p.value.payment_requests ?? []);
    if (dv.status === 'fulfilled') setDeliveries(dv.value.delivery_integrations ?? []);
    if (c.status === 'fulfilled') setCrm(c.value.customers ?? []);
    if (a.status === 'fulfilled') setAutomations(a.value.automations ?? []);
    if (au.status === 'fulfilled') setAuditLogs(au.value.audit_logs ?? []);
  };

  useEffect(() => {
    loadWorkspaces();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user?.token]);

  useEffect(() => {
    if (activeWs?.id) loadWorkspaceModules(activeWs.id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activeWs?.id]);

  if (loading) return <div className="flex justify-center py-20"><Spinner /></div>;

  if (!canAccessUltra && workspaces.length === 0) {
    return (
      <div className="max-w-2xl bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-6 space-y-4">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 rounded-xl bg-emerald-500/10 text-emerald-500 flex items-center justify-center">
            <Lock size={20} />
          </div>
          <div>
            <h1 className="text-lg font-black">ULTRA Enterprise Workspace</h1>
            <p className="text-xs text-zinc-500">Available exclusively once your master account progressively reaches ULTRA (NORMAL → GOLD → PREMIUM → ULTRA).</p>
          </div>
        </div>
        <Link href="/seller/dashboard#membership-progression" className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold">
          View Progressive Membership Path
        </Link>
      </div>
    );
  }

  const handleCreateWorkspace = async () => {
    if (!wsName.trim() || !user?.token) return;
    setErr('');
    setMsg('');
    try {
      const ws = await api.ultra.createWorkspace({ name: wsName.trim() }, user.token);
      setWsName('');
      setActiveWs(ws);
      await loadWorkspaces();
      setMsg(`Workspace "${ws.name}" created.`);
    } catch (e: any) {
      setErr(e?.message ?? 'Workspace creation failed');
    }
  };

  const tabs: { id: Tab; label: string; icon: any }[] = [
    { id: 'domains', label: 'Domains', icon: Globe },
    { id: 'staff', label: 'Staff RBAC', icon: Users },
    { id: 'api_keys', label: 'API Keys', icon: Key },
    { id: 'webhooks', label: 'Webhooks', icon: Webhook },
    { id: 'billing', label: 'Payment Requests', icon: CreditCard },
    { id: 'delivery', label: 'Delivery', icon: Truck },
    { id: 'crm', label: 'CRM', icon: Contact },
    { id: 'automations', label: 'Automations', icon: Zap },
    { id: 'audit', label: 'Audit Logs', icon: FileText },
  ];

  return (
    <div className="space-y-5 max-w-5xl">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <div className="w-10 h-10 rounded-xl bg-emerald-500/15 text-emerald-500 flex items-center justify-center">
            <Briefcase size={20} />
          </div>
          <div>
            <h1 className="text-xl font-black text-zinc-900 dark:text-white">ULTRA Enterprise Console</h1>
            <p className="text-xs text-zinc-500">Workspaces, Custom Domain DNS/TLS, Staff RBAC, API Keys, Webhooks, CRM &amp; Audit</p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <input
            value={wsName}
            onChange={e => setWsName(e.target.value)}
            placeholder="New workspace name..."
            className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs"
          />
          <button type="button" onClick={handleCreateWorkspace} className="px-3 py-2 rounded-xl bg-emerald-600 text-white text-xs font-bold flex items-center gap-1">
            <Plus size={13} /> New Workspace
          </button>
        </div>
      </div>

      {workspaces.length > 0 && (
        <div className="flex gap-2 flex-wrap">
          {workspaces.map(w => (
            <button
              key={w.id}
              onClick={() => setActiveWs(w)}
              className={`px-3 py-1.5 rounded-xl text-xs font-bold border transition-all ${
                activeWs?.id === w.id ? 'bg-emerald-600 text-white border-emerald-600' : 'bg-white dark:bg-zinc-900 border-zinc-200 dark:border-zinc-700'
              }`}
            >
              {w.name} ({w.workspace_uid})
            </button>
          ))}
        </div>
      )}

      {msg && <p className="text-xs font-bold text-emerald-500">{msg}</p>}
      {err && <p className="text-xs font-bold text-red-500 flex items-center gap-1"><AlertCircle size={13} /> {err}</p>}

      {activeWs && (
        <>
          <div className="flex gap-1.5 overflow-x-auto pb-1">
            {tabs.map(tb => (
              <button
                key={tb.id}
                onClick={() => setTab(tb.id)}
                className={`px-3 py-2 rounded-xl text-xs font-bold flex items-center gap-1.5 whitespace-nowrap ${
                  tab === tb.id ? 'bg-[#1769E0] text-white' : 'bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 text-zinc-500'
                }`}
              >
                <tb.icon size={13} /> {tb.label}
              </button>
            ))}
          </div>

          <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-5 space-y-4">
            {tab === 'domains' && (
              <div className="space-y-3">
                <div className="flex gap-2">
                  <input value={newDomain} onChange={e => setNewDomain(e.target.value)} placeholder="shop.yourcompany.et" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <button
                    onClick={async () => {
                      if (!user?.token || !newDomain.trim()) return;
                      try {
                        await api.ultra.addDomain(activeWs.id, newDomain.trim(), user.token);
                        setNewDomain('');
                        await loadWorkspaceModules(activeWs.id);
                      } catch (e: any) { setErr(e?.message); }
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Add Custom Domain
                  </button>
                </div>
                {domains.map(d => (
                  <div key={d.id} className="rounded-xl border border-zinc-200 dark:border-zinc-800 p-3 text-xs space-y-1.5">
                    <div className="flex items-center justify-between">
                      <span className="font-black">{d.domain}</span>
                      <div className="flex items-center gap-2">
                        <span className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-500/15 text-amber-500">{d.status}</span>
                        <button
                          onClick={async () => {
                            if (!user?.token) return;
                            const res = await api.ultra.verifyDomain(activeWs.id, d.id, user.token);
                            setMsg(`Domain check (${res.domain}): ${res.status}`);
                            await loadWorkspaceModules(activeWs.id);
                          }}
                          className="px-2.5 py-1 rounded-lg bg-zinc-100 dark:bg-zinc-800 font-bold inline-flex items-center gap-1"
                        >
                          <RefreshCw size={11} /> Check DNS &amp; TLS
                        </button>
                      </div>
                    </div>
                    <p className="text-[11px] text-zinc-500 font-mono">TXT: {d.txt_record_host} = {d.verification_token} | CNAME → {d.cname_target}</p>
                    {d.failure_reason && <p className="text-[11px] text-amber-500">{d.failure_reason}</p>}
                  </div>
                ))}
              </div>
            )}

            {tab === 'staff' && (
              <div className="space-y-3">
                <div className="flex gap-2 flex-wrap">
                  <input value={staffPhone} onChange={e => setStaffPhone(e.target.value)} placeholder="Staff phone (+2519...)" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <select value={staffRole} onChange={e => setStaffRole(e.target.value)} className="bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs">
                    <option value="operator">Operator</option>
                    <option value="manager">Manager</option>
                    <option value="admin">Workspace Admin</option>
                  </select>
                  <button
                    onClick={async () => {
                      if (!user?.token || !staffPhone.trim()) return;
                      try {
                        await api.ultra.addStaff(activeWs.id, { phone: staffPhone.trim(), role_name: staffRole, permissions: ['crm:read', 'crm:manage', 'payments:read', 'audit:read'] }, user.token);
                        setStaffPhone('');
                        await loadWorkspaceModules(activeWs.id);
                      } catch (e: any) { setErr(e?.message); }
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Assign Staff
                  </button>
                </div>
                {staff.map(m => (
                  <div key={m.id} className="flex items-center justify-between rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs">
                    <span><strong>{m.user_name || `User #${m.user_id}`}</strong> ({m.user_phone}) · {m.role_name}</span>
                    <button onClick={async () => { if (user?.token) { await api.ultra.revokeStaff(activeWs.id, m.user_id, user.token); await loadWorkspaceModules(activeWs.id); } }} className="text-red-500">
                      <Trash2 size={13} />
                    </button>
                  </div>
                ))}
              </div>
            )}

            {tab === 'api_keys' && (
              <div className="space-y-3">
                <div className="flex gap-2">
                  <input value={keyName} onChange={e => setKeyName(e.target.value)} placeholder="Key label (e.g. ERP Sync)" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <button
                    onClick={async () => {
                      if (!user?.token || !keyName.trim()) return;
                      const k = await api.ultra.createAPIKey(activeWs.id, { name: keyName.trim(), scopes: ['listings:read', 'orders:read'] }, user.token);
                      setRevealedKey(k.plain_key || '');
                      setKeyName('');
                      await loadWorkspaceModules(activeWs.id);
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Generate API Key
                  </button>
                </div>
                {revealedKey && (
                  <div className="p-3 rounded-xl bg-emerald-500/10 border border-emerald-500/30 text-xs">
                    <p className="font-bold text-emerald-500 flex items-center gap-1"><CheckCircle2 size={13} /> Copy now — secret key is hashed and never shown again:</p>
                    <code className="font-mono break-all select-all">{revealedKey}</code>
                  </div>
                )}
                {apiKeys.map(k => (
                  <div key={k.id} className="flex items-center justify-between rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs">
                    <span><strong>{k.name}</strong> · <code className="font-mono">{k.key_prefix}...</code> · {k.is_active ? 'active' : 'revoked'}</span>
                    {k.is_active && (
                      <button onClick={async () => { if (user?.token) { await api.ultra.revokeAPIKey(activeWs.id, k.id, user.token); await loadWorkspaceModules(activeWs.id); } }} className="text-red-500">
                        Revoke
                      </button>
                    )}
                  </div>
                ))}
              </div>
            )}

            {tab === 'webhooks' && (
              <div className="space-y-3">
                <div className="flex gap-2">
                  <input value={hookUrl} onChange={e => setHookUrl(e.target.value)} placeholder="https://erp.company.et/hooks/huntiq" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <button
                    onClick={async () => {
                      if (!user?.token || !hookUrl.trim()) return;
                      try {
                        await api.ultra.createWebhook(activeWs.id, { target_url: hookUrl.trim(), events: ['order.created', 'payment.updated'] }, user.token);
                        setHookUrl('');
                        await loadWorkspaceModules(activeWs.id);
                      } catch (e: any) { setErr(e?.message); }
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Register Webhook
                  </button>
                </div>
                {webhooks.map(w => (
                  <div key={w.id} className="rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs flex justify-between">
                    <span className="font-mono">{w.target_url}</span>
                    <span className="text-zinc-500">{w.last_delivery_status}</span>
                  </div>
                ))}
              </div>
            )}

            {tab === 'billing' && (
              <div className="space-y-3">
                <div className="flex gap-2 flex-wrap">
                  <input value={payCustName} onChange={e => setPayCustName(e.target.value)} placeholder="Customer name" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <input value={payAmount} onChange={e => setPayAmount(e.target.value)} type="number" placeholder="ETB Amount" className="w-36 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <button
                    onClick={async () => {
                      if (!user?.token || !payAmount) return;
                      await api.ultra.createPaymentRequest(activeWs.id, { customer_name: payCustName || 'Customer', customer_phone: '', amount: Number(payAmount), description: 'Workspace invoice' }, user.token);
                      setPayCustName(''); setPayAmount('');
                      await loadWorkspaceModules(activeWs.id);
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Create Payment Request
                  </button>
                </div>
                {paymentReqs.map(pr => (
                  <div key={pr.id} className="rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs flex justify-between">
                    <span><strong>{pr.request_uid}</strong> · {pr.customer_name} · ETB {pr.amount}</span>
                    <span className="text-amber-500 font-bold">{pr.status}</span>
                  </div>
                ))}
              </div>
            )}

            {tab === 'delivery' && (
              <div className="space-y-3">
                <div className="flex gap-2">
                  <input value={delivName} onChange={e => setDelivName(e.target.value)} placeholder="Courier / Fleet partner name" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <button
                    onClick={async () => {
                      if (!user?.token || !delivName.trim()) return;
                      await api.ultra.createDeliveryIntegration(activeWs.id, { provider_name: delivName.trim(), provider_type: 'courier' }, user.token);
                      setDelivName('');
                      await loadWorkspaceModules(activeWs.id);
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Add Integration
                  </button>
                </div>
                {deliveries.map(dv => (
                  <div key={dv.id} className="rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs flex justify-between">
                    <span>{dv.provider_name} ({dv.provider_type})</span>
                    <span className="text-amber-500 font-bold">{dv.status}</span>
                  </div>
                ))}
              </div>
            )}

            {tab === 'crm' && (
              <div className="space-y-3">
                <div className="flex gap-2 flex-wrap">
                  <input value={crmName} onChange={e => setCrmName(e.target.value)} placeholder="Customer / Lead full name" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <input value={crmPhone} onChange={e => setCrmPhone(e.target.value)} placeholder="Phone" className="w-40 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <button
                    onClick={async () => {
                      if (!user?.token || !crmName.trim()) return;
                      await api.ultra.createCRM(activeWs.id, { full_name: crmName.trim(), phone: crmPhone.trim(), segment: 'enterprise_lead' }, user.token);
                      setCrmName(''); setCrmPhone('');
                      await loadWorkspaceModules(activeWs.id);
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Add CRM Record
                  </button>
                </div>
                {crm.map(c => (
                  <div key={c.id} className="rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs flex justify-between">
                    <span><strong>{c.full_name}</strong> · {c.phone}</span>
                    <span className="text-zinc-500">{c.segment}</span>
                  </div>
                ))}
              </div>
            )}

            {tab === 'automations' && (
              <div className="space-y-3">
                <div className="flex gap-2">
                  <input value={autoName} onChange={e => setAutoName(e.target.value)} placeholder="Automation rule name" className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs" />
                  <button
                    onClick={async () => {
                      if (!user?.token || !autoName.trim()) return;
                      await api.ultra.createAutomation(activeWs.id, { name: autoName.trim(), trigger_event: 'order.created', action_type: 'notify_webhook' }, user.token);
                      setAutoName('');
                      await loadWorkspaceModules(activeWs.id);
                    }}
                    className="px-4 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold"
                  >
                    Create Rule
                  </button>
                </div>
                {automations.map(a => (
                  <div key={a.id} className="rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs flex justify-between">
                    <span><strong>{a.name}</strong> ({a.trigger_event} → {a.action_type})</span>
                    <span className="text-emerald-500 font-bold">{a.is_enabled ? 'Enabled' : 'Disabled'}</span>
                  </div>
                ))}
              </div>
            )}

            {tab === 'audit' && (
              <div className="space-y-2">
                {auditLogs.map(l => (
                  <div key={l.id} className="rounded-xl border border-zinc-200 dark:border-zinc-800 px-3 py-2 text-xs flex justify-between">
                    <span><strong>{l.action}</strong> · {l.resource_type} {l.resource_id}</span>
                    <span className="text-zinc-500">{new Date(l.created_at).toLocaleString()}</span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
}
