# HUNTIQ Admin System — Issue Report
> Reconnaissance-only audit. No code was changed.
> Date: 2026-12-10 | Severity: Critical / Medium / Low / Info

---

## How the system is supposed to work (your intent)

Each department sees only their domain:
- **Security team** → threats, logs, SOC telemetry
- **Finance team** → transactions, revenue, tax, FP&A
- **Operations team** → KYC, inspection, disputes, appeals
- **Moderation team** → listings, trust & safety, bans
- **Support team** → user queries, refunds, appeals

The system has 6 dedicated consoles + a shared `/admin/*` section.

---

## The Core Problem

There are **two separate gate layers** and they disagree with each other:

```
Layer 1: Sidebar visibility     — controls which links APPEAR in the menu
Layer 2: Page-level guard        — controls whether the PAGE actually blocks the user

Most pages only have Layer 1. No Layer 2.
Any admin who knows the URL can bypass the sidebar and reach any page directly.
```

---

## CRITICAL ISSUES — Direct URL bypass gives unauthorized access

These 5 pages have **zero page-level auth check**. Any logged-in admin
who types the URL in the browser address bar gets full access regardless of role.

---

### ISSUE-01 · `/admin/trust-safety` — Any admin can ban users

| Field | Detail |
|-------|--------|
| **Severity** | 🔴 Critical |
| **Affected page** | `/admin/trust-safety` |
| **Supposed to access** | `platform_owner`, `platform_admin`, `security_admin`, `operations_admin`, `moderator` |
| **Who can actually access** | **Every admin account** (44 out of 44) |
| **What they can do** | View all abuse reports · Issue user warnings · **Suspend accounts** · **Permanently ban users** · Dismiss reports |
| **How** | No `canAccess` check, no `router.push` redirect, no empty-state block in the page component |
| **Guard exists** | Sidebar only (the link is filtered — but the URL is not) |
| **Example attack** | A `support_agent` navigates to `http://localhost:3000/admin/trust-safety` directly → sees all abuse cases → clicks "Ban Account" on any user |

---

### ISSUE-02 · `/admin/verification` — Any admin can approve/reject KYC documents

| Field | Detail |
|-------|--------|
| **Severity** | 🔴 Critical |
| **Affected page** | `/admin/verification` |
| **Supposed to access** | `platform_owner`, `platform_admin`, `operations_admin`, `kyc_verification_officer` |
| **Who can actually access** | Every admin |
| **What they can do** | View all submitted National IDs and business licenses · **Approve KYC** (grants seller verified badge) · **Reject KYC** (blocks seller from listing) |
| **How** | No page-level guard |
| **Impact** | A `taxonomy_architect` or `gold_concierge` can approve fake identities or reject legitimate sellers |

---

### ISSUE-03 · `/admin/appeals` — Any admin can approve/deny account appeals

| Field | Detail |
|-------|--------|
| **Severity** | 🔴 Critical |
| **Affected page** | `/admin/appeals` |
| **Supposed to access** | `platform_owner`, `platform_admin`, `operations_admin`, `appeals_officer` |
| **Who can actually access** | Every admin |
| **What they can do** | Approve appeals (restores banned accounts) · Reject appeals (confirms permanent bans) |
| **How** | No page-level guard |
| **Impact** | A `soc_analyst` can reinstate banned fraudsters or permanently lock out legitimate users |

---

### ISSUE-04 · `/admin/refunds` — Any admin can approve/reject financial refunds

| Field | Detail |
|-------|--------|
| **Severity** | 🔴 Critical |
| **Affected page** | `/admin/refunds` |
| **Supposed to access** | `platform_owner`, `platform_admin`, `operations_admin`, `dispute_refund_officer` |
| **Who can actually access** | Every admin |
| **What they can do** | View all refund requests with amounts · **Approve refunds** (triggers money movement) · **Reject refunds** |
| **How** | No page-level guard |
| **Impact** | A `content_moderator` can approve unlimited ETB refunds |

---

### ISSUE-05 · `/admin/operations` — Any admin can read internal system architecture

