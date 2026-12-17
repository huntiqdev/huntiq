# Talent and Skills

**Document ID:** 04/10/TALENT_AND_SKILLS  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Classification

Talent and skills opportunities are listed under **SYS_GIG** (Gig/Freelance classification system). This covers short-term, task-based, or project-based work engagements distinct from full employment.

## SYS_GIG vs. SYS_EMP

| Dimension | SYS_GIG | SYS_EMP |
|---|---|---|
| Duration | Short-term, project-based | Ongoing employment |
| Relationship | Client-freelancer | Employer-employee |
| Payment | Per task/project | Salary |
| Legal status | Independent contractor | Employee |
| Benefits | None included | May include benefits |

## Gig Listing Structure

| Field | Description |
|---|---|
| title | Gig title (e.g., "Logo Design for Small Business") |
| description | Detailed description of the deliverable |
| category_id | Specific gig category (design, writing, development, etc.) |
| price | Base price for the gig package |
| delivery_days | Expected delivery time |
| revisions_included | Number of revision rounds |
| portfolio_urls | Links to previous work |

## Freelancer Profile

Freelancers (gig providers) are encouraged to maintain a detailed professional profile:
- Skills list (from the taxonomy or free text)
- Language proficiency (important for translation gigs)
- Portfolio links
- Availability status (available/busy)
- Completed gigs count (future metric after reviews are implemented)

## Client Side

Clients browse SYS_GIG listings to find freelancers. The discovery experience is similar to service listings, with the addition of delivery time and price-per-deliverable as key filters.

## Gig Connection Flow

1. Client initiates lead with project brief details in the message
2. Freelancer reviews and accepts/declines
3. On acceptance: contact exchange
4. Project scope, deliverables, and payment negotiated off-platform
5. Project completed; freelancer marks lead as complete on HUNTIQ
6. Commission event recorded

## Multiple Gigs from One Provider

A freelancer can have multiple active gig listings (design, copywriting, social media management) each as a separate listing. This allows clients to find them for different services.
