'use client';
import { ReferralCard } from '@/components/referral/ReferralCard';
import { useLocale } from '@/hooks/useLocale';
import { usePaymentSettings } from '@/hooks/usePaymentSettings';
import { fmtTpl } from '@/lib/i18n';

export default function BuyerReferralPage() {
  const { t } = useLocale();
  const { settings } = usePaymentSettings();
  const ref = (t as any).referral ?? {};
  const ui = (t as any).ui ?? {};

  return (
    <div className="max-w-2xl mx-auto space-y-4">
      <div>
        <h1 className="text-lg font-black text-zinc-900 dark:text-white">
          {ref.page_title ?? ref.title ?? 'Referral Program'}
        </h1>
        <p className="text-sm text-zinc-500 dark:text-zinc-400 mt-0.5">
          {fmtTpl(
            ui.referral_desc_tpl ?? ref.page_subtitle ?? 'Invite others and earn {rate}% commission on their paid actions.',
            { rate: settings.referral_commission_rate }
          )}
        </p>
      </div>
      <ReferralCard role="buyer" />
    </div>
  );
}
