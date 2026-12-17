# User Profile

**Document ID:** 02/05/USER_PROFILE  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Profile Fields

A HUNTIQ user profile contains:

**Identity fields (set at registration, restricted changes):**
- `phone` — primary identity; change requires admin assistance
- `full_name` — real name; displayed on listings and profile
- `email` — optional; used for notifications

**Profile fields (user-editable):**
- `profile_photo` — uploaded image; stored in media storage
- `bio` — short description (max 500 characters)
- `location` — the user's primary location (from the 417-node hierarchy)
- `language_preference` — default language: en, am, or, ti
- `notification_preferences` — which SMS/email notifications to receive

**System fields (not user-editable):**
- `membership_tier` — normal/gold/premium/ultra
- `phone_verified` — set by OTP verification
- `id_verified` — set by Fayda (future)
- `account_status` — active/suspended/banned
- `created_at`

## Profile View (Public vs. Private)

**Public profile** (visible to anyone):
- Display name
- Profile photo
- Bio
- Location (city/region level — not full address)
- Membership tier badge
- Verification badges
- Active listing count

**Private profile** (visible only to the user and authorized admins):
- Phone number
- Email address
- Full transaction history
- Lead history
- Wallet balance

## Profile Update Flow

**Endpoint:** `PUT /api/user/profile`  
**Auth required:** Yes (valid access token)

The user submits updated fields. Backend validates:
- Photo: format (jpg/png/webp), size ≤ 2MB
- Bio: max 500 characters, no prohibited content
- Location: must be a valid node_id from the locations table
- Language: must be one of `en`, `am`, `or`, `ti`

After validation, changes are written to the `users` table.

## Profile Photo Upload

Profile photos are uploaded through the upload handler (`backend/internal/handler/upload_handler.go`). The handler:
1. Validates file format and size
2. Generates a unique filename
3. Stores the file in the configured media storage
4. Returns the storage URL
5. The user then submits the URL in the profile update call

## Seller/Provider Public Profile

Users who have created listings have an extended public profile view that includes:
- Their active listings (paginated)
- Entity affiliations (business accounts)
- Ratings and reviews (future feature)
- Joining date
- Response rate on leads (future metric)
