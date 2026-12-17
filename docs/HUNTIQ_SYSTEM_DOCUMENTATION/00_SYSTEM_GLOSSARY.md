# HUNTIQ System Glossary

**Document ID:** 00_SYSTEM_GLOSSARY  
**Pillar:** Root  
**Status:** ACTIVE

This glossary defines terms used across all HUNTIQ documentation pillars. Terms are listed alphabetically. Where a term maps directly to a database column or Go type, that reference is noted.

---

## A

**Access Token** — Short-lived JWT (15-minute TTL) issued at login or refresh. Signed with `JWT_SECRET`. Carried in the `Authorization: Bearer` header on all authenticated API calls.

**Admin Enterprise Role** — One of 30 fine-grained enterprise role constants defined in `backend/internal/models/passkey.go`, grouped into 6 departments (Executive & Strategic Governance; Cybersecurity/SOC/Trust & Safety; Banking/Treasury/Tax; VIP Concierge & Growth; Marketplace Operations & KYC; Catalog/Taxonomy/Logistics/Support). The constants block also defines a `moderator` alias for `content_moderator` and legacy `super`/`normal` values. Portal membership is carried per-admin via the `Portal` field on the admin hierarchy models.

**Attribute** — A typed key-value descriptor attached to a listing (e.g., brand, color, weight). Attributes are category-specific and stored in the `attributes` and `listing_attributes` tables. See `backend/internal/handler/attribute_handler.go`.

**Amharic (am)** — One of four supported UI languages. ISO 639-1 code `am`. All major copy keys have Amharic translations in `frontend/src/lib/language/am.json`.

---

## B

**Bbox (Bounding Box)** — A set of four GPS coordinates (min_lat, min_lon, max_lat, max_lon) stored in the locations table to support reverse geocoding without an external API.

**Broker** — The HUNTIQ platform itself acting as intermediary. Buyers and sellers never exchange contact details before a lead is established through the broker flow. Commissions are charged on successful connections.

---

## C

**Canonical Category** — One of 20,528 standardized category entries in the HUNTIQ taxonomy. Each entry has a system code (e.g., `SYS_PROD` for products), a path, and multilingual labels. Stored in `categories` table.

**Classification System** — One of seven top-level taxonomic groups: SYS_PROD (physical products), SYS_SRV (services), SYS_EMP (employment), SYS_GIG (gig/freelance), SYS_MED (media), SYS_OPP (opportunities), SYS_PRM (promotions/announcements).

**Commission** — Platform fee charged when a broker-mediated connection leads to a completed transaction. Rate varies by listing type and membership tier.

---

## D

**Demo Mode** — An implementation state where an external integration (e.g., Telebirr) is wired into the codebase but executes against a simulator rather than a live provider endpoint. Payments in demo mode do not transfer real money.

---

## E

**Entity** — A registered legal or informal business entity on the platform. Users can create entities and list products/services under them. Stored in the `entities` table. Handled by `backend/internal/handler/entity_handler.go`.

---

## F

**Fayda / NIDP** — Ethiopia's National Identification and Document Programme. HUNTIQ has an integration point designed (`backend/internal/handler/identity_handler.go`) but the external service is currently unavailable (`UNAVAILABLE` status).

**FP&A Engine** — Financial Planning and Analysis engine (`backend/internal/fpa/`). Provides revenue projection, cash flow, break-even, staffing cost, and sensitivity analysis calculations used in admin financial dashboards.

---

## G

**Gemini** — Google's generative AI model used for listing classification, smart search, and content assistance. Invoked via a Python subprocess (`backend/ai/script.py`) that calls the Gemini API. Governed by `backend/ai/policy.json`.

**Gold** — The second membership tier. Provides higher listing quotas and reduced commission rates compared to the normal tier. See Pillar 01 for tier comparison.

---

## J

**JWT (JSON Web Token)** — Stateless authentication token format used for marketplace user sessions. Access tokens expire after 15 minutes; refresh tokens after 7 days. Admin sessions use a separate server-validated mechanism.

---

## K

**KYC (Know Your Customer)** — Identity verification process. HUNTIQ supports two channels: phone OTP verification (active) and national ID via Fayda/NIDP (unavailable). Business-level KYC is a future requirement.

---

## L

**Lead** — A qualified expression of interest from a buyer toward a seller's listing, mediated by the broker system. Leads are tracked in the `leads` or equivalent table and have an ownership lifecycle.

