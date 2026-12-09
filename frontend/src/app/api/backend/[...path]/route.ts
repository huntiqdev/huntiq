import { NextRequest, NextResponse } from 'next/server';

export const runtime = 'nodejs';
export const dynamic = 'force-dynamic';

type RouteContext = { params: Promise<{ path: string[] }> };

const HOP_BY_HOP_HEADERS = new Set([
  'connection',
  'content-length',
  'host',
  'keep-alive',
  'proxy-authenticate',
  'proxy-authorization',
  'te',
  'trailer',
  'transfer-encoding',
  'upgrade',
]);

async function proxy(request: NextRequest, context: RouteContext) {
  const { path } = await context.params;
  const backendBase = (process.env.BACKEND_URL || process.env.INTERNAL_API_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');
  const backendPath = (path || []).map((segment) => encodeURIComponent(segment)).join('/');
  const target = new URL(`/api/${backendPath}`, backendBase);
  target.search = request.nextUrl.search;

  const headers = new Headers(request.headers);
  for (const name of HOP_BY_HOP_HEADERS) headers.delete(name);
  // The browser authenticates with HttpOnly cookies. Do not forward script supplied bearer tokens.
  headers.delete('authorization');
  headers.delete('x-forwarded-for');
  headers.delete('x-real-ip');

  const init: RequestInit & { duplex?: 'half' } = {
    method: request.method,
    headers,
    cache: 'no-store',
    redirect: 'manual',
  };
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    // Stream potentially large uploads through the BFF instead of buffering
    // the full body in frontend server memory.
    init.body = request.body;
    init.duplex = 'half';
  }

  const upstream = await fetch(target, init);
  const responseHeaders = new Headers();
  upstream.headers.forEach((value, name) => {
    if (!HOP_BY_HOP_HEADERS.has(name.toLowerCase()) && name.toLowerCase() !== 'set-cookie') {
      responseHeaders.set(name, value);
    }
  });

  const getSetCookie = (upstream.headers as Headers & { getSetCookie?: () => string[] }).getSetCookie;
  const setCookies = getSetCookie ? getSetCookie.call(upstream.headers) : [];
  for (const cookie of setCookies) responseHeaders.append('set-cookie', cookie);

  const body = request.method === 'HEAD' || upstream.status === 204 || upstream.status === 304 ? null : upstream.body;
  return new NextResponse(body, { status: upstream.status, headers: responseHeaders });
}

export const GET = proxy;
export const HEAD = proxy;
export const POST = proxy;
export const PUT = proxy;
export const PATCH = proxy;
export const DELETE = proxy;
export const OPTIONS = proxy;
