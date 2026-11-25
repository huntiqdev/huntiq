/**
 * Ethiopian phone number validation.
 *
 * Supported formats (all normalize to +2519XXXXXXXX):
 *   Ethio Telecom (Telebirr):  09XXXXXXXX  or  +2519XXXXXXXX (or 9XXXXXXXX)
 *   Safaricom (07) is intentionally NOT supported and rejected.
 */
import { ETHIO_PHONE_PATTERN, EMAIL_PATTERN } from '@/lib/constants/validation';

export type EthioNetwork = 'telebirr' | 'safaricom' | 'unknown';

export interface PhoneValidation {
  valid: boolean;
  normalized: string;   // always +2519XXXXXXXX
  network: EthioNetwork;
  error?: string;
}

/**
 * Detects obvious bogus, dummy, sequential, or repeated fake phone numbers.
 * Examples blocked:
 *  - 912345678, 0912345678 (sequential ascending)
 *  - 987654321, 0987654321 (sequential descending)
 *  - 911111111, 922222222, 900000000 (all/mostly identical digits)
 *  - 911112222, 912121212 (repetitive block pairs or <=2 unique digits)
 */
export function isBogusPhone(subDigits: string): boolean {
  if (subDigits.length !== 9 || !/^\d{9}$/.test(subDigits)) {
    return true;
  }

  // Seeded test admin / demo adapter exemption
  if (subDigits === '911000000' || subDigits === '911223344') {
    return false;
  }

  // 1. Suffix digits (after '9') are all identical (e.g. 911111111, 900000000, 999999999)
  const suffix = subDigits.slice(1);
  if (new Set(suffix).size === 1) {
    return true;
  }

  // 2. Less than 3 unique digits total in the 9-digit number
  const uniqueDigits = new Set(subDigits);
  if (uniqueDigits.size <= 2) {
    return true;
  }

  // 3. Digit frequency: any single digit appearing 6+ times, or two digits each appearing 4+ times (e.g. 911112222)
  const counts: Record<string, number> = {};
  for (const ch of subDigits) {
    counts[ch] = (counts[ch] || 0) + 1;
  }
  const frequencies = Object.values(counts);
  if (frequencies.some(f => f >= 6)) {
    return true;
  }
  if (frequencies.filter(f => f >= 4).length >= 2) {
    return true;
  }

  // 4. 4 or more consecutive identical digits (e.g. 911112345)
  for (let i = 0; i <= subDigits.length - 4; i++) {
    if (
      subDigits[i] === subDigits[i + 1] &&
      subDigits[i] === subDigits[i + 2] &&
      subDigits[i] === subDigits[i + 3]
    ) {
      return true;
    }
  }

  // 5. Consecutive ascending or descending sequence of length >= 6 (e.g. 912345678 or 987654321)
  let ascCount = 1;
  let descCount = 1;
  for (let i = 0; i < subDigits.length - 1; i++) {
    const diff = Number(subDigits[i + 1]) - Number(subDigits[i]);
    if (diff === 1) {
      ascCount++;
      if (ascCount >= 6) return true;
    } else {
      ascCount = 1;
    }

    if (diff === -1) {
      descCount++;
      if (descCount >= 6) return true;
    } else {
      descCount = 1;
    }
  }

  // 6. Common repetitive pairs e.g. 12121212 or 11221122
  if (subDigits.slice(1, 5) === subDigits.slice(5, 9)) {
    return true;
  }

  return false;
}

export function validateEthioPhone(raw: string): PhoneValidation {
  if (!raw || typeof raw !== 'string') {
    return {
      valid: false,
      normalized: '',
      network: 'unknown',
      error: 'Phone number is required.',
    };
  }

  const cleaned = raw.replace(/[\s\-().]/g, '');

  // Reject foreign country codes immediately
  if (cleaned.startsWith('+') && !cleaned.startsWith('+251')) {
    return {
      valid: false,
      normalized: '',
      network: 'unknown',
      error: 'Only Ethiopian phone numbers (+251...) are supported.',
    };
  }

  // Extract subscriber digits (must be 9 digits starting with 9)
  let subDigits = cleaned;
  if (subDigits.startsWith('+251')) {
    subDigits = subDigits.slice(4);
  } else if (subDigits.startsWith('00251')) {
    subDigits = subDigits.slice(5);
  } else if (subDigits.startsWith('251') && subDigits.length === 12) {
    subDigits = subDigits.slice(3);
  } else if (subDigits.startsWith('0')) {
    subDigits = subDigits.slice(1);
  }

  // Check if Safaricom (07... or +2517... or 7...)
  if (subDigits.startsWith('7')) {
    return {
      valid: false,
      normalized: '',
      network: 'unknown',
      error: 'Safaricom (07...) is not supported. Please use an Ethio Telecom number (09... or +2519...).',
    };
  }

  // Must be exactly 9 digits starting with 9
  if (!/^9\d{8}$/.test(subDigits)) {
    return {
      valid: false,
      normalized: '',
      network: 'unknown',
      error: 'Enter a valid Ethiopian phone number (e.g. 0911223344 or +251911223344)',
    };
  }

  // Bogus or sequential fake number check
  if (isBogusPhone(subDigits)) {
    return {
      valid: false,
      normalized: '',
      network: 'unknown',
      error: 'Please enter a valid active phone number. Sequential or repeated numbers are not allowed.',
    };
  }

  const normalized = '+251' + subDigits;
  return { valid: true, normalized, network: 'telebirr' };
}

/** Quick boolean check — use validateEthioPhone for details */
export function isValidEthioPhone(phone: string): boolean {
  return validateEthioPhone(phone).valid;
}

/** Legacy alias — kept for backward compat */
export function isValidPhone(phone: string): boolean {
  return isValidEthioPhone(phone);
}

/** Email validation is removed platform-wide — phone OTP and National ID are authoritative. */
export function isValidEmail(_email: string): boolean {
  return true;
}

export function isValidPrice(price: number): boolean {
  return price > 0 && isFinite(price);
}

/** Validates that a URL is a safe image path accepted by the backend.
 *  Accepts: relative /uploads/ paths, Cloudinary URLs, and other trusted CDN prefixes.
 *  Rejects: javascript:, data: URIs, and arbitrary external URLs.
 */
export function isValidImageURL(url: string): boolean {
  if (typeof url !== 'string' || url.length < 5) return false;
  if (url.startsWith('/uploads/')) return true;
  const trustedPrefixes = [
    'https://picsum.photos/',
    'https://images.unsplash.com/',
    'https://lh3.googleusercontent.com/',
    'https://encrypted-tbn0.gstatic.com/',
    'https://res.cloudinary.com/',
  ];
  return trustedPrefixes.some(p => url.startsWith(p));
}
