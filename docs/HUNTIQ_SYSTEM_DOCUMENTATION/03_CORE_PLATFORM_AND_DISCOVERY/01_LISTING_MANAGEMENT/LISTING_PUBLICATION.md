# Listing Review and Publication

**Document ID:** 03/01/LISTING_PUBLICATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; new listings enter pending review and an admin review path exists. Automatic AI publication and queue turnaround guarantees are not implemented by this flow.

## Create and Review States

ProductService validates a seller submission and ProductRepo inserts it with status pending. The public product query returns approved, available, unexpired listings from active sellers. There is no clean-path automatic transition from seller submission to public approval in the create service.

An admin can list pending products and review a pending or rejected product through the admin product review endpoint. The route requires the pending permission and the admin middleware's scope checks. The review action accepts an approved or rejected status with notes.

## Approval Effects

Approval sets the product status to approved, records reviewer state, marks fee_paid true, clears fee-payment-pending state, and starts the listing clock. The fee_paid update is an administrative approval/waiver behavior; it is not evidence of a provider payment. Rejection stores the review result and notes; sellers can correct and resubmit through the seller update path.

## Create-Time Content Checks

The current create/update service has a prohibited-content term check and validation rules. It does not call the AI service or route a policy flag into review. Failed prohibited-term checks return an error to the seller instead of creating an AI-held review record.

No fixed publication SLA, SMS confirmation guarantee, or public search-index rebuild service is established here.

Source anchors: backend/internal/service/product_service.go, backend/internal/repository/product_repo.go, backend/internal/handler/admin_handler.go, backend/cmd/api/routes.go, and migrations 027/051.
