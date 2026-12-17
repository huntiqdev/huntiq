# DOC-05-05-01 | Commission Rules
**Document ID:** DOC-05-05-01 | **Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Broker Commission
Default rate: 2% (`platform_settings.broker_fee_rate`, `DefaultBrokerFeeRate = 2.0`)
Applied to declared transaction amount. Stored in `transactions.broker_fee`.

## Referral Commission
Default rate: 2% (`platform_settings.referral_commission_rate`)
Earned by the user who invited the transacting party.
Only Gold/Premium/Ultra buyers generate referral commission.
Normal-tier buyers: zero commission (anti-abuse rule).

## Holding Period
Commission recorded as `pending` during holding period before withdrawal eligibility.
Reversal possible during holding period if transaction is refunded.

## Suspension Rules
`users.referral_suspended` — temporary block
`users.referral_permanently_blocked` + `referral_block_reason` — lifetime block
