/**
 * Shared Tailwind/CSS token class strings for consistent form UI across HUNTIQ.
 * Import the constant you need — never copy-paste arbitrary hardcoded surface colors.
 */

/** Standard light/dark input field wired to semantic tokens & mobile-keyboard scroll margin */
export const INPUT_CLS =
  'hq-input px-3.5 py-2.5 text-base sm:text-sm';

/** Input with crisp contrast on raised cards/panels */
export const INPUT_CLS_LIGHT =
  'hq-input px-3.5 py-2.5 text-base sm:text-sm';

/** Input for dark modal/overlay contexts */
export const INPUT_CLS_DARK =
  'w-full bg-white/5 border border-white/15 rounded-xl px-4 py-3 min-h-[44px] text-base sm:text-sm text-white placeholder-white/40 outline-none focus:border-[#38A5FF] focus:ring-2 focus:ring-[#38A5FF]/30 scroll-mt-28 transition-all';

/** Shared label style for form sections */
export const LABEL_CLS =
  'text-xs font-black uppercase tracking-wider text-[var(--color-text-secondary)]';

/** Select / dropdown aligned with INPUT_CLS */
export const SELECT_CLS =
  'hq-input px-3.5 py-2 text-base sm:text-sm cursor-pointer';
