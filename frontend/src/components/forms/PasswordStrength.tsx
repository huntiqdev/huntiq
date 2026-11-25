'use client';

interface PasswordStrengthProps {
  password: string;
  phone?: string;
  className?: string;
}

interface Rule {
  id: string;
  label: string;
  test: (pw: string, phone?: string) => boolean;
}

function extractDigits(s: string): string {
  return s.replace(/\D/g, '');
}

function checkNotPhone(pw: string, phone?: string): boolean {
  if (!/^\d{6}$/.test(pw)) return true; // Checked once 6 digits
  if (!phone) return true;
  const digits = extractDigits(phone);
  if (digits.length >= 6) {
    const rev = digits.split('').reverse().join('');
    if (digits.includes(pw) || rev.includes(pw)) {
      return false;
    }
  }
  return true;
}

function checkNotConsecutive(pw: string): boolean {
  if (!/^\d{6}$/.test(pw)) return false;
  const d = pw.split('').map(Number);
  let inc = true;
  let dec = true;
  for (let i = 0; i < 5; i++) {
    if (d[i + 1] - d[i] !== 1) inc = false;
    if (d[i] - d[i + 1] !== 1) dec = false;
  }
  return !inc && !dec;
}

function checkNoDigitRepeatedMoreThanTwice(pw: string): boolean {
  if (!/^\d+$/.test(pw)) return false;
  const freq: Record<string, number> = {};
  for (const ch of pw) {
    freq[ch] = (freq[ch] || 0) + 1;
    if (freq[ch] > 2) return false;
  }
  return true;
}

function checkMinDistinct(pw: string): boolean {
  if (!/^\d+$/.test(pw)) return false;
  const unique = new Set(pw.split(''));
  return unique.size >= 3;
}

export const RULES: Rule[] = [
  {
    id: 'length_digits',
    label: 'Exactly 6 digits (numbers only)',
    test: (pw: string) => /^\d{6}$/.test(pw),
  },
  {
    id: 'not_phone',
    label: 'Not part of your phone number',
    test: (pw: string, phone?: string) => checkNotPhone(pw, phone),
  },
  {
    id: 'not_consecutive',
    label: 'Not consecutive (123456 or 654321)',
    test: (pw: string) => checkNotConsecutive(pw),
  },
  {
    id: 'repeat_limit',
    label: 'No number repeated > 2 times',
    test: (pw: string) => checkNoDigitRepeatedMoreThanTwice(pw),
  },
  {
    id: 'min_distinct',
    label: 'At least 3 different numbers',
    test: (pw: string) => checkMinDistinct(pw),
  },
];

export function validatePasswordStrength(
  password: string,
  phone?: string
): { valid: boolean; message: string; errKey?: string } {
  if (!password) {
    return { valid: false, message: 'Password is required' };
  }
  if (!/^\d{6}$/.test(password)) {
    return {
      valid: false,
      message: 'Password must be exactly 6 digits (numbers only)',
      errKey: 'account_password_must_be_6_digits',
    };
  }

  // Not phone substring (forward or reversed)
  if (phone && !checkNotPhone(password, phone)) {
    return {
      valid: false,
      message: 'Password cannot match or be part of your phone number',
      errKey: 'account_password_phone_substring',
    };
  }

  // Not consecutive increasing or decreasing
  if (!checkNotConsecutive(password)) {
    return {
      valid: false,
      message: 'Password cannot be consecutive numbers (e.g. 123456 or 654321)',
      errKey: 'account_password_consecutive',
    };
  }

  // No number repeated > 2 times
  if (!checkNoDigitRepeatedMoreThanTwice(password)) {
    return {
      valid: false,
      message: 'No number can be repeated more than 2 times',
      errKey: 'account_password_repeat_limit',
    };
  }

  // At least 3 different numbers
  if (!checkMinDistinct(password)) {
    return {
      valid: false,
      message: 'Password must contain at least 3 different numbers',
      errKey: 'account_password_min_distinct',
    };
  }

  return { valid: true, message: '' };
}

export default function PasswordStrength({
  password,
  phone,
  className = '',
}: PasswordStrengthProps) {
  if (!password) return null;

  const passed = RULES.filter(r => r.test(password, phone)).length;
  const total = RULES.length;
  const pct = (passed / total) * 100;

  const strengthColor =
    pct <= 20
      ? 'bg-red-500'
      : pct <= 40
      ? 'bg-orange-500'
      : pct <= 80
      ? 'bg-yellow-500'
      : 'bg-emerald-500';

  const strengthLabel =
    pct <= 20
      ? 'Weak'
      : pct <= 40
      ? 'Fair'
      : pct <= 80
      ? 'Good'
      : 'Compliant';

  return (
    <div className={`space-y-2 ${className}`}>
      {/* Bar */}
      <div className="flex items-center gap-2">
        <div className="flex-1 h-1.5 bg-zinc-200 dark:bg-white/10 rounded-full overflow-hidden">
          <div
            className={`h-full rounded-full transition-all duration-300 ${strengthColor}`}
            style={{ width: `${pct}%` }}
          />
        </div>
        <span
          className={`text-[10px] font-black uppercase tracking-wider ${
            pct <= 20
              ? 'text-red-500'
              : pct <= 40
              ? 'text-orange-500'
              : pct <= 80
              ? 'text-yellow-500'
              : 'text-emerald-500'
          }`}
        >
          {strengthLabel} ({passed}/{total})
        </span>
      </div>

      {/* Rules checklist */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-x-3 gap-y-1">
        {RULES.map(rule => {
          const ok = rule.test(password, phone);
          return (
            <div key={rule.id} className="flex items-center gap-1.5">
              <div
                className={`w-3.5 h-3.5 rounded-full flex items-center justify-center shrink-0 transition-colors ${
                  ok ? 'bg-emerald-500 text-white' : 'bg-zinc-200 dark:bg-white/10 text-zinc-400 dark:text-white/30'
                }`}
              >
                {ok ? (
                  <svg width="8" height="8" viewBox="0 0 8 8" fill="none">
                    <path
                      d="M1.5 4L3 5.5L6.5 2"
                      stroke="currentColor"
                      strokeWidth="1.5"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    />
                  </svg>
                ) : (
                  <span className="w-1.5 h-1.5 rounded-full bg-zinc-400 dark:bg-white/30" />
                )}
              </div>
              <span
                className={`text-[10px] leading-tight ${
                  ok
                    ? 'text-emerald-600 dark:text-emerald-400 font-medium'
                    : 'text-zinc-500 dark:text-white/40'
                }`}
              >
                {rule.label}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}
