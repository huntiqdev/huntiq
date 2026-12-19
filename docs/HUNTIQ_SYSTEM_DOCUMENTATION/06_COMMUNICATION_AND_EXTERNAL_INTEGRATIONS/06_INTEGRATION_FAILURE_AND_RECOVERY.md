# Integration Failure and Recovery

**Pillar:** 06  
**Review date:** 2026-12-19  
**Status:** Operational guidance; provider recovery behavior varies and is not fully verified.

## Payment providers

Telebirr and CBE currently fail closed in the provider adapter/service. No production callback retry contract, automatic recovery, or settlement query is verified. A failed initiation must remain unverified; do not retry automatically unless an official provider contract and idempotent implementation support it. See [payment failure handling](../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_FAILURE_HANDLING.md) and [callback handling](../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_CALLBACKS.md).

## Identity provider

The NIDP/Fayda boundary may be unavailable or unconfigured. Keep identity status distinct from account registration and paid membership; return a controlled unavailable/pending state and do not fabricate verification. Callback authenticity and provider access require environment-specific verification.

## AI provider and subprocess

The Go/Python AI boundary has error and process supervision code. Provider outage and restart behavior should be confirmed from `backend/internal/ai/` before relying on it. AI failure must not block unrelated account or listing operations. Runtime provider behavior was not exercised in this audit.

## SMS

`SMSManager` records masked delivery attempts and calls the selected provider. AfroMessage code exists; Ethio Telecom SMS currently returns integration pending. An accepted/queued result is not proof of handset delivery. OTP expiry and verification must remain enforced if delivery fails. No SMS retry policy or delivery receipt service was verified.

## Redis

Redis is optional in code paths that provide a database fallback. Confirm the specific cache client behavior before treating Redis failure as harmless; database load may increase.

## Recovery evidence

For each external integration, record error category, correlation ID, whether the business state changed, retry safety, and a tested recovery step. Do not log secrets, full OTP values, or unnecessary personal data.
