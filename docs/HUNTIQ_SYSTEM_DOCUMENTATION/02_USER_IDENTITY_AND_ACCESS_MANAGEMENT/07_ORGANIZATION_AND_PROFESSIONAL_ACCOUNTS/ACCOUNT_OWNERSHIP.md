# Account Ownership

**Document ID:** 02/07/ACCOUNT_OWNERSHIP  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIAL

## Personal Account Ownership

Personal HUNTIQ accounts are owned by the individual who registered using their phone number. Ownership is tied to the phone number — it is the primary identity anchor.

**Ownership transfer:** Personal accounts cannot be transferred between individuals. If a user wants another person to take over their account activity, the new person must register their own account.

## Entity Ownership

A business entity on HUNTIQ is owned by the user who created it (`owner_user_id`). The owner has full control over the entity, including:
- Editing entity details
- Creating and managing listings under the entity
- Suspending or deleting the entity
- (Future) Inviting other users as entity managers

## Entity Ownership Transfer

**Status:** PARTIAL — The database schema likely supports changing `owner_user_id`, but no self-service ownership transfer UI is implemented.

**Current process (admin-assisted):**
1. The current owner contacts support and provides proof of the intended transfer.
2. The new owner confirms acceptance.
3. An admin updates the `owner_user_id` in the entity record.
4. Both parties are notified.

**Use cases for transfer:**
- Business changes hands (sale of the business)
- Original owner leaves; another employee takes over the business profile
- Business restructuring

## Ownership and Active Listings

If an entity's owner account is deleted or suspended, the entity's listings are affected:
- Owner suspension → entity listings paused
- Owner account deletion → entity ownership must be transferred before deletion completes; if not transferred, entity is archived

## Admin Override of Ownership

Admins with the security or governance sub-role can update entity ownership in cases of:
- Deceased owner (legal heir wants to take over)
- Disputed ownership (arbitration decision)
- Fraud recovery (entity was created using stolen identity)

All ownership changes by admin are recorded in the audit log.

## Intellectual Property Considerations

**Status:** NOT_DEFINED — The platform's terms of service define that content (listings, descriptions, photos) uploaded by a user remains the user's intellectual property, with HUNTIQ receiving a license to display and distribute it. Ownership of content and account are linked — when an account is deleted, the content license must be addressed in the deletion policy.
