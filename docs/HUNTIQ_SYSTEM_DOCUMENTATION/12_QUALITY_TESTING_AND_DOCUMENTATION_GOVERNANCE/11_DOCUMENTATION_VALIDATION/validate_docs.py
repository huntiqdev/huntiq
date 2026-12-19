#!/usr/bin/env python3
"""Validate HUNTIQ documentation structure and repository-local Markdown links.

Checks:
  1. Required 12-pillar structure and domain indexes.
  2. Non-empty documentation and repository Markdown files.
  3. Required source/document metadata for files under the documentation tree.
  4. Relative links (including heading anchors) resolve within the repository.
  5. Mermaid fences are balanced and begin with a recognized diagram keyword.
  6. Legacy aggregate status marker is absent from the master index.

Mermaid rendering and runtime/source claims are not verified by this script.
"""

import re
import sys
import unicodedata
from pathlib import Path
from urllib.parse import unquote, urlsplit

DOCS_ROOT = Path(__file__).resolve().parents[2]
REPO_ROOT = Path(__file__).resolve().parents[4]
SKIP_DIRS = {".git", "node_modules", ".next", ".turbo", "vendor", "dist", "build", ".venv"}
MERMAID_KEYWORDS = tuple(k.lower() for k in (
    "flowchart", "graph", "sequenceDiagram", "erDiagram", "stateDiagram",
    "classDiagram", "journey", "gantt", "mindmap", "timeline", "pie",
))

failures = []


def markdown_files(root: Path):
    out = []
    for path in root.rglob("*"):
        if not path.is_file() or any(part in SKIP_DIRS for part in path.parts):
            continue
        suffix = path.suffix.lower()
        if suffix in {".md", ".markdown"} or path.name.lower().startswith("readme"):
            out.append(path)
    return sorted(out)


def slug_heading(heading: str) -> str:
    heading = re.sub(r"!\[([^]]*)\]\([^)]*\)", r"\1", heading)
    heading = re.sub(r"\[([^]]+)\]\([^)]*\)", r"\1", heading)
    heading = heading.replace("`", "")
    heading = unicodedata.normalize("NFKD", heading).encode("ascii", "ignore").decode().lower()
    heading = re.sub(r"[^a-z0-9 _-]", "", heading)
    heading = re.sub(r"[\s]+", "-", heading.strip())
    return re.sub(r"-+", "-", heading)


# 1. Documentation structure.
pillars = sorted(p.name for p in DOCS_ROOT.iterdir() if p.is_dir() and p.name[:2].isdigit())
if len(pillars) != 12:
    failures.append(f"Structure: expected 12 pillar directories, found {len(pillars)}")
for pillar in pillars:
    if not (DOCS_ROOT / pillar / "00_DOMAIN_INDEX.md").is_file():
        failures.append(f"Structure: missing {pillar}/00_DOMAIN_INDEX.md")

repo_md = markdown_files(REPO_ROOT)
docs_md = markdown_files(DOCS_ROOT)

# 2/3. Non-empty files and citation/document metadata within formal docs.
for path in repo_md:
    body = path.read_text(encoding="utf-8", errors="replace")
    if len(body.strip()) < 200:
        failures.append(f"Empty/short Markdown: {path.relative_to(REPO_ROOT)}")
    if path.is_relative_to(DOCS_ROOT):
        head = "\n".join(body.splitlines()[:12])
        has_source = "**Source:**" in head or re.search(r"^#+ .*Source", body, re.M)
        has_header = "**Pillar:**" in head or "**Document ID:**" in head
        if not (has_source or has_header):
            failures.append(f"Documentation metadata missing: {path.relative_to(REPO_ROOT)}")

# 4. Markdown links resolve in the repository, allowing source-code links outside docs.
link_re = re.compile(r"!?\[[^]]*\]\(([^)]+)\)")
for path in repo_md:
    body = path.read_text(encoding="utf-8", errors="replace")
    headings = {}
    duplicate_counts = {}
    for line in body.splitlines():
        m = re.match(r"^#{1,6}\s+(.+?)\s*#*\s*$", line)
        if m:
            base = slug_heading(m.group(1))
            count = duplicate_counts.get(base, 0)
            headings[base if count == 0 else f"{base}-{count}"] = True
            duplicate_counts[base] = count + 1
    for match in link_re.finditer(body):
        raw = match.group(1).strip()
        if raw.startswith(("http://", "https://", "mailto:", "kiro-artifact://", "data:")):
            continue
        target = unquote(raw.split()[0])
        if target.startswith("#"):
            destination = path
            anchor = target[1:]
        else:
            parsed = urlsplit(target)
            destination = (path.parent / parsed.path).resolve()
            anchor = parsed.fragment
        try:
            destination.relative_to(REPO_ROOT.resolve())
        except ValueError:
            failures.append(f"Link escapes repository: {path.relative_to(REPO_ROOT)} -> {raw}")
            continue
        if not destination.exists():
            failures.append(f"Broken link: {path.relative_to(REPO_ROOT)} -> {raw}")
            continue
        if anchor and destination.is_file() and destination.suffix.lower() in {".md", ".markdown"}:
            target_body = destination.read_text(encoding="utf-8", errors="replace")
            target_headings = set()
            seen = {}
            for line in target_body.splitlines():
                m = re.match(r"^#{1,6}\s+(.+?)\s*#*\s*$", line)
                if m:
                    base = slug_heading(m.group(1))
                    count = seen.get(base, 0)
                    target_headings.add(base if count == 0 else f"{base}-{count}")
                    seen[base] = count + 1
            if anchor not in target_headings:
                failures.append(f"Broken heading anchor: {path.relative_to(REPO_ROOT)} -> {raw}")

# 5. Mermaid fence sanity only; no rendering engine is invoked.
for path in repo_md:
    body = path.read_text(encoding="utf-8", errors="replace")
    mermaid_open = len(re.findall(r"^```mermaid\s*$", body, re.M))
    fence_total = len(re.findall(r"^```", body, re.M))
    if mermaid_open > fence_total - mermaid_open:
        failures.append(f"Mermaid: unclosed fence in {path.relative_to(REPO_ROOT)}")
    for diagram in re.findall(r"^```mermaid\s*\n(.*?)^```", body, re.M | re.S):
        first = diagram.strip().splitlines()[0].strip() if diagram.strip() else ""
        if not first or not first.split()[0].lower().startswith(MERMAID_KEYWORDS):
            failures.append(f"Mermaid: unrecognized diagram header in {path.relative_to(REPO_ROOT)}: {first[:40]!r}")

# 6. Avoid stale aggregate completion markers in the primary index.
master = DOCS_ROOT / "00_MASTER_INDEX.md"
if master.exists() and "🔄 In Progress" in master.read_text(encoding="utf-8", errors="replace"):
    failures.append("Status drift: master index contains legacy 'In Progress' pillar status")

print(f"Discovered {len(repo_md)} repository Markdown files; validated {len(docs_md)} documentation-tree files across {len(pillars)} pillars.")
print("Mermaid rendering: NOT_VALIDATED; link anchors and diagram fence/header checks were applied.")
if failures:
    print(f"\nFAILURES ({len(failures)}):")
    for failure in failures:
        print(f"  X {failure}")
    sys.exit(1)
print("\nPASS: structure, non-empty files, documentation metadata, repository links/anchors, and Mermaid fence/header checks passed.")