**Listing** — The core unit of content on HUNTIQ. Any product, service, job, gig, rental property, or announcement posted by a user. Listings belong to a classification system and category.

---

## M

**Masterdata** — Reference data managed by administrators, including categories, locations, attributes, and system configuration values. Handled by `backend/internal/handler/masterdata_handler.go`.

**Migration** — A versioned SQL file in `backend/internal/database/migrations/`. There are 65 migrations managing the 61-table schema. Applied via `backend/internal/database/migrate.go`.

**Membership Tier** — One of four levels: `normal`, `gold`, `premium`, `ultra`. Tier determines listing quotas, feature access, commission rates, and visibility boosts.

---

## N

**Normal (tier)** — The default free membership tier. Provides basic listing and search capability with standard commission rates.

---

## O

**OTP (One-Time Password)** — A short-lived numeric code used for phone verification and login. OTPs are AES-256-GCM encrypted at rest and delivered via SMS. Phone numbers are blocked after repeated abuse. See `02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/02_AUTHENTICATION/OTP_AUTHENTICATION.md`.

**Oromo (or)** — One of four supported UI languages. ISO 639-1 code `or`. Translations in `frontend/src/lib/language/or.json`.

---

## P

**Premium** — The third membership tier. Grants additional listing visibility, lower commission, and access to premium features such as banner placements.

**Python Subprocess** — The mechanism by which the Go backend invokes the Gemini AI. The Go process spawns `backend/ai/script.py` as a child process, passes JSON via stdin, and reads results from stdout. Managed in `backend/internal/ai/python_process.go`.

---

## R

**Refresh Token** — Long-lived token (7 days) stored server-side or in a httpOnly cookie that allows the client to obtain a new access token without re-authenticating. Rotated on every use to prevent replay attacks.

**Referral** — A programme where existing users invite new users and earn credit or commission. Tracked in the `referrals` table and administered through `backend/internal/handler/referral_handler.go`.

**Reverse Geocoding** — Translating GPS coordinates to a named location (region/zone/woreda/kebele). HUNTIQ implements this locally using bounding boxes in the locations table, without calling an external geocoding API.

---

## S

**Seed** — The process of loading initial/reference data into the database. Run via `backend/cmd/seed/main.go`. Populates categories, locations, and system configuration.

**Session** — For marketplace users: stateless (JWT-based). For admin users: server-validated with a session record in the database.

**Sub-role** — See *Admin Sub-Role*.

---

## T

**Telebirr** — Ethiopia's dominant mobile money service operated by Ethio Telecom. HUNTIQ has integrated Telebirr for membership upgrades and listing fee payments, but the integration runs in demo mode (no real money transfer). Handled by `backend/internal/handler/telebirr_handler.go`.

**Tigrinya (ti)** — One of four supported UI languages. ISO 639-1 code `ti`. Translations in `frontend/src/lib/language/ti.json`.

**Transaction** — A financial record capturing a payment event: amount, currency (ETB), status, provider reference, and participant IDs. Stored in the `transactions` table.

---

## U

**Ultra** — The highest membership tier. Provides maximum listing quotas, lowest commission rates, priority support, and exclusive marketplace features. Administered via `backend/internal/handler/ultra_handler.go`.

---

## W

**Wallet** — An internal balance account per user. Can receive credits from referrals or partial refunds. Managed by `backend/internal/handler/wallet_handler.go`.

**Woreda** — An administrative division of Ethiopia, below Zone level. Part of the 4-level hierarchy: Region → Zone → Woreda → Kebele. All 417 location nodes are structured in this hierarchy.

## B
**Background Worker** — One of four recurring jobs in `backend/internal/worker/`, started at boot from `cmd/api/main.go` behind a shared wait group and request-scoped context: the expiry job (expires listings and buyer/seller tiers, 1-hour ticker), unverified-user cleanup (6-hour ticker), OTP cleanup, and commission confirmation (1-hour ticker). Each run is recorded in the `job_execution_log` table via the package's shared job logger.

## E
**EmailSender** — The OTP email delivery interface declared in `backend/internal/service/auth_service.go` (`SendOTP(to, code, purpose string) error`), injected via `AuthService.WithEmailSender`. No provider implementation (SendGrid/SES/SMTP) is injected in the current deployment; when the `otp_gateway` platform setting selects email without an injected sender, OTP codes are written to server logs only.
