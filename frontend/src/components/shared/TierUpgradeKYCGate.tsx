'use client';

import { useEffect, useState } from 'react';
import { api, identityApi, UpgradeKYCRequirements } from '@/lib/api';
import { validateEthioPhone } from '@/lib/validations/common';
import { useLocale } from '@/hooks/useLocale';
import {
  ShieldCheck,
  AlertCircle,
  CheckCircle2,
  Phone,
  IdCard,
  Loader2,
  RefreshCw,
  AlertTriangle,
} from 'lucide-react';

interface TierUpgradeKYCGateProps {
  targetTier: 'gold' | 'premium' | 'ultra';
  track: 'seller' | 'buyer';
  token?: string;
  variant?: 'light' | 'dark';
  payerPhone: string;
  onPayerPhoneChange: (phone: string) => void;
  onStatusChange?: (reqs: UpgradeKYCRequirements | null) => void;
}

export function TierUpgradeKYCGate({
  targetTier,
  track,
  token,
  variant = 'light',
  payerPhone,
  onPayerPhoneChange,
  onStatusChange,
}: TierUpgradeKYCGateProps) {
  const { t } = useLocale();
  const u = (t as any).ui ?? {};
  const isDark = variant === 'dark';

  const [reqs, setReqs] = useState<UpgradeKYCRequirements | null>(null);
  const [identityStatus, setIdentityStatus] = useState<any>(null);
  const [loadingReqs, setLoadingReqs] = useState(true);
  const [error, setError] = useState('');
  const [infoMsg, setInfoMsg] = useState('');

  // National ID initiation form (FIN + Consent ONLY — no manual legal_name input)
  const [fin, setFin] = useState('');
  const [consentGiven, setConsentGiven] = useState(false);
  const [verifyingId, setVerifyingId] = useState(false);

  // System #2: National ID Provider OTP
  const [nidOtpCode, setNidOtpCode] = useState('');
  const [verifyingNidOtp, setVerifyingNidOtp] = useState(false);

  // Dual-OTP Phone Reconciliation state
  const [oldPhoneOtp, setOldPhoneOtp] = useState('');
  const [providerPhoneOtp, setProviderPhoneOtp] = useState('');
  const [verifyingRecon, setVerifyingRecon] = useState(false);

  const loadRequirements = async () => {
    if (!token) return;
    setLoadingReqs(true);
    setError('');
    try {
      const [data, idSt] = await Promise.all([
        api.getUpgradeRequirements({ target_tier: targetTier, track }, token),
        identityApi.getMyIdentityStatus({ track, target_tier: targetTier }, token).catch(() => null),
      ]);
      setReqs(data);
      setIdentityStatus(idSt);
      onStatusChange?.(data);
      const preferredPhone = data.integrated_verified_phone || data.account_phone || payerPhone;
      if (preferredPhone && !payerPhone) {
        onPayerPhoneChange(preferredPhone);
      }
    } catch (err: any) {
      setError(err?.message ?? 'Could not load upgrade KYC requirements');
      setReqs(null);
      onStatusChange?.(null);
    } finally {
      setLoadingReqs(false);
    }
  };

  useEffect(() => {
    loadRequirements();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [targetTier, track, token]);

  const handleInitiateNationalID = async () => {
    setError('');
    setInfoMsg('');
    const cleanFin = fin.replace(/\s+/g, '');
    if (!/^\d{12}$/.test(cleanFin)) {
      setError('Fayda National ID (FIN) must be exactly 12 digits.');
      return;
    }
    if (!consentGiven) {
      setError('Please confirm consent for official National ID verification.');
      return;
    }

    setVerifyingId(true);
    try {
      const res = await identityApi.verifyIdentity({
        fin: cleanFin,
        credential_type: 'FIN',
        target_tier: targetTier,
        consent_given: true,
      }, token);

      if (res.provider_status === 'unavailable' || res.session?.status === 'unavailable') {
        setInfoMsg(res.message || 'Official National ID provider credentials are not configured yet; session saved honestly as unavailable/pending.');
      } else if (res.session?.status === 'awaiting_provider_otp') {
        setInfoMsg('Official provider initiated verification. Enter the OTP sent strictly to your NIDP-registered phone.');
      } else {
        setInfoMsg(res.message || 'Identity session created.');
      }
      await loadRequirements();
    } catch (err: any) {
      setError(err?.message ?? 'Failed to initiate National ID verification.');
    } finally {
      setVerifyingId(false);
    }
  };

  const handleVerifyNIDOTP = async () => {
    const sessUID = identityStatus?.latest_session?.session_uid;
    if (!sessUID || !nidOtpCode.trim()) {
      setError('Enter the 6-digit National ID OTP sent to your provider phone.');
      return;
    }
    setError('');
    setInfoMsg('');
    setVerifyingNidOtp(true);
    try {
      const res = await api.verifyNationalIDOTP({
        identity_session_uid: sessUID,
        code: nidOtpCode.trim(),
      }, token);
      setInfoMsg(res.message || 'National ID verified.');
      setNidOtpCode('');
      await loadRequirements();
    } catch (err: any) {
      setError(err?.message ?? 'National ID OTP verification failed.');
    } finally {
      setVerifyingNidOtp(false);
    }
  };

  const handleVerifyReconciliation = async () => {
    const reconUID = identityStatus?.reconciliation_session?.reconciliation_uid;
    if (!reconUID) return;
    if (!oldPhoneOtp.trim() && !providerPhoneOtp.trim()) {
      setError('Enter at least one verification code to progress reconciliation.');
      return;
    }
    setError('');
    setInfoMsg('');
    setVerifyingRecon(true);
    try {
      const res = await api.verifyPhoneReconciliation({
        reconciliation_uid: reconUID,
        old_phone_otp: oldPhoneOtp.trim() || undefined,
        provider_otp: providerPhoneOtp.trim() || undefined,
      }, token);
      setOldPhoneOtp('');
      setProviderPhoneOtp('');
      if (res.reconciliation?.status === 'completed') {
        setInfoMsg('Phone reconciliation and National ID verification completed.');
      } else {
        setInfoMsg(`Reconciliation step saved (status: ${res.reconciliation?.status}). Complete the remaining OTP proof.`);
      }
      await loadRequirements();
    } catch (err: any) {
      setError(err?.message ?? 'Phone reconciliation verification failed.');
    } finally {
      setVerifyingRecon(false);
    }
  };

  const cardBase = isDark
    ? 'rounded-2xl border border-white/10 bg-white/[0.04] p-4 space-y-3 text-white'
    : 'rounded-2xl border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 p-4 space-y-3';
  const inputBase = isDark
    ? 'w-full bg-white/5 border border-white/15 rounded-xl px-3 py-2 text-xs text-white placeholder-white/30 outline-none focus:border-[#38A5FF]'
    : 'w-full bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs outline-none focus:border-[#1769E0]';
  const labelCls = `block text-[10px] font-bold uppercase tracking-wider mb-1 ${isDark ? 'text-white/50' : 'text-zinc-500'}`;

  if (loadingReqs) {
    return (
      <div className={cardBase}>
        <div className="flex items-center gap-2 text-xs opacity-70">
          <Loader2 size={14} className="animate-spin text-[#1769E0]" />
          <span>Checking National ID &amp; KYC verification pass...</span>
        </div>
      </div>
    );
  }

  const latestSess = identityStatus?.latest_session;
  const reconSess = identityStatus?.reconciliation_session;
  const effectiveStatus = identityStatus?.identity_verification_status || identityStatus?.status || 'unverified';
  const verifiedLegalName = identityStatus?.legal_name || reqs?.full_legal_name;

  return (
    <div className={cardBase} data-testid="tier-upgrade-kyc-gate">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <IdCard size={16} className="text-[#1769E0]" />
          <div>
            <p className="text-xs font-black uppercase tracking-wider">
              {u.kyc_fayda_id ?? 'Official National ID Verification'}
            </p>
            <p className={`text-[10px] ${isDark ? 'text-white/50' : 'text-zinc-500'}`}>
              {u.kyc_title ?? 'Authoritative NIDP eKYC · Legal name retrieved strictly from verified provider response'}
            </p>
          </div>
        </div>
        <button type="button" onClick={loadRequirements} className="p-1.5 rounded-lg hover:bg-black/10 dark:hover:bg-white/10">
          <RefreshCw size={12} />
        </button>
      </div>

      {effectiveStatus === 'verified' && verifiedLegalName ? (
        <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-3 flex items-start gap-2.5">
          <CheckCircle2 size={16} className="text-emerald-500 shrink-0 mt-0.5" />
          <div className="text-xs space-y-0.5">
            <p className="font-black text-emerald-500">
              {reqs?.can_carry_over_national_id
                ? 'Verified National ID Carried Forward'
                : 'National ID Verified'}
            </p>
            <p className={isDark ? 'text-white/80' : 'text-zinc-700 dark:text-zinc-200'}>
              Legal Name: <strong>{verifiedLegalName}</strong> {reqs?.national_id_masked && <>· FIN: <code>{reqs.national_id_masked}</code></>}
            </p>
            {identityStatus?.identity_provider_reference && (
              <p className="text-[10px] opacity-70">Ref: {identityStatus.identity_provider_reference}</p>
            )}
          </div>
        </div>
      ) : (
        <>
          {(effectiveStatus === 'unavailable' || latestSess?.status === 'unavailable') && (
            <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 p-3 flex items-start gap-2 text-xs text-amber-500">
              <AlertTriangle size={14} className="shrink-0 mt-0.5" />
              <div>
                <p className="font-bold">Official National ID Provider Unavailable / Pending Provisioning</p>
                <p className="text-[11px] opacity-85 mt-0.5">
                  Session <code className="font-mono">{latestSess?.session_uid}</code> was recorded honestly without simulated approval. Once the authorized NIDP callback verifies your FIN, your official legal name will be unlocked automatically.
                </p>
              </div>
            </div>
          )}

          {latestSess?.status === 'awaiting_provider_otp' && (
            <div className="rounded-xl border border-blue-500/30 bg-blue-500/10 p-3 space-y-2">
              <p className="text-xs font-bold text-blue-400">
                National ID OTP Required (Sent exclusively to {latestSess.provider_registered_phone_masked})
              </p>
              <div className="flex gap-2">
                <input
                  value={nidOtpCode}
                  onChange={e => setNidOtpCode(e.target.value)}
                  placeholder="6-digit provider OTP"
                  className={inputBase}
                />
                <button
                  type="button"
                  onClick={handleVerifyNIDOTP}
                  disabled={verifyingNidOtp}
                  className="px-3 py-2 rounded-xl bg-blue-600 text-white text-xs font-bold shrink-0 disabled:opacity-50"
                >
                  {verifyingNidOtp ? 'Checking...' : 'Verify NID OTP'}
                </button>
              </div>
            </div>
          )}

          {reconSess && reconSess.status !== 'completed' && (
            <div className="rounded-xl border border-purple-500/30 bg-purple-500/10 p-3 space-y-2.5">
              <div className="flex items-start gap-2">
                <Phone size={14} className="text-purple-400 shrink-0 mt-0.5" />
                <div className="text-xs">
                  <p className="font-bold text-purple-300">Phone Number Reconciliation Required</p>
                  <p className="text-[11px] opacity-80">
                    Your HUNTIQ phone (<strong>{reconSess.old_phone}</strong>) differs from your National ID registered phone (<strong>{reconSess.new_provider_phone_masked}</strong>). Verify OTPs from both numbers — silent overwrite is blocked.
                  </p>
                </div>
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <div>
                  <label className={labelCls}>Existing HUNTIQ Phone OTP</label>
                  <input
                    value={oldPhoneOtp}
                    onChange={e => setOldPhoneOtp(e.target.value)}
                    disabled={Boolean(reconSess.old_phone_verified_at)}
                    placeholder={reconSess.old_phone_verified_at ? 'Already verified' : 'Normal SMS OTP'}
                    className={inputBase}
                  />
                </div>
                <div>
                  <label className={labelCls}>NIDP Provider Phone OTP</label>
                  <input
                    value={providerPhoneOtp}
                    onChange={e => setProviderPhoneOtp(e.target.value)}
                    disabled={Boolean(reconSess.provider_phone_verified_at)}
                    placeholder={reconSess.provider_phone_verified_at ? 'Already verified' : 'National ID OTP'}
                    className={inputBase}
                  />
                </div>
              </div>
              <button
                type="button"
                onClick={handleVerifyReconciliation}
                disabled={verifyingRecon}
                className="px-3 py-2 rounded-xl bg-purple-600 hover:bg-purple-700 text-white text-xs font-bold disabled:opacity-50"
              >
                {verifyingRecon ? 'Reconciling...' : 'Verify Reconciliation OTPs'}
              </button>
            </div>
          )}

          {(!latestSess || !['awaiting_provider_otp', 'reconciliation_required'].includes(latestSess.status)) && (
            <div className="space-y-2.5 pt-1">
              <div className={`text-[11px] rounded-xl px-3 py-2 border ${isDark ? 'bg-blue-500/10 border-blue-400/30 text-blue-200' : 'bg-blue-50 dark:bg-blue-950/30 border-blue-200 dark:border-blue-800/40 text-blue-800 dark:text-blue-200'}`}>
                Submit your 12-digit Fayda FIN. Your verified Legal Name and official contact phone are retrieved strictly from the NIDP response (manual legal name entry is disabled).
              </div>
              <div>
                <label className={labelCls}>Fayda National ID (12-digit FIN)</label>
                <input
                  type="text"
                  inputMode="numeric"
                  maxLength={12}
                  value={fin}
                  onChange={e => setFin(e.target.value.replace(/[^\d]/g, ''))}
                  placeholder="123456789012"
                  className={inputBase}
                />
              </div>
              <label className="flex items-start gap-2 cursor-pointer text-[11px]">
                <input
                  type="checkbox"
                  checked={consentGiven}
                  onChange={e => setConsentGiven(e.target.checked)}
                  className="mt-0.5 rounded border-zinc-300 text-[#1769E0]"
                />
                <span className={isDark ? 'text-white/70' : 'text-zinc-600 dark:text-zinc-300'}>
                  I consent to official Ethiopian National ID eKYC verification and provider-registered phone OTP confirmation.
                </span>
              </label>
              <button
                type="button"
                onClick={handleInitiateNationalID}
                disabled={verifyingId}
                className="px-4 py-2 rounded-xl bg-[#1769E0] hover:bg-[#1055BD] text-white text-xs font-bold flex items-center gap-1.5 disabled:opacity-50"
              >
                {verifyingId ? <Loader2 size={13} className="animate-spin" /> : <ShieldCheck size={13} />}
                {verifyingId ? 'Connecting to NIDP...' : 'Initiate Official National ID Verification'}
              </button>
            </div>
          )}
        </>
      )}

      {infoMsg && (
        <p className="text-xs text-blue-400 font-semibold">{infoMsg}</p>
      )}
      {error && (
        <div className="flex items-start gap-1.5 text-xs text-red-500 font-semibold">
          <AlertCircle size={13} className="shrink-0 mt-0.5" />
          <span>{error}</span>
        </div>
      )}
    </div>
  );
}
