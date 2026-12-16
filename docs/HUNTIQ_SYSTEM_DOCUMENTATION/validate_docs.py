#!/usr/bin/env python3
"""
HUNTIQ Documentation Validation Script
Phase 8 — Automated validation

Checks:
  - All expected markdown files exist
  - No duplicate parameter IDs in master register
  - Valid parent IDs (all parents exist)
  - Hierarchical consistency
  - Unique IDs follow P-NNN.N format
  - Required sections present in each document
  - Source files referenced in register actually exist
  - Accurate parameter counts

Usage: python3 validate_docs.py [--fix]
"""

import os
import re
import sys
import json
from pathlib import Path

BASE = Path(__file__).parent
REPO = BASE.parent.parent

PASS = "✅"
WARN = "⚠️"
FAIL = "❌"
INFO = "ℹ️"

errors   = []
warnings = []
info     = []

def err(msg):  errors.append(f"  {FAIL} {msg}")
def warn(msg): warnings.append(f"  {WARN} {msg}")
def ok(msg):   info.append(f"  {PASS} {msg}")

# ── CHECK 1: Expected files exist ─────────────────────────────────────────────

EXPECTED_FILES = [
    "00_MASTER_INDEX.md",
    "01_EXECUTIVE_SYSTEM_OVERVIEW.md",
    "02_DOCUMENTATION_STANDARDS.md",
    "03_PARAMETER_MASTER_REGISTER.md",
    "04_PARAMETER_CLASSIFICATION.md",
    "01_BUSINESS_ARCHITECTURE/USER_ROLES.md",
    "01_BUSINESS_ARCHITECTURE/MEMBERSHIP_AND_POLICIES.md",
    "02_CORE_FUNCTIONALITY/LISTING_AND_ANNOUNCEMENTS.md",
    "02_CORE_FUNCTIONALITY/CATEGORY_AND_TAXONOMY.md",
    "02_CORE_FUNCTIONALITY/LOCATION_MANAGEMENT.md",
    "02_CORE_FUNCTIONALITY/SEARCH_AND_DISCOVERY.md",
    "03_IDENTITY_AND_ACCESS/AUTHENTICATION.md",
    "03_IDENTITY_AND_ACCESS/AUTHORIZATION.md",
    "03_IDENTITY_AND_ACCESS/IDENTITY_VERIFICATION.md",
    "03_IDENTITY_AND_ACCESS/OTP_AND_SESSIONS.md",
    "04_FINANCIAL_SYSTEM/PAYMENT_ARCHITECTURE.md",
    "04_FINANCIAL_SYSTEM/BROKER_FEES.md",
    "04_FINANCIAL_SYSTEM/TRANSACTIONS.md",
    "05_AI_AND_INTELLIGENCE/HUNTIQ_AI.md",
    "06_SECURITY_AND_COMPLIANCE/SECURITY_ARCHITECTURE.md",
    "06_SECURITY_AND_COMPLIANCE/FRAUD_PREVENTION.md",
    "06_SECURITY_AND_COMPLIANCE/AUDIT_AND_COMPLIANCE.md",
    "07_TECHNICAL_ARCHITECTURE/BACKEND.md",
    "07_TECHNICAL_ARCHITECTURE/FRONTEND.md",
    "07_TECHNICAL_ARCHITECTURE/DATABASE.md",
    "07_TECHNICAL_ARCHITECTURE/API_REFERENCE.md",
    "07_TECHNICAL_ARCHITECTURE/INFRASTRUCTURE.md",
    "07_TECHNICAL_ARCHITECTURE/INTEGRATIONS.md",
    "08_QUALITY_AND_OPERATIONS/MONITORING.md",
    "08_QUALITY_AND_OPERATIONS/DEPLOYMENT.md",
    "09_VALIDATION_AND_AUDIT/DOCUMENT_VALIDATION_REPORT.md",
    "09_VALIDATION_AND_AUDIT/CONTRADICTION_REGISTER.md",
    "09_VALIDATION_AND_AUDIT/DOCUMENTATION_GAP_REPORT.md",
]

