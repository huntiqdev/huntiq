# Account Suspension

**Document ID:** 02/05/ACCOUNT_SUSPENSION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Suspension Overview

Account suspension is a reversible action that prevents a user from accessing marketplace features. It is distinct from a permanent ban. Suspension can be triggered by admin action or by automated fraud detection.

## Suspension Triggers

### Admin-Initiated Suspension
An admin with the security sub-role (`sec:account:suspend`) can suspend a user after reviewing evidence of:
- Fraudulent listings (fake goods, misrepresentation)
- Broker circumvention (attempting to bypass the platform's mediation)
- Abusive behavior (harassment, threatening messages)
- Payment fraud
- Multiple account creation by the same person
- Policy violations reported by other users

### Automated Suspension Triggers
The system can automatically flag or suspend accounts based on:
- OTP abuse (10+ failed verifications in 24 hours) → Phone blocked (not full suspension, but functional block)
- Listing rejection pattern (many listings flagged by content policy)
- Unusual lead initiation rate that exceeds abuse thresholds

## Suspension Effects

When an account is suspended:
- The user cannot log in (middleware returns `403 Forbidden` with `account_suspended`)
- All the user's active listings are paused (not visible in search)
- Pending leads initiated by the user are cancelled
- Pending leads against the user's listings are notified as unavailable
- Referral rewards are frozen (not credited during suspension)
- The user's membership timer continues to run (subscription is not paused)

## Suspension Notification

The user is notified via SMS when their account is suspended, with:
- The reason for suspension (at the category level — specific evidence is not disclosed)
- Instructions to submit an appeal
- Contact information for the appeals process

## Suspension Record

Suspension events are recorded in the admin audit table with:
- Admin ID who performed the action
- Suspension reason category
- Timestamp
- Supporting evidence reference (e.g., listing ID, report ID)

## Appeal Process

The suspended user can submit an appeal:
1. User accesses a limited appeal endpoint (accessible even when suspended).
2. User submits their response to the suspension reason.
3. Appeal enters the admin governance queue.
4. A governance sub-role admin reviews the appeal and the evidence.
5. Decision: reinstate (suspension lifted) or uphold (suspension maintained or escalated to permanent ban).

## Reinstatement

On reinstatement:
- Account status is set back to `ACTIVE`
- All paused listings are reactivated
- User is notified via SMS
- The suspension record remains in the audit trail

## Permanent Ban

If the appeal is denied and the violation is severe, or if the user has repeated violations, the admin can escalate from suspension to permanent ban. A permanent ban is irreversible through normal channels and requires super admin override.
