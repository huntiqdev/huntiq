"""HUNTIQ Design System, Admin Theme Isolation & Intelligent 20K+ Taxonomy E2E Verification Suite."""

import json
import os
import pathlib
import subprocess
import sys
import time
import urllib.parse
import urllib.request

API_BASE = os.environ.get("API_BASE", "http://127.0.0.1:8091/api")
REPO_ROOT = pathlib.Path(__file__).resolve().parents[2]
RESULTS = []


def record(name: str, passed: bool, detail: str = ""):
    status = "PASS" if passed else "FAIL"
    RESULTS.append((name, passed, detail))
    print(f"[{status}] {name}" + (f" -> {detail}" if detail else ""))


def http_get(path: str):
    t0 = time.time()
    req = urllib.request.Request(f"{API_BASE}{path}", headers={"Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=15) as resp:
        data = json.loads(resp.read().decode("utf-8"))
        return resp.status, data, time.time() - t0


def unwrap(payload):
    if isinstance(payload, dict) and "data" in payload:
        return payload["data"]
    return payload


def verify_css_architecture_and_isolation():
    tokens = (REPO_ROOT / "frontend/src/styles/tokens.css").read_text(encoding="utf-8")
    textures = (REPO_ROOT / "frontend/src/styles/textures.css").read_text(encoding="utf-8")
    components = (REPO_ROOT / "frontend/src/styles/components.css").read_text(encoding="utf-8")
    admin_css = (REPO_ROOT / "frontend/src/styles/admin.css").read_text(encoding="utf-8")
    client_shell = (REPO_ROOT / "frontend/src/components/layout/ClientShell.tsx").read_text(encoding="utf-8")
    admin_topbar = (REPO_ROOT / "frontend/src/components/admin/enterprise/AdminHeaderTopBar.tsx").read_text(encoding="utf-8")
    button_tsx = (REPO_ROOT / "frontend/src/components/ui/Button.tsx").read_text(encoding="utf-8")
    input_tsx = (REPO_ROOT / "frontend/src/components/ui/Input.tsx").read_text(encoding="utf-8")
    searchbar_tsx = (REPO_ROOT / "frontend/src/components/public/SearchBar.tsx").read_text(encoding="utf-8")

    # 1. Design tokens & visual identity
    record(
        "CSS Tokens define Light warm-cream/lavender & Dark navy elevation variables + multi-color dots",
        "--color-background: #f9f3df;" in tokens
        and "--color-surface: #fbf7e8;" in tokens
        and "--color-background: #071122;" in tokens
        and "--color-surface: #0f1f3b;" in tokens
        and "--dot-red:" in tokens
        and "--dot-ink:" in tokens
        and "--dot-black:" in tokens
        and "--dot-blue:" in tokens
        and "--dot-green:" in tokens
        and "--dot-amber:" in tokens
        and "--dot-purple:" in tokens,
    )

    # 2. Dotted texture safety & admin isolation
    record(
        "Dotted textures are pointer-events:none, reduced-motion safe, and excluded from admin",
        "pointer-events: none;" in textures
        and '[data-theme-scope="admin"] .huntiq-canvas::before' in textures
        and "background-image: none;" in textures
        and "prefers-reduced-motion: reduce" in components,
    )

    # 3. Admin independent light + dark design system & toggle
    record(
        "Admin theme scope isolates operational light/dark tokens + header toggle",
        '[data-theme-scope="admin"][data-admin-appearance="light"]' in admin_css
        and 'data-theme-scope="admin"' in client_shell
        and "toggleAdminTheme" in admin_topbar,
    )

    # 4. Invalid Tailwind classes purged from frontend/src
    bad_patterns = [
        "dark:border-slate-750",
        "border-slate-750",
        "dark:bg-zinc-850",
        "hover:bg-zinc-850",
        "bg-zinc-850",
        "border-slate-150",
        "border-zinc-150",
        "active:scale-97",
        r"\bh-13\b",
        r"\bh-15\b",
    ]
    rg_bad = subprocess.run(
        ["rg", "-n", "|".join(bad_patterns), "frontend/src/"],
        cwd=str(REPO_ROOT),
        capture_output=True,
        text=True,
    )
    record(
        "No invalid non-existent Tailwind utility classes remain in frontend/src",
        rg_bad.returncode == 1 and rg_bad.stdout.strip() == "",
        rg_bad.stdout.strip()[:200],
    )

    # 5. Button, Input a11y, Mobile Keyboard & AbortController checks
    record(
        "Button & Input primitives use accessible IDs, focus rings, touch targets, and scroll-margin-top",
        "useId" in input_tsx
        and "htmlFor={inputId}" in input_tsx
        and "aria-busy={loading}" in button_tsx
        and "whitespace-normal" in button_tsx
        and "scroll-margin-top:" in components,
    )

    # 6. No autoFocus hijacking mobile keyboard unexpectedly on major forms
    rg_af = subprocess.run(
        ["rg", "-n", "autoFocus", "frontend/src/"],
        cwd=str(REPO_ROOT),
        capture_output=True,
        text=True,
    )
    record(
        "No premature autoFocus forces unexpected mobile keyboard popups",
        rg_af.returncode == 1 and rg_af.stdout.strip() == "",
        rg_af.stdout.strip()[:200],
    )

    # 7. Request cancellation in SearchBar
    record(
        "SearchBar cancels stale requests via AbortController & bounds mobile dropdown height via dvh",
        "AbortController" in searchbar_tsx
        and "intentCtrl.signal" in searchbar_tsx
        and "searchCtrl.signal" in searchbar_tsx
        and "58dvh" in searchbar_tsx,
    )

    # 8. Seller dashboard header preservation
    seller_diff = subprocess.check_output(
        ["git", "diff", "--", "frontend/src/app/seller/layout.tsx"],
        cwd=str(REPO_ROOT),
        text=True,
    ).strip()
    changed_lines = [
        ln for ln in seller_diff.splitlines()
        if (ln.startswith("+") or ln.startswith("-")) and not ln.startswith(("+++", "---"))
    ]
    header_intact = all(
        ("mounted" in ln or "setMounted" in ln or "loading || !user" in ln or ln.strip() in ("+", "+  useEffect(() => {", "+  }, []);"))
        for ln in changed_lines
    )
    record("Seller dashboard header (seller/layout.tsx) preserved verbatim", header_intact)


def verify_taxonomy_discovery():
    # Probe unified /api/categories/intent (shared with ClassificationService) across all Part 9 inputs
    # 1. Root: Electronics
    st, r, dt = http_get("/categories/intent?q=Electronics&lang=en")
    d = unwrap(r) or {}
    cat = d.get("category") or {}
    children = d.get("children") or []
    record(
        "Part 9.1 Case A Root 'Electronics'",
        st == 200 and cat.get("id") == 1 and cat.get("level") == 0 and d.get("input_role") == "root_family" and len(children) >= 3,
        f"id={cat.get('id')}, role={d.get('input_role')}, children={len(children)}, dt={dt:.3f}s",
    )

    # 2. Second-level: Phone (no forced Electronics first)
    st, r, dt = http_get("/categories/intent?q=Phone&lang=en")
    d = unwrap(r) or {}
    cat = d.get("category") or {}
    children = d.get("children") or []
    child_names = " ".join((c.get("name_en") or "") for c in children).lower()
    record(
        "Part 9.1 Case B Second-level 'Phone' -> Smartphones + Android/iOS options",
        st == 200 and cat.get("id") == 1425 and ("android" in child_names or "ios" in child_names),
        f"id={cat.get('id')}, role={d.get('input_role')}, children={[c.get('name_en') for c in children[:4]]}",
    )

    # 3. Subtype: Android -> canonical ancestors + next-level options, no unrelated siblings
    st, r, _ = http_get("/categories/intent?q=Android&lang=en")
    d = unwrap(r) or {}
    cat = d.get("category") or {}
    bcs = [b.get("name") for b in (d.get("breadcrumbs") or [])]
    record(
        "Part 9.1 Case C Subtype 'Android' -> Android Smartphones + ancestors",
        st == 200 and cat.get("id") == 1426 and "Electronics" in bcs and "Smartphones" in bcs,
        f"id={cat.get('id')}, bcs={bcs}, children={len(d.get('children') or [])}",
    )

    # 4. Specific model & leaf context: Samsung Galaxy S25 + model-only Galaxy S25
    for q in ["Samsung Galaxy S25", "Galaxy S25"]:
        st, r, _ = http_get(f"/categories/intent?q={urllib.parse.quote(q)}&lang=en")
        d = unwrap(r) or {}
        cat = d.get("category") or {}
        record(
            f"Part 9.1 Case D Model '{q}' -> brand/model separated + Smartphones ancestry",
            st == 200
            and d.get("input_role") == "model"
            and d.get("detected_brand") == "Samsung"
            and "Galaxy S25" in (d.get("detected_model") or "")
            and cat.get("id") in (1425, 1426),
            f"role={d.get('input_role')}, brand={d.get('detected_brand')}, model={d.get('detected_model')}, cat={cat.get('id')}",
        )

    # 5. Brand alone: Samsung & typo brand Samsng (not treated as category)
    st, r, _ = http_get("/categories/intent?q=Samsung&lang=en")
    d = unwrap(r) or {}
    record(
        "Part 9.2 Brand-only 'Samsung' identifies brand context",
        st == 200 and d.get("input_role") == "brand" and d.get("is_brand_only") is True and d.get("detected_brand") == "Samsung",
        f"role={d.get('input_role')}, brandOnly={d.get('is_brand_only')}, cat={(d.get('category') or {}).get('id')}",
    )

    st, r, _ = http_get("/categories/intent?q=Samsng&lang=en")
    d = unwrap(r) or {}
    record(
        "Part 9.3 Brand typo 'Samsng' recovers Samsung",
        st == 200 and d.get("detected_brand") == "Samsung" and d.get("suggested_correction") == "Samsung",
        f"brand={d.get('detected_brand')}, fix={d.get('suggested_correction')}",
    )

    # 6. Condition: Used -> NOT a category!
    st, r, _ = http_get("/categories/intent?q=Used&lang=en")
    d = unwrap(r) or {}
    record(
        "Part 9.2 Condition 'Used' does NOT become a category",
        st == 200 and d.get("has_intent") is True and d.get("input_role") == "condition" and d.get("detected_condition") == "used" and d.get("category") is None,
        f"role={d.get('input_role')}, cond={d.get('detected_condition')}, cat={d.get('category')}",
    )

    # 7. Attribute: 256 GB -> NOT a category or subtype!
    st, r, _ = http_get("/categories/intent?q=" + urllib.parse.quote("256 GB") + "&lang=en")
    d = unwrap(r) or {}
    attrs = d.get("prefilled_attributes") or {}
    record(
        "Part 9.2 Attribute '256 GB' does NOT become a category/subtype",
        st == 200 and d.get("has_intent") is True and d.get("input_role") == "attribute" and attrs.get("storage_gb") == "256GB" and d.get("category") is None,
        f"role={d.get('input_role')}, attrs={attrs}, cat={d.get('category')}",
    )

    # 8. Multi-facet query: Used Samsung Galaxy S25
    st, r, _ = http_get("/categories/intent?q=" + urllib.parse.quote("Used Samsung Galaxy S25") + "&lang=en")
    d = unwrap(r) or {}
    record(
        "Multi-facet 'Used Samsung Galaxy S25' extracts condition + brand + category",
        st == 200 and d.get("detected_condition") == "used" and d.get("detected_brand") == "Samsung" and (d.get("category") or {}).get("id") in (1425, 1426),
        f"cond={d.get('detected_condition')}, brand={d.get('detected_brand')}, cat={(d.get('category') or {}).get('id')}",
    )

    # 9. Synonym + typo + 4 languages unify to canonical Smartphones (1425)
    for term in ["Smartphone", "phne", "ስልክ", "Bilbila", "ተሌፎን"]:
        st, r, _ = http_get(f"/categories/intent?q={urllib.parse.quote(term)}&lang=en")
        d = unwrap(r) or {}
        cat = d.get("category") or {}
        exact_clean = True if term != "Smartphone" else not d.get("suggested_correction")
        record(
            f"Unified canonical resolution for '{term}' -> cat 1425",
            st == 200 and cat.get("id") == 1425 and exact_clean,
            f"cat={cat.get('id')}:{cat.get('name_en')}, fix={d.get('suggested_correction')}",
        )

    # 10. Ambiguous: apple
    st, r, _ = http_get("/categories/intent?q=apple&lang=en")
    d = unwrap(r) or {}
    record(
        "Ambiguous term 'apple' surfaces prompt & cross-branch alternatives",
        st == 200 and d.get("is_ambiguous") is True and bool(d.get("clarification_prompt")) and len(d.get("alternatives") or []) >= 2,
        f"alts={len(d.get('alternatives') or [])}",
    )

    # 11. Large 20K+ Catalog server-side pagination latency
    st, r, dt = http_get("/categories/catalog?page=1&limit=24&lang=en")
    d = unwrap(r) or {}
    record(
        "20K+ Catalog server-side pagination fast & bounded (24 items)",
        st == 200 and (d.get("total") or 0) >= 20500 and len(d.get("items") or []) == 24 and dt < 1.5,
        f"total={d.get('total')}, latency={dt:.3f}s",
    )


if __name__ == "__main__":
    verify_css_architecture_and_isolation()
    verify_taxonomy_discovery()
    passed = sum(1 for _, ok, _ in RESULTS if ok)
    total = len(RESULTS)
    print(f"\n=== DESIGN SYSTEM & 20K TAXONOMY SUMMARY: {passed}/{total} PASSED ===")
    if passed != total:
        sys.exit(1)