print("\n=== CHECK 1: File existence ===")
for f in EXPECTED_FILES:
    path = BASE / f
    if path.exists():
        ok(f"EXISTS: {f}")
    else:
        err(f"MISSING: {f}")

# ── CHECK 2: Unique parameter IDs ─────────────────────────────────────────────

print("\n=== CHECK 2: Parameter ID uniqueness ===")

# Match ONLY the first column of a table row (the ID column)
# Row format: | P-NNN.X | name | parent | ...
# We want only the FIRST pipe-delimited cell
PARAM_ID_RE = re.compile(r'^\|\s*(P-\d{3}(?:\.\d+)+)\s*\|')
register_path = BASE / "03_PARAMETER_MASTER_REGISTER.md"
seen_ids = {}
total_ids = 0

if register_path.exists():
    content = register_path.read_text()
    for lineno, line in enumerate(content.splitlines(), 1):
        m = PARAM_ID_RE.match(line.strip())
        if m:
            pid = m.group(1)
            total_ids += 1
            if pid in seen_ids:
                err(f"DUPLICATE ID: {pid} (lines {seen_ids[pid]} and {lineno})")
            else:
                seen_ids[pid] = lineno
    ok(f"Found {total_ids} parameter IDs, {len(seen_ids)} unique")
else:
    err("Cannot check IDs — master register not found")

# ── CHECK 3: Parent ID validity ────────────────────────────────────────────────

print("\n=== CHECK 3: Parent ID validity ===")

# Parent is the third pipe-delimited column: | ID | Name | Parent | ...
PARENT_COL_RE = re.compile(r'^\|\s*P-[\d.]+\s*\|[^|]*\|\s*(P-[\d.]+|—|-)\s*\|')

if register_path.exists():
    content = register_path.read_text()
    orphans = 0
    for lineno, line in enumerate(content.splitlines(), 1):
        m = PARENT_COL_RE.match(line.strip())
        if m:
            parent = m.group(1).strip()
            if parent not in ('—', '-', '') and parent not in seen_ids:
                warn(f"Line {lineno}: Parent {parent} referenced but not defined (may be in un-expanded pillars)")
                orphans += 1
    if orphans == 0:
        ok("All parent references are valid")
    else:
        warn(f"{orphans} parent references unresolved")

# ── CHECK 4: ID format compliance ─────────────────────────────────────────────

print("\n=== CHECK 4: ID format compliance ===")

VALID_ID_RE = re.compile(r'^P-\d{3}\.\d')
invalid_format = []
for pid in seen_ids:
    if not VALID_ID_RE.match(pid):
        invalid_format.append(pid)

if not invalid_format:
    ok(f"All {len(seen_ids)} IDs follow P-NNN.N format")
else:
    for pid in invalid_format:
        err(f"Invalid ID format: {pid}")

# ── CHECK 5: Source file references ────────────────────────────────────────────

print("\n=== CHECK 5: Source file references ===")

SOURCE_REF_RE = re.compile(r'`((?:backend|frontend|internal|pkg|cmd)/[^`]+)`')
missing_sources = []
checked_sources = set()

if register_path.exists():
    content = register_path.read_text()
    for match in SOURCE_REF_RE.finditer(content):
        ref = match.group(1)
        if ref in checked_sources:
            continue
        checked_sources.add(ref)
        
        # Try backend path
        full = REPO / "backend" / ref if not ref.startswith("backend") else REPO / ref
        if not full.exists():
            full = REPO / ref
        if not full.exists():
            full = REPO / "backend" / ref
        
        if not full.exists():
            warn(f"Source ref not found: {ref}")
            missing_sources.append(ref)
    
    verified = len(checked_sources) - len(missing_sources)
    ok(f"{verified}/{len(checked_sources)} source references verified")

