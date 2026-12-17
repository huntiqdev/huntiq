# DOC-06-04-03 | LinkedIn Professional Matching
**Pillar:** 06 | **Status:** NOT_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
LinkedIn professional matching is NOT implemented. No LinkedIn API calls, job matching algorithms, or professional profile synchronization exist.

## Background
HUNTIQ's employment (SYS_EMP) and gig (SYS_GIG) classification systems could benefit from professional matching. The taxonomy includes LinkedIn-specific categories ("LinkedIn B2B Lead Generation").

## Proposed Future Architecture (P3)
Consent-based professional opportunity matching:
1. User grants LinkedIn data consent (explicit opt-in)
2. Import: skills, work history, education (with user permission)
3. AI matching: compare professional profile against SYS_EMP/SYS_GIG listings
4. Recommendations: show relevant job/gig opportunities based on skills

## Consent Requirements
- Explicit opt-in per data type
- Revocable at any time
- Data minimization: import only what's needed for matching
- LinkedIn terms of service compliance required
- GDPR-equivalent consent for Ethiopian users