| Field | Detail |
|-------|--------|
| **Severity** | 🔴 Critical |
| **Affected page** | `/admin/operations` |
| **Supposed to access** | `platform_owner`, `platform_admin`, `security_admin`, `operations_admin` |
| **Who can actually access** | Every admin |
| **What they can do** | View background job names and schedules · Database table sizes · Stuck job details · Internal server health metrics |
| **How** | No page-level guard. Page fetches data the moment `user?.token` is available, with no role check at all |
| **Impact** | Any admin can map internal infrastructure. High reconnaissance value for insider attacks |

---

## MEDIUM ISSUES — Wrong data shown, misleading UI, partial blocks

---

### ISSUE-06 · `/admin/dashboard` — Renders hardcoded fake data for all roles

| Field | Detail |
|-------|--------|
| **Severity** | 🟡 Medium |
| **Affected page** | `/admin/dashboard` |
| **Problem** | The dashboard fetches live analytics **only** if `hasAdminPermission('analytics')`. For all other roles, `stats = {}`. All numbers become `0`. BUT the page still renders every KPI card, chart, and table |
| **Hardcoded static values visible to all roles** | `"98.5% Overall Compliance"` · `"1,250 Audit Checks"` · `"0.48 s Avg Roundtrip Time"` · `"1,500/min Rate Limit"` · `"100K Assets Media Quota"` · `"182,450 Requests"` |
| **Impact** | A `moderator` or `support_agent` sees a fully rendered enterprise dashboard with fake performance data. They cannot tell which numbers are real and which are hardcoded. |
| **Expected behavior** | Non-analytics roles should see a **role-specific dashboard** showing only their domain data (e.g., moderator sees pending listings count; support sees open tickets count) |

---

### ISSUE-07 · `/admin/logs` — Shows a "permission denied" panel instead of redirecting

| Field | Detail |
|-------|--------|
| **Severity** | 🟡 Medium |
| **Affected page** | `/admin/logs` |
| **Problem** | The page renders an empty-state panel: "Security Administrator or Platform Owner access required". The user stays on `/admin/logs` and sees this message. |
| **Expected behavior** | Unauthorized user should be redirected to `/admin/dashboard` or their own console, not shown a blocked page on the wrong URL |
| **Who is affected** | Any role not in `isPlatformOwner \|\| isSecurityAdmin \|\| isSuperAdmin \|\| hasAdminPermission('logs')` |
| **Note** | `/admin/settings` correctly redirects. Logs should do the same. |

---

### ISSUE-08 · `/admin/finance` and `/admin/profit` — Blocked but no redirect

| Field | Detail |
|-------|--------|
| **Severity** | 🟡 Medium |
| **Affected pages** | `/admin/finance` · `/admin/profit` |
| **Problem** | Both pages render a full-page "Financial Authorization Required" block when unauthorized, but stay at the URL. User can see the block UI which reveals the page exists and what it does. |
| **Expected behavior** | Redirect to `/admin/dashboard` or the user's own console |

---

### ISSUE-09 · Dedicated consoles have role lists that differ from the backend

| Field | Detail |
|-------|--------|
| **Severity** | 🟡 Medium |
| **Issue A** | `/executive-console` frontend guard allows: `platform_owner`, `super`, `gov_compliance_officer`, `legal_counsel`, `ciso`. Backend also allows: **`hr_director`** and **`finance_director`**. Result: `hr_director` and `finance_director` log in at `/executive-console/login`, pass backend auth, but get redirected on the frontend page. They cannot access their console at all. |
| **Issue B** | `/platform-console` frontend guard does not include **`vip_account_director`**. Backend `RequirePortal("platform")` does. Same result — `vip_account_director` is locked out of the platform console despite having backend permission. |
| **Impact** | These 3 role types (HR Director, Finance Director, VIP Account Director) exist in the DB (IDs 205, 211, 216) and are logged in but cannot access their intended console. |

---

### ISSUE-10 · Sidebar shows Moderation Console link to Operations roles — link leads to redirect

| Field | Detail |
|-------|--------|
| **Severity** | 🟡 Medium |
| **Affected roles** | `operations_admin`, `kyc_verification_officer`, `product_inspection_officer`, `dispute_refund_officer`, `appeals_officer` |
| **What happens** | The sidebar's `visible` rule for `/moderation-console` includes `isOperationsAdmin`. The Operations team sees a "Trust & Moderation" link in their sidebar. They click it and immediately get redirected to `/moderation-console/login`. |
| **User experience** | Clicking a sidebar link redirects you to a login page. Confusing and broken. |
| **Fix needed** | Remove `isOperationsAdmin` from the moderation console sidebar link `visible` condition |

