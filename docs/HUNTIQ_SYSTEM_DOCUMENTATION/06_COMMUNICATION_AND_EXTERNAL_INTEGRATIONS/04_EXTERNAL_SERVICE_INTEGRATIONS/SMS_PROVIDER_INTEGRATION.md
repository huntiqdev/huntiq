# SMS Provider Integration

**Pillar:** 06  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Current implementation

`SMSManager.SendOTPMessage` normalizes an Ethiopian phone number, records a masked delivery attempt, selects the active SMS provider configuration, dispatches through a provider implementation, and updates the delivery log. It supports an AfroMessage adapter when the active provider code and server configuration select it. The adapter uses server-side `AFROMESSAGE_API_KEY`, `AFROMESSAGE_IDENTIFIER_ID`, and `AFROMESSAGE_SENDER` values. The Ethio Telecom SMS adapter currently returns an integration-pending error; unknown providers also fail unavailable.

An `SMSDeliveryResult` of `queued` is not a handset delivery receipt. No external connectivity, merchant account, production credentials, delivery callback, or retry schedule was verified. `SMSDeliveryLog` stores a masked phone, purpose, provider, status, error category, and optional provider reference.

## Configuration and operations

Provider selection depends on an active `provider_configs` row with provider kind/code and a non-empty configured endpoint. Credentials are not documented here; use the deployment secret store. The AfroMessage implementation uses its provider code path and environment-backed credentials. Do not assume the configuration JSON itself is passed to the provider.

The admin API exposes SMS delivery logs under the admin permission boundary. Do not use a production administrator console to retrieve real OTP values. Development OTP inspection is a distinct feature, conditionally registered only in development and guarded by test-account/database and permission checks.

## Failure and verification

If a provider is unavailable or rejects the request, delivery fails and the OTP remains subject to its server-side expiry and attempt limits. Verify delivery only with a provider-confirmed result. Test phone normalization, audit masking, error handling, expiry, replay, and deployment isolation with synthetic identities.
