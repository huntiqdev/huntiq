# Release Management

**Source:** Repository git history (`feat/ai-final-master-architecture`), cleanup-sprint commits, `.github/workflows/webpack.yml`

## Release Vehicle

Releases are git commits on the feature branch lineage. Notable committed milestones from the recorded history include: category/constants refactor push (`4e75d5c`), master cleanup consolidation (`2d42926`), banner/admin i18n work (`65a41fe`, `dc3e51b`, `d1dd0e5`), location search/GPS fixes (`cc6d14b`), and the home page rebuild (`ea38c80`).

## Release Cadence Controls (Current Practice)

| Control | Status |
|---------|--------|
| Branch-based integration on a single long-lived feature branch | ✅ Current model |
| Compile/type gates before commit (go build, tsc) | ✅ Practiced during sprints |
| CI compile gate (webpack workflow) | ✅ Runs on push |
| Semantic version tags | ❌ Not used |
| Changelog maintained in-repo | ❌ Not maintained (this documentation set records history instead) |
| Release notes / artifact promotion | ❌ Manual, ad hoc |

## Release Readiness Checklist

1. `go build` succeeds for the backend.
2. `npm run typecheck` and `npm run lint` succeed for the frontend.
3. Migration set is sequential and all shipped versions are recorded in `schema_migrations`.
4. `APP_ENV` is not `development`; the development OTP console and payment simulator are not registered in the release posture.
5. Secrets exist only in the deployment environment; `.env` is absent from the commit.
6. Known-defect register reviewed (admin page guard gaps, dashboard placeholder data) so regressions are not silently reintroduced.

## Recommended Hardening (Not Implemented)

- Tag releases (`vX.Y.Z`) and build images from tags only.
- Record release metadata (commit SHA, migration head, image digest) in an appendix of this pillar going forward.
- Add a CI job compiling the Go backend to match the frontend compile gate.
