# Professional Profiles

**Document ID:** 02/07/PROFESSIONAL_PROFILES  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Purpose

Professional profiles are enhanced user profiles for service providers, freelancers, consultants, and job seekers. They extend the standard user profile with fields that communicate professional credentials, skills, and experience to potential clients or employers.

## Professional Profile Fields

In addition to standard profile fields, a professional profile includes:

- `profession` — primary occupation or professional title
- `skills` — a list of skills/competencies (selected from a taxonomy or free-text)
- `experience_years` — years of experience in the profession
- `education` — educational background (degree, institution, year — structured or free-text)
- `certifications` — professional certifications held
- `portfolio_url` — link to work portfolio (external URL)
- `availability` — full-time, part-time, freelance, not available
- `hourly_rate` — expected hourly rate in ETB (optional)
- `languages_spoken` — languages the professional communicates in
- `location_preference` — willing to work in which locations

## LinkedIn Import (Future)

**Status:** NOT_IMPLEMENTED — LinkedIn OAuth integration is not implemented. LinkedIn's professional data (employment history, skills, recommendations) would significantly enrich professional profiles.

The `06_COMMUNICATION_AND_EXTERNAL_INTEGRATIONS/04_EXTERNAL_SERVICE_INTEGRATIONS/LINKEDIN_LOGIN.md` document describes the future LinkedIn OAuth design.

## Professional Profile Visibility

Professional profiles are public by default for fields the user chooses to populate. Users control which fields are visible through privacy settings.

## Profile Quality Score

**Status:** NOT_IMPLEMENTED — A future feature would compute a profile completeness/quality score based on populated fields (photo + bio + skills + experience = high quality). Higher-quality profiles would receive a minor visibility boost in search results.

## Relationship to Listings

A professional profile owner can link their SYS_SRV (services) or SYS_GIG (gig/freelance) listings to their professional profile. This allows buyers to view the full professional background of a service provider from the listing page.

## Relationship to SYS_EMP Listings

Job seekers can apply to SYS_EMP listings through the broker connection flow. The employer, upon accepting the lead, receives access to the applicant's professional profile and resume.

## Professional Profile for Organizations

Organizations (company accounts) can also have professional profiles, which include company size, industry sector, year established, and a list of products/services offered. This is distinct from an individual professional profile.
