# Form and Validation

**Source:** `frontend/src/components/seller/ProductForm.tsx`, `frontend/src/components/forms/PasswordStrength.tsx`, `frontend/src/components/auth/`, `frontend/src/components/location/LocationSelector.tsx`

## Form Architecture

Forms are controlled React components holding field values in local `useState`. There is no form library (no react-hook-form, Formik, or Zod resolver). Validation is hand-written per form and mirrored server-side in Go handlers.

## Product Form (Most Complex Form)

`components/forms/ProductForm.tsx` implements the listing creation flow:

1. **Name-first entry** — the seller types the item name before selecting anything else.
2. **Smart category wizard** — the name is submitted to the classification endpoints (`/api/classification/classify`) and the form presents a suggested drill-down path through the category tree. The seller confirms or overrides the suggested placement.
3. **Location step** — `LocationSelector` offers GPS detection first, then a searchable hierarchy fallback (`/api/locations/search-hierarchy`).
4. **Price, condition, listing type** — sale vs. rent, rental duration unit when renting, and condition enum (`new`, `like_new`, `good`, `fair`, `poor`).
5. **Attributes** — category-specific attributes fetched from `/api/categories/:id/attributes` and submitted via `/api/seller/products/:id/attributes`.
6. **Images** — uploaded through `/api/upload/image` (max 20/hour enforced server-side).

### Wizard State Machine

The wizard's drill-down state is held in component state: the current category node, the path of ancestors, and the pending attributes for the chosen leaf. Each step must complete before the next unlocks.

## Password Strength

`components/forms/PasswordStrength.tsx` renders live password strength feedback during registration and password reset forms. This mirrors the server requirement that passwords meet minimum quality rules enforced in the Go auth service.

## Location Selector Validation

The two-step location flow validates that the user selected a matched location node before allowing submission. GPS failures fall back to manual search; the frontend reads the `matched_location` key from the search response (a previous bug read `resolved_levels`, which never matched — fixed in commit `cc6d14b`).

## Validation Layers

| Layer | Enforcement |
|-------|-------------|
| HTML attributes (`required`, `type`, `min`, `max`) | First-pass browser validation |
| Hand-written client checks | Field presence, numeric ranges, enum membership |
| Go handler validation | Authoritative validation, returns 400 JSON errors |
| PostgreSQL constraints | Final backstop (NOT NULL, CHECK, ENUM) |

Client-side validation is a UX convenience only; the backend remains the authority for every rule.
