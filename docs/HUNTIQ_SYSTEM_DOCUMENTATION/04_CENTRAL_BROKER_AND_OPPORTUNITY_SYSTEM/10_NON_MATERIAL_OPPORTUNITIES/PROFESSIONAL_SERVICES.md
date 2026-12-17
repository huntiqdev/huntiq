# Professional Services

**Document ID:** 04/10/PROFESSIONAL_SERVICES  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Classification

Professional services are listed under **SYS_SRV** (Services classification system). This covers all service offerings from individual professionals and service businesses.

## Service Categories

The SYS_SRV taxonomy covers:
- Professional services: legal, accounting, consulting, finance
- Technical services: IT, software development, engineering
- Healthcare: medical, dental, mental health
- Education: tutoring, language classes, vocational training
- Construction and trade: plumbing, electrical, carpentry, painting
- Event services: catering, photography, event planning
- Domestic services: cleaning, laundry, childcare
- Transportation: delivery, moving, taxi services
- Creative services: design, writing, media production

## Service Listing Structure

| Field | Description |
|---|---|
| title | Service name (e.g., "Legal Consultation - Family Law") |
| description | Detailed description of the service |
| category_id | Specific service category from SYS_SRV taxonomy |
| price | Per-service fee, hourly rate, or starting price |
| price_type | fixed, hourly, per_project, negotiable |
| location | Where the service is delivered (or "remote") |
| availability | Days/hours available |
| attributes | Service-specific: certifications, languages, years_experience |

## Service Connection Flow

Services can receive multiple leads from different clients. Unlike product listings that are marked "sold" after one transaction, service listings remain active and generate repeated leads.

This makes SYS_SRV listings high-value for the platform because they generate:
- Repeated commission events from the same listing
- Ongoing subscription renewals from active service providers

## Service Provider Profile

Service providers benefit from a complete professional profile (`backend/internal/handler/seller_handler.go`) showcasing:
- Portfolio of past work (images or described cases)
- Certifications and licenses
- Client reviews (future feature)
- Average response time
- Completion rate

## Commission for Services

Service commissions are typically lower than product commissions but occur more frequently (many clients per service provider). Commission is charged per accepted lead that results in a completed service engagement.
