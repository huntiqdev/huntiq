/**
 * Resolves a product image URL to a safe root-relative or absolute URL.
 * - Absolute URLs (https://... or http://... or data:...) returned as-is.
 * - Root-relative /uploads/... paths returned as root-relative URLs, leveraging Next.js proxy rewrites
 *   on both PC (localhost:3000) and mobile (e.g. 10.129.209.126:3000) without hardcoded hostnames.
 * - Bare relative paths (e.g. "product.jpg") normalized to "/uploads/product.jpg".
 * - Empty/null returns a placeholder SVG.
 */
export function resolveImageUrl(url: string | undefined | null): string {
  if (!url || typeof url !== 'string' || url.trim() === '') {
    return 'data:image/svg+xml,%3Csvg xmlns="http://www.w3.org/2000/svg" width="400" height="300" viewBox="0 0 400 300"%3E%3Crect width="400" height="300" fill="%23f4f4f5"/%3E%3Ctext x="50%25" y="50%25" dominant-baseline="middle" text-anchor="middle" font-family="sans-serif" font-size="14" fill="%23a1a1aa"%3ENo Image%3C/text%3E%3C/svg%3E';
  }
  const trimmed = url.trim();

  // If URL starts with http://localhost:8080/uploads/ or http://127.0.0.1:8080/uploads/,
  // normalize to root-relative /uploads/ so Next.js rewrites proxy it seamlessly on all devices (mobile LAN & PC)
  if (trimmed.includes(':8080/uploads/')) {
    const idx = trimmed.indexOf('/uploads/');
    if (idx !== -1) {
      return trimmed.slice(idx);
    }
  }

  if (trimmed.startsWith('http://') || trimmed.startsWith('https://') || trimmed.startsWith('data:')) {
    return trimmed;
  }
  if (trimmed.startsWith('/uploads/')) {
    return trimmed;
  }
  if (trimmed.startsWith('/')) {
    return trimmed;
  }
  return `/uploads/${trimmed}`;
}

export function isUnoptimized(_url: string): boolean {
  return false;
}
