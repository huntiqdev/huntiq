'use client';

import { useCallback, useEffect, useState } from 'react';
import { CheckCircle, Loader2, Shield, XCircle } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';
import { useLocale } from '@/hooks/useLocale';
import { api, ContactPreferences, ContactRequest, PhoneVisibility } from '@/lib/api';

export function ContactPrivacyCard() {
  const { user } = useAuth();
  const { t } = useLocale();
  const ui = (t as any)?.ui ?? {};
  const [preferences, setPreferences] = useState<ContactPreferences | null>(null);
  const [requests, setRequests] = useState<ContactRequest[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [busyRequest, setBusyRequest] = useState<number | null>(null);
  const [error, setError] = useState('');
  const [saved, setSaved] = useState(false);

  const load = useCallback(async () => {
    if (!user) return;
    setLoading(true);
    try {
      const [prefs, incoming] = await Promise.all([
        api.getContactPreferences(user.token),
        api.getIncomingContactRequests(user.token),
      ]);
      setPreferences(prefs);
      setRequests(incoming.filter(request => request.status === 'pending'));
      setError('');
    } catch {
      setError(ui.contact_privacy_load_error || 'Contact privacy settings could not be loaded.');
    } finally {
      setLoading(false);
    }
  }, [user, ui.contact_privacy_load_error]);

  useEffect(() => {
    const token = user?.token;
    if (!token) return;
    let active = true;
    Promise.all([
      api.getContactPreferences(token),
      api.getIncomingContactRequests(token),
    ]).then(([prefs, incoming]) => {
      if (!active) return;
      setPreferences(prefs);
      setRequests(incoming.filter(request => request.status === 'pending'));
      setError('');
    }).catch(() => {
      if (active) setError(ui.contact_privacy_load_error || 'Contact privacy settings could not be loaded.');
    }).finally(() => {
      if (active) setLoading(false);
    });
    return () => { active = false; };
  }, [user?.token, ui.contact_privacy_load_error]);

  const save = async (patch: Partial<ContactPreferences>) => {
    if (!user || !preferences) return;
    const next = { ...preferences, ...patch };
    setPreferences(next);
    setSaving(true);
    setSaved(false);
    setError('');
    try {
      const updated = await api.updateContactPreferences(next, user.token);
      setPreferences(updated);
      setSaved(true);
      // A visibility change revokes existing approvals and pending requests.
      if (patch.phone_visibility !== undefined || patch.phone_request_requires_verified !== undefined) {
        const incoming = await api.getIncomingContactRequests(user.token);
        setRequests(incoming.filter(request => request.status === 'pending'));
      }
    } catch {
      setError(ui.contact_privacy_save_error || 'Contact privacy settings could not be saved.');
      await load();
    } finally {
      setSaving(false);
    }
  };

  const resolve = async (id: number, decision: 'approved' | 'rejected') => {
    if (!user) return;
    setBusyRequest(id);
    setError('');
    try {
      await api.resolveContactRequest(id, decision, user.token);
      setRequests(current => current.filter(request => request.id !== id));
    } catch {
      setError(ui.contact_request_update_error || 'The contact request could not be updated.');
      await load();
    } finally {
      setBusyRequest(null);
    }
  };

  if (!user) return null;

  const visibilityLabels: Record<PhoneVisibility, string> = {
    private: ui.contact_phone_private,
    approval: ui.contact_phone_approval,
    public: ui.contact_phone_public,
  };

  return (
    <section className="rounded-2xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900" aria-labelledby="contact-privacy-title">
      <div className="mb-4 flex items-start gap-3 border-b border-zinc-100 pb-3 dark:border-zinc-800">
        <Shield size={17} className="mt-0.5 shrink-0 text-[#1769E0]" aria-hidden="true" />
        <div>
          <h2 id="contact-privacy-title" className="font-bold text-zinc-900 dark:text-white">
            {ui.contact_privacy_title}
          </h2>
          <p className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">{ui.contact_privacy_description}</p>
        </div>
      </div>

      {loading ? (
        <div className="flex items-center gap-2 py-3 text-sm text-zinc-500" role="status">
          <Loader2 size={15} className="animate-spin" /> {ui.contact_loading}
        </div>
      ) : preferences ? (
        <div className="space-y-4">
          <fieldset disabled={saving}>
            <legend className="mb-2 text-xs font-bold text-zinc-700 dark:text-zinc-200">
              {ui.contact_phone_visibility_label}
            </legend>
            <div className="grid gap-2 sm:grid-cols-3">
              {(['private', 'approval', 'public'] as PhoneVisibility[]).map(value => (
                <label key={value} className={`flex cursor-pointer items-start gap-2 rounded-xl border p-3 text-xs ${
                  preferences.phone_visibility === value
                    ? 'border-[#1769E0] bg-blue-50 dark:bg-blue-950/30'
                    : 'border-zinc-200 dark:border-zinc-700'
                }`}>
                  <input
                    type="radio"
                    name="phone_visibility"
                    value={value}
                    checked={preferences.phone_visibility === value}
                    onChange={() => void save({ phone_visibility: value })}
                    className="mt-0.5 accent-[#1769E0]"
                  />
                  <span className="font-semibold text-zinc-800 dark:text-zinc-100">{visibilityLabels[value]}</span>
                </label>
              ))}
            </div>
          </fieldset>

          {preferences.phone_visibility === 'approval' && (
            <label className="flex items-start gap-2 text-xs text-zinc-700 dark:text-zinc-300">
              <input
                type="checkbox"
                checked={preferences.phone_request_requires_verified}
                disabled={saving}
                onChange={event => void save({ phone_request_requires_verified: event.target.checked })}
                className="mt-0.5 accent-[#1769E0]"
              />
              <span>{ui.contact_verified_requesters_only}</span>
            </label>
          )}

          {saving && <p className="text-xs text-zinc-500" role="status">{ui.contact_saving}</p>}
          {saved && <p className="flex items-center gap-1.5 text-xs text-green-700 dark:text-green-400" role="status"><CheckCircle size={13} />{ui.contact_privacy_saved}</p>}
          {error && <p className="text-xs text-red-600 dark:text-red-400" role="alert">{error}</p>}

          {preferences.phone_visibility === 'approval' && (
            <div className="border-t border-zinc-100 pt-4 dark:border-zinc-800">
              <h3 className="mb-2 text-xs font-bold text-zinc-800 dark:text-zinc-200">{ui.contact_requests_title}</h3>
              {requests.length === 0 ? (
                <p className="text-xs text-zinc-500">{ui.contact_requests_empty}</p>
              ) : (
                <ul className="space-y-2">
                  {requests.map(request => (
                    <li key={request.id} className="flex flex-wrap items-center justify-between gap-3 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-800/60">
                      <div className="min-w-0">
                        <p className="truncate text-xs font-semibold text-zinc-800 dark:text-zinc-100">
                          {request.requester_display_name || ui.contact_request_someone}
                        </p>
                        {request.product_title && <p className="mt-0.5 truncate text-[11px] text-zinc-500">{request.product_title}</p>}
                      </div>
                      <div className="flex items-center gap-2">
                        <button
                          type="button"
                          disabled={busyRequest === request.id}
                          onClick={() => void resolve(request.id, 'approved')}
                          className="inline-flex items-center gap-1 rounded-lg bg-green-600 px-2.5 py-1.5 text-[11px] font-bold text-white disabled:opacity-50"
                        >
                          <CheckCircle size={12} /> {ui.approve}
                        </button>
                        <button
                          type="button"
                          disabled={busyRequest === request.id}
                          onClick={() => void resolve(request.id, 'rejected')}
                          className="inline-flex items-center gap-1 rounded-lg border border-zinc-300 px-2.5 py-1.5 text-[11px] font-bold text-zinc-700 dark:border-zinc-600 dark:text-zinc-200 disabled:opacity-50"
                        >
                          <XCircle size={12} /> {ui.reject}
                        </button>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </div>
      ) : null}
    </section>
  );
}
