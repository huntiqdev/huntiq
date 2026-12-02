import { Star, Crown, Gem, type LucideIcon } from 'lucide-react';

export const TIER_RANK: Record<string, number> = {
  normal: 0,
  gold: 1,
  premium: 2,
  ultra: 3,
};

export const PROGRESSIVE_ORDER = ['normal', 'gold', 'premium', 'ultra'] as const;

export function nextProgressiveTier(currentTier: string): 'gold' | 'premium' | 'ultra' | null {
  switch ((currentTier || 'normal').toLowerCase()) {
    case 'normal':
    case '':
      return 'gold';
    case 'gold':
      return 'premium';
    case 'premium':
      return 'ultra';
    default:
      return null;
  }
}

export function isValidProgressiveStep(currentTier: string, targetTier: string): boolean {
  return nextProgressiveTier(currentTier) === targetTier;
}

/** Icon component for gold/premium/ultra tiers. Normal has no icon. */
export const TIER_ICON: Record<string, LucideIcon> = {
  gold: Star,
  premium: Crown,
  ultra: Gem,
};

/** Tailwind text color class per tier */
export const TIER_COLOR: Record<string, string> = {
  normal:  'text-zinc-400',
  gold:    'text-yellow-500',
  premium: 'text-purple-500',
  ultra:   'text-emerald-400',
};

/** Returns true if userTier meets or exceeds the required tier */
export function meetsRequiredTier(userTier: string, requiredTier: string): boolean {
  if (!requiredTier || requiredTier === 'normal') return true;
  return (TIER_RANK[userTier] ?? 0) >= (TIER_RANK[requiredTier] ?? 0);
}
