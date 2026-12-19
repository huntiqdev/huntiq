# Job and Career Listings

**Document ID:** 04/10/JOB_AND_CAREER_OPPORTUNITIES  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** PARTIALLY_IMPLEMENTED

## Current listing model

Employment categories are represented in HUNTIQ's classification data and use the shared product/listing model. Job-related fields such as profession, employment type, experience, skills, salary range, deadline, and application method may be represented as listing attributes where configured for a category.

Job seekers can browse and search these listings using the common listing discovery flow. The available connection path is the generic listing enquiry at POST /api/orders, creating an order_requests record. It is not a dedicated job-application system.

## Limits

The inspected code does not establish a CV or reusable professional-profile attachment, interview scheduling, employer applicant-management workflow, or an on-platform hiring outcome. The generic enquiry status records communication states; accepting an enquiry does not represent an interview or hire.

No SYS_EMP-specific commission or accepted-lead fee rule was found. Seller-reported transaction agreements are a separate unverified workflow and do not calculate broker fees. LinkedIn login and professional matching are not implemented; see [LinkedIn Login](../../06_COMMUNICATION_AND_EXTERNAL_INTEGRATIONS/04_EXTERNAL_SERVICE_INTEGRATIONS/LINKEDIN_LOGIN.md) and [Professional Profiles](../../02_USER_IDENTITY_AND_ACCESS_MANAGEMENT/07_ORGANIZATION_AND_PROFESSIONAL_ACCOUNTS/PROFESSIONAL_PROFILES.md).

## Implementation references

- Shared listing and classification behavior: backend/internal/service/product_service.go
- Configured category attributes: classification data and attribute repositories
- Generic enquiry workflow: backend/internal/service/seller_service.go, backend/internal/repository/seller_repo.go
