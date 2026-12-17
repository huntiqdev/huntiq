# Broker Accountability

**Document ID:** 04/11_BROKER_ACCOUNTABILITY  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Accountability Challenges

The broker model creates accountability challenges because the transaction happens off-platform. HUNTIQ cannot directly observe:
- Whether a physical exchange actually happened
- Whether the agreed price was paid
- Whether the buyer received the described item
- Whether the seller's claim of "completed" reflects reality

## Seller Accountability Mechanisms

### Completion Honesty Policy
Sellers are required by policy to mark a lead as "completed" only after a genuine transaction. Falsely marking leads as completed to generate commission credits without real transactions is fraud.

**Detection:** Admin analytics can identify patterns:
- Sellers with unusually high completion rates but few repeat buyers
- Sellers who complete leads very quickly (before physical exchange is plausible)
- Sellers whose completion rates diverge significantly from lead acceptance rates

### Rejection Pattern Monitoring
Sellers who reject an unusually high percentage of leads (e.g., 90%+ rejection rate) may be listed on the platform but not genuinely selling, or may be using the platform to gather buyer interest data.

Admin reports flag sellers with anomalous rejection rates for review.

### Community Reporting
Buyers can report sellers who:
- Falsely listed a sold item
- Misrepresented the item's condition
- Did not complete the agreed transaction
- Were abusive during the transaction

## Buyer Accountability Mechanisms

### Lead Abuse Detection
Buyers who initiate many leads per day but have zero completions may be scraping seller contact information without genuine purchase intent.

The rate limit system controls this. Admin analytics flags accounts with high lead initiation but zero completion rates.

### False Dispute Filing
If a buyer files a false dispute to get a commission refund, this is detected through the dispute review process and can result in account suspension.

## Platform Accountability

HUNTIQ is accountable for:
- Correctly recording and attributing commission events
- Maintaining transparent commission calculation
- Processing refunds when disputes are upheld
- Maintaining honest analytics that accurately reflect marketplace health

The FP&A engine and admin financial dashboards provide visibility into the platform's commission accounting.
