# DOC-01-14 | Business Decision Register
**Document ID:** DOC-01-14 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Key Architectural Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Single master account | One phone = one account | Prevents fake multi-accounts; simpler identity |
| Stateless JWT for marketplace | No server session per user | Horizontal scalability |
| Stateful admin sessions | Server-validated admin sessions | Zero-trust admin security |
| Additive capabilities | buyer/seller/landlord/renter added separately | HUNTIQ is multi-purpose; anyone can list AND buy |
| Safaricom rejection | Only Ethio Telecom phones | Business policy for Ethiopian market focus |
| 6-digit numeric PIN | Not traditional password | Lower friction for mobile-first users |
| Location-first discovery | Location required before showing listings | Hyperlocal marketplace — location is primary discriminator |
| Central broker model | No goods payment processing | HUNTIQ facilitates connections, not financial settlements |
| 7 classification systems | SYS_PROD/SRV/EMP/GIG/MED/OPP/PRM | Multi-purpose platform needs dedicated taxonomies per domain |
| English fallback for i18n | Missing translation falls back to English | Prevents blank UI for incomplete translations |
| Telebirr as first payment provider | Ethiopian mobile money leader | Ethio Telecom market share in Ethiopia |
| geoblock optional | `ENABLE_ETHIOPIA_GEOBLOCK=false` default | Allows development and diaspora access when disabled |
