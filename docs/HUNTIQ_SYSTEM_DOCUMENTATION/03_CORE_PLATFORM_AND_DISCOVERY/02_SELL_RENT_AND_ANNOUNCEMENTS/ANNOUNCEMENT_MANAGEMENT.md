# Announcement Management

**Document ID:** 03/02/ANNOUNCEMENT_MANAGEMENT  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

Announcements are listings under the SYS_PRM (Promotions/Announcements) classification system. They are used for public notices, lost-and-found posts, community information, and promotional content that does not fit the buy/sell/rent/job model.

## Announcement Types

| Sub-type | Use Case |
|---|---|
| Lost and Found | Reporting lost items or found items |
| Community Notice | Local community announcements |
| Event Announcement | Upcoming events, community meetings |
| Public Service | Government information, public health notices |
| Promotion | Discounts, sales events, store openings |
| Alert | Safety warnings, recalls, urgent notices |

## Announcement vs. Standard Listing

| Property | Standard Listing | Announcement |
|---|---|---|
| Price field | Required for SYS_PROD/SRV | Optional or not applicable |
| Broker connection | Standard lead flow | May be non-lead (contact listed publicly) |
| Commission | Yes (on lead completion) | Reduced or none for community notices |
| Expiry | Tier-based window | Shorter default expiry (e.g., 7–30 days) |
| AI moderation | Yes | Yes (more lenient on price) |

## Public Contact Option

For some announcement types (e.g., lost item, community event), the user may choose to include a contact number directly in the listing — bypassing the lead flow. This is a deliberate exception to the broker model for community-use cases. The platform supports this through a `show_contact_publicly` flag on SYS_PRM listings.

## Announcement Moderation

Announcements are subject to the same AI content policy as other listings but with adjusted policy parameters. Community notices and public service announcements are lower-risk and may be auto-approved more readily.

Listings claiming to be government information are reviewed more carefully to prevent official-looking misinformation. Admin moderators in the operations portal can flag and reject impersonation attempts.

## Announcement Visibility

Announcements are visible in:
- The general search results (can be filtered in/out)
- The "Announcements" browse section
- The category/classification system browse page for SYS_PRM

## Expiry

Default expiry for announcements is shorter than for product listings:
- Normal tier: 7 days
- Gold: 14 days
- Premium: 30 days
- Ultra: 60 days

This reflects the time-sensitive nature of most announcements. Sellers can renew if the announcement remains relevant.
