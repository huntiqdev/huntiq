# Account and Organization Ownership

**Document ID:** 02/07/ACCOUNT_OWNERSHIP  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; organization ownership and member operations are represented in the database and API. A transfer workflow is not established by the inspected routes.

## Personal Accounts

Personal account identity is stored in the shared `users` table. The registration and authentication model uses phone and account-role flows, but this document does not define legal ownership or transfer rights beyond the implemented account controls. No self-service account-transfer route was found in the inspected API.

## Organization Ownership and Membership

Company, government, and other legally approved organizations are stored separately from users. Organization registration links the submitting user as an active `owner` member, stores the organization ID and entity type on that user's row, and starts the organization at `SUBMITTED` verification status.

After an organization is verified, the API supports member listing, adding, role updates, and removal under `/api/organizations/me/members`. Supported member roles are `owner`, `admin`, `publisher`, `finance`, and `viewer`. The repository checks active membership and restricts selected operations to owners or admins; an organization role should not be assumed to authorize unrelated product operations without checking those routes.

Company registration requires a registration/license number and TIN. Government registration requires publishing-authority evidence and an institutional email. An administrator review route can mark an organization verified or rejected, and the service requires review notes.

## Transfer and Deactivation Boundaries

No organization ownership-transfer route was found in the route scan. The existing member update/remove operations prevent demoting or removing the sole active owner. The API and source reviewed here do not define what should happen to an organization or its listings after account deletion, suspension, legal transfer, or a dispute; those policies need an approved business workflow before being documented as behavior.

## Source Anchors

- Routes: `backend/cmd/api/routes.go`
- Registration, review, and member endpoints: `backend/internal/handler/organization_handler.go`
- Entity validation and member roles: `backend/internal/service/organization_service.go`
- Ownership and member constraints: `backend/internal/repository/organization_repo.go`
- Data types: `backend/internal/models/organization.go`
