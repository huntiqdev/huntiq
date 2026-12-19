# Privacy and Consent

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — contact visibility controls exist; a comprehensive consent and privacy-rights workflow is not established.  
**Sources:** `backend/internal/service/contact_privacy_service.go`, `backend/internal/handler/contact_privacy_handler.go`, `backend/internal/service/identity_service.go`, `backend/internal/ai/service.go`

Users can configure phone visibility and manage phone-access requests through authenticated contact privacy routes. These controls concern disclosure of a listing owner's phone number; they are not general notification preferences or a complete consent-management system.

The AI service passes client-supplied text/history and public listing context to Python; Gemini may receive that request context when configured. The Go AI path does not add account IDs or credentials to the model request, but prompt policy declarations do not prove comprehensive PII filtering or external provider retention. See Pillar 07 privacy documentation.

National ID routes and an adapter exist. Runtime provider settings default disabled; provider access and production identity verification are unverified. No biometric-processing claim is made. The reviewed routes do not establish a universal data export or self-service erasure flow.
