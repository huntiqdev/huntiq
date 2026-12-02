'use client';
import { useState, useEffect } from 'react';
import { api } from '@/lib/api';
import { DEFAULT_MERCHANT } from '@/lib/constants/payment';
import { DEFAULT_TIER_FEE_PARAMS, DEFAULT_TIER_THRESHOLDS, MAX_IMAGES_PER_TIER } from '@/lib/constants/fees';

export interface PaymentSettings {
  telebirr_merchant_phone: string;
  gold_upgrade_price: number;
  premium_upgrade_price: number;
  buyer_gold_upgrade_price: number;
  buyer_premium_upgrade_price: number;
  listing_fee_etb: number;
  normal_startup_fee: number;
  normal_weekly_increment: number;
  gold_startup_fee: number;
  gold_weekly_increment: number;
  premium_startup_fee: number;
  premium_weekly_increment: number;
  normal_max_images: number;
  gold_max_images: number;
  premium_max_images: number;
  gold_threshold: number;
  premium_threshold: number;
  broker_fee_rate: number;
  referral_commission_rate: number;
  min_referral_withdrawal: number;
}

const DEFAULTS: PaymentSettings = {
  ...DEFAULT_MERCHANT,
  gold_upgrade_price: 500,
  premium_upgrade_price: 2000,
  buyer_gold_upgrade_price: 200,
  buyer_premium_upgrade_price: 500,
  listing_fee_etb: 50,
  normal_startup_fee: DEFAULT_TIER_FEE_PARAMS.normal.startupPct,
  normal_weekly_increment: DEFAULT_TIER_FEE_PARAMS.normal.weeklyIncrementPct,
  gold_startup_fee: DEFAULT_TIER_FEE_PARAMS.gold.startupPct,
  gold_weekly_increment: DEFAULT_TIER_FEE_PARAMS.gold.weeklyIncrementPct,
  premium_startup_fee: DEFAULT_TIER_FEE_PARAMS.premium.startupPct,
  premium_weekly_increment: DEFAULT_TIER_FEE_PARAMS.premium.weeklyIncrementPct,
  normal_max_images: MAX_IMAGES_PER_TIER.normal,
  gold_max_images: MAX_IMAGES_PER_TIER.gold,
  premium_max_images: MAX_IMAGES_PER_TIER.premium,
  gold_threshold: DEFAULT_TIER_THRESHOLDS.gold,
  premium_threshold: DEFAULT_TIER_THRESHOLDS.premium,
  broker_fee_rate: 2,
  referral_commission_rate: 2,
  min_referral_withdrawal: 500,
};

export function usePaymentSettings(): { settings: PaymentSettings; loading: boolean } {
  const [settings, setSettings] = useState<PaymentSettings>(DEFAULTS);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    Promise.allSettled([api.getPublicPaymentSettings(), api.getPaymentPricing()])
      .then(([pubRes, priceRes]) => {
        if (!active) return;
        const s = (pubRes.status === 'fulfilled' && pubRes.value ? pubRes.value : {}) as Record<string, any>;
        const p = (priceRes.status === 'fulfilled' && priceRes.value?.pricing ? priceRes.value.pricing : {}) as Record<string, any>;
        setSettings({
          telebirr_merchant_phone:     s.telebirr_merchant_phone || DEFAULTS.telebirr_merchant_phone,
          gold_upgrade_price:          Number(p.seller_gold_price_etb || s.seller_gold_price_etb || s.gold_upgrade_price) || DEFAULTS.gold_upgrade_price,
          premium_upgrade_price:       Number(p.seller_premium_price_etb || s.seller_premium_price_etb || s.premium_upgrade_price) || DEFAULTS.premium_upgrade_price,
          buyer_gold_upgrade_price:    Number(p.buyer_gold_price_etb || s.buyer_gold_price_etb || s.buyer_gold_upgrade_price) || DEFAULTS.buyer_gold_upgrade_price,
          buyer_premium_upgrade_price: Number(p.buyer_premium_price_etb || s.buyer_premium_price_etb || s.buyer_premium_upgrade_price) || DEFAULTS.buyer_premium_upgrade_price,
          listing_fee_etb:             Number(p.listing_fee_etb || s.listing_fee_etb) || DEFAULTS.listing_fee_etb,
          normal_startup_fee:          Number(s.normal_startup_fee) || DEFAULTS.normal_startup_fee,
          normal_weekly_increment:     Number(s.normal_weekly_increment) || DEFAULTS.normal_weekly_increment,
          gold_startup_fee:            Number(s.gold_startup_fee) || DEFAULTS.gold_startup_fee,
          gold_weekly_increment:       Number(s.gold_weekly_increment) || DEFAULTS.gold_weekly_increment,
          premium_startup_fee:         Number(s.premium_startup_fee) || DEFAULTS.premium_startup_fee,
          premium_weekly_increment:    Number(s.premium_weekly_increment) || DEFAULTS.premium_weekly_increment,
          normal_max_images:           Number(s.normal_max_images) || DEFAULTS.normal_max_images,
          gold_max_images:             Number(s.gold_max_images) || DEFAULTS.gold_max_images,
          premium_max_images:          Number(s.premium_max_images) || DEFAULTS.premium_max_images,
          gold_threshold:              Number(s.gold_threshold) || DEFAULTS.gold_threshold,
          premium_threshold:           Number(s.premium_threshold) || DEFAULTS.premium_threshold,
          broker_fee_rate:             Number(s.broker_fee_rate) || DEFAULTS.broker_fee_rate,
          referral_commission_rate:    Number(s.referral_commission_rate) || DEFAULTS.referral_commission_rate,
          min_referral_withdrawal:     Number(s.min_referral_withdrawal) || DEFAULTS.min_referral_withdrawal,
        });
      })
      .catch(() => {})
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  return { settings, loading };
}
