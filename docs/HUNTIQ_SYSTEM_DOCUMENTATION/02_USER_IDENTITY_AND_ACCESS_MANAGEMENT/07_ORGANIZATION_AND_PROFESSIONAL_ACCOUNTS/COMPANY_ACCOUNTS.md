# Organization Accounts

**Document ID:** 02/07/COMPANY_ACCOUNTS  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; organization submission, review, and member-management routes exist. Public organization profiles and verified business records are not established.

## Current Model and Routes

The backend stores organizations with integer IDs and links a registering user as an owner through organization_members. An active user membership is limited to one organization by the repository workflow. Current routes are:

- POST /api/organizations — submit an organization for verification review.
- GET /api/organizations/me — read the caller's organization and membership.
- GET/POST /api/organizations/me/members and PUT/DELETE member routes — manage existing organization members.
- Admin list and review routes under /api/admin/organizations require the relevant seller, operations, or trust/safety permission.

There is no public organization-profile route in the registered route set.

## Submission and Review

The service accepts COMPANY, GOVERNMENT, and OTHER_LEGALLY_APPROVED_ENTITY. Company submissions require a registration number and TIN. Government submissions require publishing-authority evidence and official email. The organization is initially submitted for verification review; a permitted administrator records a verified or rejected outcome with notes. The reviewer cannot be a member of the same organization.

An organization record and its submission do not verify a business registry number or prove the entity is active in the real world.

## Organization Membership

Supported member roles are owner, admin, publisher, finance, and viewer. The service adds an existing master account to a verified organization and resolves the caller's active organization membership for member operations. The reviewed routes require authentication, but do not attach a distinct permission middleware for each member role; fine-grained role enforcement must not be assumed from the role field alone. This is implemented record-level membership management, not proof that every Ultra workspace feature or listing flow executes under the member role.

Listings may store an organization_id, but an organization relationship does not itself prove verified status or authorize every user to publish for it. The owning product and organization authorization paths determine that behavior.

Source anchors: backend/internal/models/organization.go, backend/internal/service/organization_service.go, backend/internal/repository/organization_repo.go, backend/internal/handler/organization_handler.go, backend/cmd/api/routes.go, and migrations 041 and 060.
