# Device Management

**Document ID:** 02/06/DEVICE_MANAGEMENT  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIAL

## Current State

HUNTIQ's current device management implementation is minimal. Device-level tracking is not a primary feature of the Phase 1 implementation. The refresh token table does store the IP address at the time of issuance, which provides a basic signal for device/location awareness.

## What Is Tracked

For each refresh token (issued at login or refresh), the following are stored:
- `user_id`
- `token_hash`
- `created_at`
- `expires_at`
- `ip_address` (the IP at time of issuance)
- `user_agent` (optional — may be stored if the client sends it)

This provides a basic list of "active session origins" but is not a full device registry.

## What Is NOT Tracked (Gaps)

- **Device fingerprint:** No persistent device identifier is generated or stored
- **Device name/type:** Users cannot see "iPhone" or "Chrome on Windows" in a session list
- **Trusted device list:** No concept of a pre-authorized device that skips OTP
- **New device alerts:** Users are not notified when a login occurs from an unrecognized IP/device
- **Device-specific revocation:** Users cannot selectively revoke access from a specific device (only all-devices revocation is available)

## Future Device Management Requirements

A complete device management implementation would include:

1. **Device Registry:** A `user_devices` table with: device_id, user_id, device_name, device_type, fingerprint, first_seen, last_seen, is_trusted.

2. **New Device Alert:** When a login occurs from an IP or fingerprint not seen before for the user, send an SMS alert with a "Was this you?" prompt.

3. **Device List in UI:** A settings page showing "Active sessions" with device name, location (derived from IP), and last active time. Each entry has a "Log out" button.

4. **Trusted Device:** A device can be marked as trusted, which skips OTP for logins from that device (reduces friction for returning users on known devices).

5. **Selective Revocation:** Revoke sessions from specific devices without affecting other devices.

**Priority:** Medium. Useful for users who share devices or use the platform from multiple locations.
