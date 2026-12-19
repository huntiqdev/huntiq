# User Profile

**Document ID:** 02/05/USER_PROFILE  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; authenticated buyer and seller profile endpoints exist, but this is not a public-profile or complete preference-management specification.

## Profile Endpoints

The backend exposes authenticated GET and PUT endpoints at /api/buyer/profile and /api/seller/profile. Both return the current account profile. The buyer update accepts name, email, and avatar_url. The seller update accepts name, business_name, email, avatar_url, and additional_phones. Updates require a non-empty name. A supplied non-empty avatar URL must pass the shared trusted-media/document URL validation.

These handlers deliberately accept an allowlisted body rather than binding an arbitrary user model, so role and tier fields cannot be changed through these profile requests. Seller and buyer update shapes differ.

## Separate Account Settings

Profile display name, contact privacy preferences, badge visibility, and password changes use separate endpoints and services. They are not additional fields accepted by the profile update handlers. Phone changes, notification preferences, and a user-selected location are not part of the profile update contract documented here.

The current seller and buyer profile pages provide edit forms for the fields described above and upload an avatar before saving its URL. This source review does not establish a public profile page, a rating/review system, or the older claimed profile fields such as a 500-character bio or user location from the Ethiopia seed hierarchy.

## Privacy and Verification Boundary

The profile handlers return the authenticated user's own profile. They do not define a general public-profile response contract. Phone verification, identity verification, membership, and account status are managed by their own workflows; a profile screen or returned summary field is not evidence that verification or payment has occurred.

## Source Anchors

- Backend handlers: backend/internal/handler/buyer_handler.go and backend/internal/handler/seller_handler.go
- Profile service/repository: backend/internal/service/auth_service.go, backend/internal/service/seller_service.go, and backend/internal/repository/user_repo.go
- Frontend profile forms: frontend/src/app/buyer/profile/page.tsx and frontend/src/app/seller/profile/page.tsx
- Separate display-name and privacy routes: backend/cmd/api/routes.go
