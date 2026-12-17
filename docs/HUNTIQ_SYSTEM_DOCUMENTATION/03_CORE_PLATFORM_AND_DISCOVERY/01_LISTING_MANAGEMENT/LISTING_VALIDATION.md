# Listing Validation

**Document ID:** 03/01/LISTING_VALIDATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Validation Layers

Listing validation occurs at two layers:
1. **Frontend validation:** Immediate feedback while the seller fills the form. Catches obvious errors (empty fields, too-short text) without a network round-trip.
2. **Backend validation:** Authoritative validation. All rules are enforced here regardless of the frontend state.

## Field Validation Rules

### Title
- Required
- Min 5 characters, max 255 characters
- Must not consist entirely of numbers or symbols
- Must not contain only whitespace

### Description
- Required
- Min 20 characters, max 5,000 characters
- May contain line breaks; HTML is stripped on input (not rendered)

### Price
- Required for SYS_PROD, SYS_SRV (may be marked as "negotiable" to skip numeric value)
- If numeric: must be a positive number greater than 0
- Currency is always ETB; no other currency accepted
- Price must not exceed a configurable maximum (to catch data entry errors)

### Category
- Required
- Must be a valid `category_id` from the taxonomy
- Must be a leaf node (no children) — sellers cannot list in an intermediate category
- Must belong to the same classification system as the listing's declared system

### Location
- Required
- Must be a valid `location_id` from the 417-node Ethiopia hierarchy
- Minimum precision: at least at the zone level (not just "Ethiopia")

### Images
- Up to 10 images per listing
- Each image: format must be jpg, jpeg, png, or webp
- Each image: max file size 5MB
- At least 1 image is recommended (not strictly required for all listing types)

### Attributes
- Required attributes for the listing's category must be provided
- Attribute values must match the attribute's declared type (string, number, enum)
- Enum attributes must have a value from the defined option set

## AI Content Policy Validation

After field validation passes, the listing title and description are sent to the AI content policy check (`backend/internal/ai/service.go`). The policy (`backend/ai/policy.json`) defines:
- Prohibited category terms
- Suspicious pattern phrases
- Regulated goods keywords

If the policy check returns a flag, the listing enters PENDING_REVIEW rather than being automatically published.

## Validation Error Format

```json
{
  "error": "validation_error",
  "message": "Listing validation failed",
  "fields": {
    "title": "Title must be at least 5 characters",
    "category_id": "Category must be a valid leaf category",
    "price": "Price must be a positive number"
  }
}
```

Field-level errors allow the frontend to highlight the specific problematic fields without the user needing to re-read the entire form.
