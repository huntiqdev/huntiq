# Phone Identity Matching

**Document ID:** 02/04/PHONE_IDENTITY_MATCHING  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIAL

## Overview

Phone identity matching is the process of linking a phone number to a specific person's identity. HUNTIQ currently performs level-1 matching (phone possession via OTP) and has the design for level-2 matching (phone-to-national-ID cross-check via Fayda).

## Level 1: Phone Possession Verification

**Status: IMPLEMENTED**

Phone possession verification proves that the user has access to the SIM card associated with the phone number at the time of registration. This is enforced through the OTP flow.

**What it proves:** At registration time, the user could receive an SMS at this number.  
**What it does NOT prove:** The user owns the SIM or is the legal subscriber.

This is the current active verification level.

## Level 2: Phone-to-National-ID Matching

**Status: NOT_IMPLEMENTED (Fayda UNAVAILABLE)**

Level 2 matching would cross-reference the user's registered phone number with Fayda records to confirm:
- The national ID number belongs to a real Ethiopian citizen
- The national ID holder's phone registration matches the number registered on HUNTIQ

Ethio Telecom SIM registration requires national ID in Ethiopia, so the Fayda database should have a record linking phone numbers to national IDs. The Fayda API (when available) is the mechanism for this cross-reference.

## Phone Number Normalization

To ensure consistent matching, all phone numbers are normalized to E.164 format (`+251XXXXXXXXX`) before storage and comparison. This prevents duplicates from different phone number representations (e.g., `0912345678` and `+251912345678` being stored as separate records).

Normalization happens in:
- Registration handler
- Profile update handler
- OTP generation handler

## Phone Change Policy

Changing a registered phone number is an admin-assisted operation. The old phone number cannot be matched against the new one — the user must prove ownership of the new number via OTP. The old phone is released from the account after successful new phone OTP verification.

**Flow:**
1. Admin creates a phone change request for the user (after identity verification).
2. System sends OTP to the new phone number.
3. User verifies new phone via OTP.
4. Old phone is disassociated; new phone becomes the primary identifier.
5. All existing sessions are invalidated.

## Duplicate Phone Detection

The unique constraint on the phone column in the `users` table prevents the same phone from being registered to multiple accounts. If a phone appears in a re-registration attempt:
- The backend returns a specific error code (not revealing that the phone is registered, to prevent enumeration)
- The backend logs the attempt for security monitoring
- If the original account is inactive for a long period, admin can transfer the phone to a new account upon identity verification
