# DOC-01-13 | Non-Functional Requirements
**Document ID:** DOC-01-13 | **Pillar:** 01 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10

## Languages
4 Ethiopian languages: English, Amharic, Afaan Oromoo, Tigrinya  
Status: ✅ IMPLEMENTED — all UI strings in JSON language files, English fallback

## Performance
- Settings cache with singleflight (1-min TTL) prevents DB stampede
- In-memory isActive cache (10k entries, 10s TTL) on every request
- Full-text search via tsvector + GIN index
- Trigram fuzzy search (pg_trgm)
- PostgreSQL connection pool: max 25, min 5

## Security
- bcrypt cost 12, AES-256-GCM OTP, JWT HS256
- Phone bogus detection, OTP rate limiting, phone blocking
- Status: ✅ IMPLEMENTED for most controls

## Availability
- 5 background workers with graceful shutdown (WaitGroup, context cancellation)
- Automatic migration + seed on startup
- Status: ⚠️ Single instance — no HA currently

## Scalability
- Stateless JWT architecture (marketplace) allows horizontal scaling
- Redis cache layer available but optional
- FP&A module includes 20M DAU capacity planning
- Status: ⚠️ Not tested under load

## Accessibility
- Responsive layout (xs:375px through 2xl:1536px breakpoints)
- Minimum touch targets 44px
- 4-language support
- Status: ⚠️ Partially validated
