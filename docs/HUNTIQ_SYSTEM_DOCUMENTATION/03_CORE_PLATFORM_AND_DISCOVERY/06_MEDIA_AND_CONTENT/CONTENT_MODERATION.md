# Content Moderation

**Document ID:** 03/06/CONTENT_MODERATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Moderation Overview

Content moderation ensures that listings on HUNTIQ comply with the platform's policies and Ethiopian legal requirements. Moderation combines automated AI checking with manual admin review.

## Automated Moderation (AI Policy Check)

Every new listing and every significant edit triggers an automated content policy check:
1. The listing title and description are sent to `backend/internal/ai/service.go`.
2. The AI service uses the policy file at `backend/ai/policy.json` to evaluate the content.
3. The policy defines:
   - Prohibited items/services categories (weapons, narcotics, counterfeit goods, etc.)
   - Suspicious phrase patterns (advance fee fraud templates, misleading investment claims)
   - Price inconsistency triggers (price dramatically below market suggests counterfeit or fraud)
4. If the policy check returns a flag: listing → PENDING_REVIEW status.
5. If the policy check passes: listing → ACTIVE (auto-published).

The Python subprocess (`backend/ai/script.py`) communicates with Gemini to evaluate content against the policy.

## Manual Moderation (Admin Review Queue)

Listings in PENDING_REVIEW status appear in the admin operations portal (`frontend/src/app/admin/operations/page.tsx`).

An operations sub-role admin reviews:
- The listing content (title, description, images, category, price)
- The specific AI flag that triggered the hold
- The seller's account history

Admin decisions:
- **Approve:** Listing goes to ACTIVE
- **Reject:** Listing is rejected with a reason category
- **Request Changes:** Listing returns to the seller with feedback (future feature)

## User-Reported Content

**Status:** PARTIAL — Users can report listings they believe violate platform policies. Reports are routed to the operations review queue. Full report management UI is in `frontend/src/app/admin/trust-safety/page.tsx`.

## Prohibited Content Categories

Based on `backend/ai/policy.json`, prohibited categories include (non-exhaustive):
- Weapons, ammunition, explosive materials
- Illegal drugs and controlled substances
- Counterfeit currency or identity documents
- Human trafficking-adjacent content
- Pyramid/multi-level marketing schemes
- Advance fee fraud solicitations
- Pornographic or adult content
- Content that violates Ethiopian law

## Appeals for Rejected Listings

If a seller's listing is rejected, they can submit an appeal explaining why they believe the rejection was incorrect. The appeal goes to a governance sub-role admin for a second review. This protects sellers from incorrect automated or manual decisions.
