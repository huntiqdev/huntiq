# LinkedIn Professional Matching

**Document ID:** DOC-06-04-03  
**Pillar:** 06 — Communication and External Integrations  
**Status:** NOT_IMPLEMENTED  
**Reviewed:** 2026-12-19

## Current state

HUNTIQ has no LinkedIn data import, LinkedIn API integration, or matching algorithm that compares an individual's LinkedIn profile with job or gig opportunities. No reusable professional-profile feature was found in the inspected backend; see [Professional Profiles](../../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/07_ORGANIZATION_AND_PROFESSIONAL_ACCOUNTS/PROFESSIONAL_PROFILES.md).

The SYS_EMP and SYS_GIG systems and their listing attributes are part of HUNTIQ's classification and opportunity workflows. A LinkedIn-related SYS_GIG category and seller-entered listing URLs do not imply professional matching.

## Future proposal

Any future matching feature would need an approved profile model, explicit data-use consent, a documented matching rule, user controls for imported data, retention and deletion behavior, and confirmation that the provider permits the proposed data access. These requirements are proposals; no import or matching behavior is implemented.

## Evidence inspected

- LinkedIn URL handling is limited to product/listing social links in `ProductForm.tsx` and product persistence.
- No LinkedIn OAuth or profile-matching routes, handlers, services, or API client were found in the inspected source.
