import { NextRequest, NextResponse } from 'next/server';
import { randomBytes } from 'node:crypto';

const JWT_COOKIE = 'hm_token';
const ADMIN_SESSION_COOKIE = 'hm_admin_session';
const SECURE = process.env.NODE_ENV === 'production';

function decodeProfile(token: string | undefined) {
  if (!token) return null;
  try {
    const encoded = token.split('.')[1];
    if (!encoded) return null;
    const claims = JSON.parse(Buffer.from(encoded, 'base64url').toString('utf8'));
    if (!claims?.user_id || !claims?.role || !claims?.exp || claims.exp * 1000 <= Date.now()) return null;
    return {
      user_id: claims.user_id,
      name: claims.name,
      display_name: claims.display_name,
      phone: claims.phone,
      role: claims.role,
      admin_role: claims.admin_role,
      buyer_tier: claims.buyer_tier,
      membership_tier: claims.membership_tier,
      seller_preference: claims.seller_preference,
      capabilities: claims.capabilities,
      avatar_url: claims.avatar_url,
      exp: claims.exp,
    };
  } catch {
    return null;
  }
}

// POST /api/auth/session — set authentication cookies after login
export async function POST(req: NextRequest) {
  try {
    const origin = req.headers.get('origin');
    const fetchSite = req.headers.get('sec-fetch-site');
    if (origin !== req.nextUrl.origin || (fetchSite && fetchSite !== 'same-origin' && fetchSite !== 'same-site')) {
      return NextResponse.json({ error: 'cross-origin session update rejected' }, { status: 403 });
    }

    const body = await req.json();
    const token = body?.token;
    const sessionToken = body?.session_token;

    if (!token && !sessionToken) {
      return NextResponse.json({ error: 'token or session_token required' }, { status: 400 });
    }

    const res = NextResponse.json({ ok: true });
    const csrfToken = randomBytes(32).toString('hex');

    // Set JWT token cookie if present
    if (token && typeof token === 'string' && token.split('.').length === 3) {
      let exp = Math.floor(Date.now() / 1000) + 60 * 60 * 24;
      try {
        const payload = JSON.parse(atob(token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')));
        if (payload.exp) exp = payload.exp;
      } catch {}
      const maxAge = Math.max(0, exp - Math.floor(Date.now() / 1000));

      res.cookies.set(JWT_COOKIE, token, {
        httpOnly: true,
        secure: SECURE,
        sameSite: 'lax',
        path: '/',
        maxAge: maxAge,
      });
      res.cookies.set('huntiq_session', token, {
        httpOnly: true,
        secure: SECURE,
        sameSite: 'lax',
        path: '/',
        maxAge: maxAge,
      });
    }

    // Set Admin Session cookie if present (WebAuthn / Passkey enterprise session)
    if (sessionToken && typeof sessionToken === 'string') {
      res.cookies.set(ADMIN_SESSION_COOKIE, sessionToken, {
        httpOnly: true,
        secure: SECURE,
        sameSite: 'lax',
        path: '/',
        maxAge: 60 * 60 * 8, // 8 hour absolute maximum
      });
    }

    res.cookies.set('huntiq_csrf', csrfToken, {
      httpOnly: false,
      secure: SECURE,
      sameSite: 'lax',
      path: '/',
      maxAge: 60 * 60 * 24 * 7,
    });

    return res;
  } catch {
    return NextResponse.json({ error: 'invalid session request' }, { status: 400 });
  }
}

// DELETE /api/auth/session — clear all session cookies on logout
export async function DELETE() {
  const res = NextResponse.json({ ok: true });
  const cookieNames = [JWT_COOKIE, 'huntiq_session', 'huntiq_refresh', 'huntiq_csrf', ADMIN_SESSION_COOKIE];
  for (const name of cookieNames) {
    res.cookies.set(name, '', {
      httpOnly: name !== 'huntiq_csrf',
      secure: SECURE,
      sameSite: 'lax',
      maxAge: 0,
      path: '/',
    });
  }
  return res;
}

// GET /api/auth/session — expose only non-secret claims for UI hydration.
// The backend validates the HttpOnly cookie before protected API data is returned.
export async function GET(req: NextRequest) {
  const token = req.cookies.get(JWT_COOKIE)?.value ?? req.cookies.get('huntiq_session')?.value ?? null;
  const res = NextResponse.json({ profile: decodeProfile(token ?? undefined) });
  res.headers.set('Cache-Control', 'no-store, no-cache, must-revalidate');
  return res;
}

