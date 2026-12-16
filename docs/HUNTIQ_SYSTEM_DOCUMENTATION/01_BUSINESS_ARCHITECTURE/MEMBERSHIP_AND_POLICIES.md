# Membership Tiers and Business Policies
> Source-verified. 2026-12-10.

---

## Tier System

HUNTIQ uses separate seller and buyer tier systems. Both have 4 levels.

### Seller Tiers (enum `seller_tier`)

| Tier | Price | Startup Fee | Weekly Fee | Max Images | Max Locations |
|------|-------|------------|-----------|-----------|--------------|
| normal | Free | 2.0% | 0.25% | 2 | 1 |
| gold | 500 ETB | 1.5% | 0.15% | 7 | 3 |
| premium | 2,000 ETB | 1.2% | 0.10% | 20 | 10 |
| ultra | 7,500 ETB | 0.75% | 0.05% | 35 | unlimited |

### Buyer Tiers (enum `buyer_tier`)

| Tier | Price | Access |
|------|-------|--------|
| normal | Free | Browse public listings only |
| gold | 200 ETB | Unlock Gold seller listings |
| premium | 500 ETB | Full access to all listings + specifications |
| ultra | 7,500 ETB | Full access + ultra enterprise features |

---

## Membership Entitlements System

**Service:** `internal/service/entitlement_service.go`  
**Table:** `membership_entitlements`

Entitlements are stored per tier with 3 value types:
- `bool_value` → feature flags
- `int_value` → limits (image count, location count, etc.)
- `numeric_value` → rate values (fee percentages)

Admin can modify entitlements without code changes:  
`GET /admin/membership/plans` → shows all plans + entitlements

### GetUserEntitlements() returns
```go
AccountEntitlements {
  MembershipTier:  string
  TierRank:        int        // 0=normal, 1=gold, 2=premium, 3=ultra
  Capabilities:    []string
  Limits:          map[string]int     // "max_images": 7
  Rates:           map[string]float64 // "startup_fee": 1.5
  Features:        map[string]bool    // "gallery_full_view": true
  RawEntitlements: map[string]any
}
```

---

## Membership Plan Model

**Table:** `membership_plans`

| Field | Description |
|-------|-------------|
| `tier_code` | normal / gold / premium / ultra |
| `tier_rank` | 0-3 |
| `requires_national_id` | bool |
| `requires_national_id_otp` | bool |
| `requires_payment` | bool |
| `badge_label` | Display badge text |
| `badge_color` | Display badge color |

---

## Tier Upgrade Requirements

| From | To | Requires | National ID |
|------|----|---------|------------|
| normal | gold | Payment (500 ETB) | OTP verification |
| gold | premium | Payment (2,000 ETB) | Full KYC |
| any | ultra | Payment (7,500 ETB) | Full KYC |

**Platform setting:** `fida_otp_required_for_upgrade = true`

---

## Upgrade Flow

```
1. GET /api/payments/upgrade-requirements → check KYC needs
2. POST /api/payments/checkout  → { target_tier, track: "seller"|"buyer" }
3. User pays via Telebirr
4. Webhook / polling confirms
5. User tier updated, expiry set
```

**Expiry:** Tier has `tier_expires_at` / `buyer_tier_expires_at`. After expiry, user drops to normal.

---

## Runtime-Configurable Policy Keys (platform_settings)

All these can be changed by admin without deploying code:

| Key | Purpose |
|-----|---------|
| `normal_startup_fee` | Normal tier startup % |
| `gold_startup_fee` | Gold startup % |
| `premium_startup_fee` | Premium startup % |
| `ultra_startup_fee` | Ultra startup % |
| `normal_weekly_increment` | Normal weekly % |
| `gold_weekly_increment` | Gold weekly % |
| `premium_weekly_increment` | Premium weekly % |
| `ultra_weekly_increment` | Ultra weekly % |
| `seller_gold_price_etb` | Gold seller upgrade price |
| `seller_premium_price_etb` | Premium seller upgrade price |
| `seller_ultra_price_etb` | Ultra seller upgrade price |
| `buyer_gold_price_etb` | Gold buyer upgrade price |
| `buyer_premium_price_etb` | Premium buyer upgrade price |
| `buyer_ultra_price_etb` | Ultra buyer upgrade price |
| `referral_commission_rate` | Referral commission % |
| `min_referral_withdrawal` | Minimum withdrawal (ETB) |
| `max_referral_withdrawal` | Maximum withdrawal (ETB) |
| `payment_operating_mode` | demo / production |
| `fida_otp_required_for_upgrade` | Require Fayda OTP for upgrades |
| `nidp_provider_mode` | unavailable / active |
| `ai_enabled` | Enable/disable AI assistant |
| `ai_model` | Gemini model name |
| `ai_rate_limit_per_min` | AI requests per minute |
| `ai_maintenance_mode` | Disable AI temporarily |
| `enquiry_account_limit_per_hour` | Max enquiries per hour per account |
| `enquiry_duplicate_cooldown_minutes` | Cooldown between duplicate enquiries |
| `listing_fee_etb` | Fixed reupload listing fee |
| `telebirr_merchant_phone` | Merchant phone for Telebirr |
| `ultra_max_images` | Max images for ultra tier |
| `company_email` | Support email |
| `company_phone` | Support phone |
| `company_location` | Company address |
| `promotion_message` | Promotion bar text |
| `promotion_active` | Show/hide promotion bar |
| `promotion_bg_color` | Promotion bar color |
| `promotion_text_color` | Promotion bar text color |
| `promotion_link_url` | Promotion bar link |
| `promotion_link_label` | Promotion bar link text |
