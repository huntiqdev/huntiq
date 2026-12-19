# Backup Security

**Pillar:** 08 — Security and Compliance  
**Status:** UNVERIFIED — application source does not establish a production backup schedule or restore capability.  
**Sources:** backend upload configuration, deployment manifests, database and operations documentation

No in-application PostgreSQL backup or restore job was found in the reviewed source. Production backup encryption, access controls, retention, point-in-time recovery, and restoration drills depend on the deployed database/storage provider and were not verified here.

Uploaded listing images are written to local `UPLOAD_DIR` storage (default `./uploads`) and are served separately from PostgreSQL. The checked-in backend Dockerfile creates an uploads directory but does not define persistent volume or backup configuration. Production image durability therefore requires separate deployment verification.

The schedules and encryption requirements in older versions of this page were recommendations, not measured production controls. No backup frequency, retention duration, or recovery objective is asserted here.
