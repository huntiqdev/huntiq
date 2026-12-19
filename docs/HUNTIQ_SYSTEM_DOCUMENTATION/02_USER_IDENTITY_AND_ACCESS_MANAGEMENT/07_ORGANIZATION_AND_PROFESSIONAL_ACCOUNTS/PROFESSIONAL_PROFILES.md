# Professional Profiles

**Document ID:** 02/07/PROFESSIONAL_PROFILES  
**Pillar:** 02 — User Identity and Access Management  
**Status:** NOT_IMPLEMENTED

## Current state

The inspected backend contains no dedicated professional-profile model, repository, or profile-management API. Therefore HUNTIQ does not currently implement the separate profile described in earlier versions of this document, including profile-specific skills, education, certifications, availability, rates, privacy controls, completeness scoring, or links from a professional profile to listings.

Some classification and listing schemas do support job or service attributes such as profession, skills, experience, availability, and application method. These are listing-specific fields and do not establish a reusable professional profile. Listings can also contain approved external URL attributes; that is not a LinkedIn account integration.

Organization accounts are a separate feature described in [Account Ownership](ACCOUNT_OWNERSHIP.md). The organization workflow should not be described as an organization professional profile.

## Planned concepts

A reusable profile could later hold a person's professional history and chosen public details, with explicit visibility controls and references from relevant service or job workflows. Such a capability needs an approved data model, API, privacy rules, and frontend workflow before it can be documented as implemented.

LinkedIn OAuth/import and automated profile-quality scoring are not implemented. See the external integration documentation for the separately described LinkedIn proposal.

## Evidence boundary

The repository search for this audit found professional-related attributes in classification/listing data and URL validation, but no dedicated profile implementation in backend models, repositories, handlers, or routes. This status is based on the inspected workspace source; no deployed frontend behavior was independently verified.
