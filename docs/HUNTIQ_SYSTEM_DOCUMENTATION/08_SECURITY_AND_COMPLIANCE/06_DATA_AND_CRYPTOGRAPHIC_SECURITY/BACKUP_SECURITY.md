# Backup Security

**Source:** `backend/Dockerfile`, `backend/.env`, deployment configuration

## Current Backup State

There is no backup implementation in the application codebase. Database backups depend entirely on the deployment platform (Nhost, Render, Railway, or self-hosted PostgreSQL) and must be configured at the infrastructure level.

## Backup Security Requirements

For production deployments, the following backup security controls are required:

### Encryption at Rest

- Database backups must be encrypted using AES-256 or equivalent.
- Backup encryption keys must be stored separately from the backup files.
- Backups stored in cloud storage (S3, GCS, Azure Blob) must use server-side encryption.

### Access Control

- Backup files must be accessible only to authorized operations personnel.
- Backup storage credentials must not be in the application environment file.
- Backup restoration access must be audited.

### Backup Content Sensitivity

HUNTIQ database backups contain Level 3 and Level 4 sensitive data:
- Bcrypt password hashes
- AES-encrypted OTP codes (the encryption key is NOT in the backup — it's in the environment)
- Seller and buyer PII (phone numbers, emails)
- Financial transaction records
- National ID verification records (when NIDP is active)

Backup files should be treated with the same access controls as production database credentials.

## Recommended Backup Schedule

| Backup Type | Frequency | Retention |
|-------------|-----------|-----------|
| Full database dump | Daily | 30 days |
| Transaction log (WAL) | Continuous | 7 days |
| Configuration backup | On change | 90 days |

## Uploaded File Backups

User-uploaded images are stored in the `UPLOAD_DIR` directory (default: `./uploads`). This directory is not part of the database backup. A separate file backup strategy is required to prevent loss of product images and verification documents.