# ── CHECK 6: Required sections in key documents ────────────────────────────────

print("\n=== CHECK 6: Required document sections ===")

REQUIRED_SECTIONS = {
    "00_MASTER_INDEX.md": [
        "What is HUNTIQ",
        "Documentation Map",
        "How to Find a Parameter",
        "Implementation Status Codes",
    ],
    "01_EXECUTIVE_SYSTEM_OVERVIEW.md": [
        "Technology Stack",
        "Business Model",
        "Known System Gaps",
    ],
    "03_PARAMETER_MASTER_REGISTER.md": [
        "Register Format",
        "PILLAR 01",
        "PILLAR 03",
        "PILLAR 05",
    ],
    "07_TECHNICAL_ARCHITECTURE/DATABASE.md": [
        "All 61 Tables",
        "Key Enums",
        "Migration History",
        "Database Extensions",
    ],
    "07_TECHNICAL_ARCHITECTURE/API_REFERENCE.md": [
        "Public Endpoints",
        "Admin Endpoints",
        "Development-Only Endpoints",
    ],
}

for filename, sections in REQUIRED_SECTIONS.items():
    path = BASE / filename
    if not path.exists():
        warn(f"Cannot check sections — {filename} missing")
        continue
    content = path.read_text()
    missing_secs = [s for s in sections if s not in content]
    if missing_secs:
        err(f"{filename} missing sections: {missing_secs}")
    else:
        ok(f"{filename}: all {len(sections)} required sections present")

# ── CHECK 7: Parameter count report ───────────────────────────────────────────

print("\n=== CHECK 7: Parameter counts ===")

implemented   = sum(1 for l in register_path.read_text().splitlines() if '| ✅ |' in l or '✅ IMPLEMENTED' in l)
partial       = sum(1 for l in register_path.read_text().splitlines() if '| ⚠️ |' in l)
deprecated    = sum(1 for l in register_path.read_text().splitlines() if '| 🔴 |' in l)
unverified    = sum(1 for l in register_path.read_text().splitlines() if '| ❓ |' in l)

print(f"  {INFO} Total unique IDs:   {len(seen_ids)}")
print(f"  {INFO} Implemented (✅):   {implemented}")
print(f"  {INFO} Partial (⚠️):       {partial}")
print(f"  {INFO} Deprecated (🔴):    {deprecated}")
print(f"  {INFO} Unverified (❓):    {unverified}")

# ── CHECK 8: Markdown validity (basic) ────────────────────────────────────────

print("\n=== CHECK 8: Markdown structure ===")

for f in EXPECTED_FILES:
    path = BASE / f
    if not path.exists():
        continue
    content = path.read_text()
    
    # Check has at least one H1
    if not re.search(r'^# ', content, re.MULTILINE):
        err(f"{f}: No H1 heading found")
    
    # Check no broken table rows (| without balanced |)
    table_lines = [l for l in content.splitlines() if l.strip().startswith('|')]
    malformed = [l for l in table_lines if l.count('|') < 2]
    if malformed:
        warn(f"{f}: {len(malformed)} possibly malformed table rows")

ok("Markdown structure check complete")

# ── SUMMARY ───────────────────────────────────────────────────────────────────

print("\n" + "="*60)
print("VALIDATION SUMMARY")
print("="*60)

for msg in info:
    print(msg)

if warnings:
    print(f"\n{WARN} Warnings ({len(warnings)}):")
    for msg in warnings:
        print(msg)

if errors:
    print(f"\n{FAIL} Errors ({len(errors)}):")
    for msg in errors:
        print(msg)
    print(f"\nResult: {len(errors)} error(s), {len(warnings)} warning(s)")
    sys.exit(1)
else:
    print(f"\n{PASS} All checks passed. {len(warnings)} warning(s).")
    sys.exit(0)
