# Job and Career Opportunities

**Document ID:** 04/10/JOB_AND_CAREER_OPPORTUNITIES  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Classification

Job opportunities are listed under **SYS_EMP** (Employment classification system). This covers full-time, part-time, contract, temporary, and internship positions.

## Employer (Poster) Side

An employer creates a job listing with:
- Job title
- Company name (or entity if operating under a business entity)
- Location (can be remote, Addis Ababa, or any location node)
- Employment type: full-time, part-time, contract, internship
- Salary range (or "negotiable")
- Required experience (years)
- Required education level
- Required skills (from a skills taxonomy or free text)
- Job description (responsibilities, benefits)
- Application deadline
- Contact instructions

## Job Seeker (Buyer) Side

Job seekers browse SYS_EMP listings through the standard search interface, filtered by:
- Job category (industry)
- Location
- Employment type
- Salary range
- Experience required

When a job seeker finds a suitable listing, they initiate a broker connection. The connection leads to the employer receiving the job seeker's contact and professional profile.

## Connection Flow for Jobs

1. Job seeker initiates lead with an optional cover letter message
2. Employer reviews the job seeker's platform profile
3. Employer accepts (initiates interview process) or rejects
4. On acceptance: employer receives job seeker's contact; job seeker receives employer's contact
5. Interview and hiring process happens off-platform

## Commission for Employment

**Commission model for SYS_EMP:** Typically lower than product commissions. Options:
- Per-connection fee: flat fee per accepted lead
- Percentage of first month's salary: standard recruitment fee model
- Subscription-based access: employers with premium accounts pay subscription, reducing per-connection cost

**Current implementation:** Subject to the configured commission rate in admin settings for SYS_EMP.

## LinkedIn Integration for Jobs

**Status:** NOT_IMPLEMENTED — LinkedIn OAuth and professional profile import would significantly enhance the job market use case. When implemented, job seekers could import their work history and skills from LinkedIn, and employers could verify professional credentials.

See `06_COMMUNICATION_AND_EXTERNAL_INTEGRATIONS/04_EXTERNAL_SERVICE_INTEGRATIONS/LINKEDIN_LOGIN.md` for the future design.
