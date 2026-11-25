/** @type {import('next').NextConfig} */
// BACKEND_URL is only used for local dev proxy (next.config.js rewrites).
// In production on Vercel, rewrites are handled by vercel.json.
const backendURL = process.env.BACKEND_URL || 'http://localhost:8080';

// NEXT_PUBLIC_BACKEND_HOST is the hostname for remote image patterns (e.g. your-api.onrender.com)
const backendHost = process.env.NEXT_PUBLIC_BACKEND_HOST || '';

const remotePatterns = [
  { protocol: 'http', hostname: 'localhost', port: '8080', pathname: '/uploads/**' },
  { protocol: 'http', hostname: 'localhost', port: '3000', pathname: '/uploads/**' },
  { protocol: 'http', hostname: '127.0.0.1', port: '8080', pathname: '/uploads/**' },
  { protocol: 'http', hostname: '127.0.0.1', port: '3000', pathname: '/uploads/**' },
  { protocol: 'http', hostname: '10.129.209.126', port: '8080', pathname: '/uploads/**' },
  { protocol: 'http', hostname: '10.129.209.126', port: '3000', pathname: '/uploads/**' },
  { protocol: 'https', hostname: 'images.unsplash.com' },
  { protocol: 'https', hostname: 'plus.unsplash.com' },
  { protocol: 'https', hostname: '**.unsplash.com' },
];
if (backendHost) {
  remotePatterns.push({ protocol: 'https', hostname: backendHost, pathname: '/uploads/**' });
}

const nextConfig = {
  // Allow phone and PC LAN access without Next.js cross-origin development warnings
  allowedDevOrigins: [
    '10.129.209.126',
    '10.129.209.126:3000',
    'localhost',
    'localhost:3000',
    '127.0.0.1',
    '127.0.0.1:3000',
    '*.local',
  ],
  async rewrites() {
    // In Vercel deployments, vercel.json handles routing; for standalone node/docker servers, route to backendURL
    if (process.env.VERCEL) return [];
    return [
      { source: '/api/:path*', destination: `${backendURL}/api/:path*` },
      { source: '/uploads/:path*', destination: `${backendURL}/uploads/:path*` },
    ];
  },
  images: {
    dangerouslyAllowLocalIP: true,
    remotePatterns,
  },
};

module.exports = nextConfig;
