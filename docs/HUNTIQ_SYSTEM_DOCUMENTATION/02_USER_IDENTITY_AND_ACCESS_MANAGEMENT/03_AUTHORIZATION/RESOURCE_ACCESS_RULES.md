# Resource Access Rules

**Document ID:** 02/03/RESOURCE_ACCESS_RULES  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Overview

Resource access rules define which authenticated users can read, write, or delete specific data objects in HUNTIQ. These rules are enforced at the service or handler layer, after the middleware authentication and role checks pass.

## Listings

| Operation | Who Can Perform |
|---|---|
| View public listing detail | Anyone (authenticated or not) |
| Create a listing | Verified marketplace user, within tier quota |
| Edit a listing | The listing's owner only |
| Pause/unpublish a listing | The listing's owner only |
| Delete a listing | The listing's owner, OR an admin with `ops:listing:delete` |
| Approve (from review queue) | Admin with `ops:listing:review` |
| Suspend a listing | Admin with `ops:listing:delete` or `sec:account:suspend` |

## Leads / Connections

| Operation | Who Can Perform |
|---|---|
| Initiate a lead | Verified buyer, rate limit not exceeded, listing is active |
| View own initiated leads | The buyer who initiated the lead |
| Accept/reject a lead | The seller who owns the listing the lead targets |
| Mark lead as completed | The seller of the listing |
| View all leads for a listing | The listing's owner (seller) |
| View all leads system-wide | Admin with appropriate finance/operations sub-role |

## User Profiles

| Operation | Who Can Perform |
|---|---|
| View public profile | Anyone |
| Edit own profile | The profile owner (verified) |
| View full profile including contact | Admin with operations sub-role |
| Suspend account | Admin with security sub-role |
| Delete account | The account owner (self-delete, partial) OR super admin |

## Transactions

| Operation | Who Can Perform |
|---|---|
| View own transaction history | The user whose transaction it is |
| View all transactions | Admin with `fin:transaction:view` |
| Process refund | Admin with `fin:refund:approve` |
| Export transaction report | Admin with finance analytics sub-role |

## Entity (Business) Profiles

| Operation | Who Can Perform |
|---|---|
| Create entity | Verified marketplace user |
| Edit entity | The entity's owner |
| View entity profile | Anyone (public information) |
| Transfer entity ownership | The entity's owner (future feature) |
| Suspend entity | Admin with security sub-role |

## Admin Data

| Operation | Who Can Perform |
|---|---|
| View admin activity logs | Super admin, governance sub-role |
| Manage admin sub-role assignments | Super admin |
| Access financial dashboards | Admin with analytics/finance sub-role |
| Modify masterdata (categories, locations) | Admin with hierarchy sub-role |

## Ownership Enforcement

Ownership is enforced by comparing the `user_id` in the JWT claims against the resource's `owner_id` or `user_id` column in the database. This check happens in the service layer functions called from handlers. It is not enforced by SQL row-level security (not currently configured) but by explicit Go code.

If ownership check fails: `403 Forbidden` is returned.