---

## LOW ISSUES — Navigation, labeling, role feedback

---

### ISSUE-11 · Five stub login pages return 404 with no explanation

| Field | Detail |
|-------|--------|
| **Severity** | 🔵 Low |
| **Pages** | `/admin/ceo-login` · `/admin/owner-login` · `/admin/platform-login` · `/admin/security-login` · `/admin/staff-login` |
| **Problem** | All return Next.js `notFound()` with no message. If an admin types one of these URLs expecting a login form, they get a blank 404. |
| **Fix** | Add a redirect to the correct real login URL, or at minimum a 404 message that says "Use /executive-console/login instead" |

---

### ISSUE-12 · `/admin/dashboard` — Shows `isSuperAdmin` label for all non-platform-owner roles

| Field | Detail |
|-------|--------|
| **Severity** | 🔵 Low |
| **Affected page** | `/admin/settings/page.tsx` (also dashboard) |
| **Problem** | The subtitle says "Super Admin Full Control" vs. "Manager Scope" — but `isSuperAdmin` in AuthContext resolves `true` for `platform_owner` only. All other roles see "Manager Scope" even if they are CISO, Finance Director, etc. No role-specific label. |
| **Expected** | Each role should see their own role name as the subtitle (e.g., "Security Administrator", "Finance Director") |

---

### ISSUE-13 · `approvals` page has `visible: true` — all 44 admins see it

| Field | Detail |
|-------|--------|
| **Severity** | 🔵 Low |
| **Affected page** | `/admin/approvals` |
| **Problem** | Sidebar sets `visible: true` with no role filter. Every admin including night-shift moderators and support agents sees "OTP & Payment Approvals" in their sidebar. |
| **Question** | Is this intentional? If only platform owners and operations admins should handle approvals, the `visible` flag needs a role condition. |

---

## INFORMATION — Architecture summary

| Fact | Detail |
|------|--------|
| **Auth entry point** | `AdminLayout` redirects to `/staff/login` if `!user || !isAdmin`. Only checks binary admin flag, not sub-role. |
| **Only page that correctly redirects** | `/admin/settings` — calls `router.push('/admin/dashboard')` for unauthorized roles |
| **Pages with empty-state block (no redirect)** | `/admin/logs`, `/admin/finance`, `/admin/profit` |
| **Pages with zero guard (fully accessible to all admins)** | `/admin/operations`, `/admin/refunds`, `/admin/verification`, `/admin/trust-safety`, `/admin/appeals` |
| **Dashboard** | Generic for all roles. No role-specific view. Hardcoded data visible to all. |
| **Backend enforcement** | `RequirePortal()` and role-based middleware correctly enforce roles on API calls — but only when the API is called. The frontend pages can be rendered and their UI interacted with before any API call if the page has no guard. |
| **Correct pattern** | `settings/page.tsx` → check `canAccess` → `router.push('/admin/dashboard')` if false. This pattern needs to be applied to the 5 critical pages. |

---

## Issue Count Summary

| Severity | Count | Pages affected |
|----------|-------|---------------|
| 🔴 Critical | 5 | trust-safety, verification, appeals, refunds, operations |
| 🟡 Medium | 5 | dashboard, logs, finance, profit, 3 console role mismatches + sidebar link |
| 🔵 Low | 3 | stub 404s, role label, approvals visibility |
| **Total** | **13** | |

---

## Priority Fix Order

```
1. Add canAccess guards + router.push redirects to:
   /admin/trust-safety
   /admin/verification
   /admin/appeals
   /admin/refunds
   /admin/operations

2. Fix console frontend guards to match backend:
   Add hr_director + finance_director to executive-console
   Add vip_account_director to platform-console

3. Remove isOperationsAdmin from moderation-console sidebar link

4. Build role-specific dashboard views (or conditional sections)

5. Replace empty-state blocks in logs/finance/profit with router.push redirect

6. Set correct role labels in settings page subtitle

7. Add a role condition to approvals sidebar link
```
