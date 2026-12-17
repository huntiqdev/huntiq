# Duplication Report

**Source:** structural review of the documentation tree

## Intentional Duplication (Kept)

The documentation set deliberately repeats a small set of high-traffic facts across pillars because each pillar must stand alone for its readers:

| Duplicated Fact | Appears In | Justification |
|-----------------|-----------|---------------|
| Route/auth/limiter summaries | Pillar 08 security docs, Pillar 10 API docs, Pillar 12 API master register | Security readers, API readers, and auditors each need the table without cross-pillar travel; values trace to one anchor (`routes.go`) |
| Known-defect trio (admin page guards, role asymmetry, dashboard placeholder data) | Pillars 02, 08, 11, 12 | Defect entries are registry material and must surface wherever the reader assesses that domain |
| Implementation status markers (Telebirr demo, Chapa/CBE stubs, NIDP unavailable, tests deleted, no WebSocket/LinkedIn/email) | Pillar-level indexes plus the implementation/integration registers | Status honesty is load-bearing; omission anywhere would read as a capability claim |
| Configuration parameter values | Pillar 10 config doc and Pillar 12 configuration/parameter registers | Registers are the canonical audit copy; Pillar 10 serves engineering readers |
| Gemini model drift note | Pillar 07 model doc, Pillar 10 version matrix, parameter register | Recorded contradiction C-01 must accompany every value statement |

## Rules Preventing Unintended Duplication

1. Detailed tables live in exactly one owner document; other locations summarize and reference the owner path.
2. Registers may restate values verbatim from their single source anchor; prose explanations are not duplicated.
3. Cross-pillar summaries never introduce numbers absent from the owner document.

## Duplication Found and Removed During Authoring

- Initial drafts of pillar domain indexes briefly restated endpoint tables; these were collapsed to summaries referencing the Pillar 10 endpoint register.
- Quality pillar testing documents originally repeated Pillar 08 security-testing content; they now index it and add only execution notes.

No unresolved duplicative contradictions exist; overlapping statements traced to the same anchors are consistent by construction.
