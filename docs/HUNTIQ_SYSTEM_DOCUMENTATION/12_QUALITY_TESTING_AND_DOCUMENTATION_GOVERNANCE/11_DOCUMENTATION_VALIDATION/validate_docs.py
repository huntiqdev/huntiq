#!/usr/bin/env python3
"""HUNTIQ documentation validator.

Validates the documentation tree at docs/HUNTIQ_SYSTEM_DOCUMENTATION.

Checks (stdlib-only; no external renderers are invoked):
  1. Structure      - 12 pillar directories present; each pillar has 00_DOMAIN_INDEX.md
  2. Non-empty      - every .md file has substantive content (>200 bytes)
  3. Placeholder    - flags obvious placeholder bodies (TODO/FIXME-only files)
  4. Citation       - every .md carries a Source block OR a Document ID/Pillar
                      registration header (per documentation standards)
  5. Links          - relative markdown links and image refs resolve to real files
  6. Mermaid        - every ```mermaid fence is balanced and starts with a known
                      diagram keyword (flowchart|sequenceDiagram|erDiagram|
                      stateDiagram|classDiagram|journey|gantt|mindmap|graph)
                      Full rendering is NOT_VALIDATED (no renderer installed).
  7. Status drift   - flags stale aggregate status markers in root documents
                      ("In Progress" pillar statuses) that contradict completion

Exit code 0 = all checks passed; 1 = failures found (listed on stdout).
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]  # docs/HUNTIQ_SYSTEM_DOCUMENTATION
PILLARS = sorted(p.name for p in ROOT.iterdir() if p.is_dir() and p.name[:2].isdigit())

MERMAID_KEYWORDS = tuple(k.lower() for k in (
    "flowchart", "graph", "sequenceDiagram", "erDiagram", "stateDiagram",
    "classDiagram", "journey", "gantt", "mindmap", "timeline", "pie",
))

failures = []
warnings = []

# --- 1. Structure -------------------------------------------------------------
expected_pillars = 12
if len(PILLARS) != expected_pillars:
    failures.append(f"Structure: expected {expected_pillars} pillar directories, found {len(PILLARS)}: {PILLARS}")
for pillar in PILLARS:
    idx = ROOT / pillar / "00_DOMAIN_INDEX.md"
    if not idx.exists():
        failures.append(f"Structure: missing domain index {pillar}/00_DOMAIN_INDEX.md")

md_files = sorted(ROOT.rglob("*.md"))

# --- 2/3. Non-empty and placeholder -------------------------------------------
for f in md_files:
    text = f.read_text(encoding="utf-8", errors="replace")
    rel = f.relative_to(ROOT).as_posix()
    if len(text.strip()) < 200:
        failures.append(f"Empty/placeholder: {rel} has no substantive content")
    elif re.fullmatch(r"\s*(TODO|FIXME|TBD|PLACEHOLDER)\s*", text, re.I):
        failures.append(f"Placeholder: {rel} contains only placeholder text")

# --- 4. Citation headers --------------------------------------------------------
for f in md_files:
    text = f.read_text(encoding="utf-8", errors="replace")
    rel = f.relative_to(ROOT).as_posix()
    head = "\n".join(text.splitlines()[:10])
    has_source = "**Source:**" in head or re.search(r"^#+ .*Source", text, re.M)
    has_header = ("**Pillar:**" in head) or ("**Document ID:**" in head)
    if not (has_source or has_header):
        failures.append(f"Citation: {rel} lacks Source block or Document ID/Pillar header")

# --- 5. Relative link resolution ----------------------------------------------
link_re = re.compile(r"\]\(([^)#\s]+)(?:#[^)\s]*)?\)")
for f in md_files:
    text = f.read_text(encoding="utf-8", errors="replace")
    rel = f.relative_to(ROOT).as_posix()
    for m in link_re.finditer(text):
        target = m.group(1)
        if target.startswith(("http://", "https://", "mailto:", "kiro-artifact://")):
            continue
        if target.startswith("#"):  # in-file anchor; heading-existence not checked
            continue
        cand = (f.parent / target).resolve()
        try:
            cand.relative_to(ROOT.resolve())
        except ValueError:
            warnings.append(f"Link escapes docs root: {rel} -> {target}")
            continue
        if not cand.exists():
            failures.append(f"Broken link: {rel} -> {target}")

# --- 6. Mermaid fence sanity (syntax-level only; rendering NOT_VALIDATED) -------
for f in md_files:
    text = f.read_text(encoding="utf-8", errors="replace")
    rel = f.relative_to(ROOT).as_posix()
    fences = re.findall(r"```mermaid\n(.*?)```", text, re.S)
    for body in fences:
        first = body.strip().splitlines()[0].strip() if body.strip() else ""
        if not first or not first.split()[0].lower().startswith(MERMAID_KEYWORDS):
            failures.append(f"Mermaid: {rel} fence missing diagram keyword (got: {first[:40]!r})")
    opens = len(re.findall(r"```mermaid", text))
    closes = len(re.findall(r"```", text)) - len(re.findall(r"```mermaid", text))
    if opens and opens > closes:
        failures.append(f"Mermaid: {rel} has unclosed mermaid fence")

# --- 7. Status drift in root navigation -----------------------------------------
master = ROOT / "00_MASTER_INDEX.md"
if master.exists():
    mtext = master.read_text(encoding="utf-8", errors="replace")
    if "🔄 In Progress" in mtext:
        failures.append("Status drift: 00_MASTER_INDEX.md still marks pillars 'In Progress' after completion")

print(f"Validated {len(md_files)} markdown files across {len(PILLARS)} pillars.")
print("Mermaid rendering: NOT_VALIDATED (no renderer installed); syntax-level checks applied.")
if warnings:
    print(f"\nWarnings ({len(warnings)}):")
    for w in warnings:
        print(f"  ! {w}")
if failures:
    print(f"\nFAILURES ({len(failures)}):")
    for x in failures:
        print(f"  X {x}")
    sys.exit(1)
print("\nPASS: all structure, content, citation, link, mermaid-syntax, and status checks passed.")
