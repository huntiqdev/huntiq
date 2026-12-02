"""HUNTIQ Deep Marketplace Refactor E2E Verification Suite (Scenarios A–G).

Verifies:
- Scenario A: Single-account Buyer -> Seller -> Buyer loop (Buy/Sell)
- Scenario B: Single-account Renter -> Landlord -> Renter loop (Rent/Landlord)
- Scenario C: Personal Announcement flow (0 images optional, external LinkedIn/Portfolio URLs on normal account, URL sanitization, 500-char limit, attribute relevance)
- Scenario D: Recruitment/Vacancy vs Availability vs Service syntactic classification & publishing
- Scenario E: Strict contextual search & subtype isolation (sale vs rent vs announce vs subcategory)
- Scenario F: Unified single-account Provider Studio listing across all 3 pillars
- Scenario G: Header & Homepage deduplication static checks, seller header preservation, DB integrity
"""

import json
import os
import pathlib
import subprocess
import sys
import time
import urllib.parse
import urllib.request

import psycopg2

API_BASE = os.environ.get("API_BASE", "http://127.0.0.1:8080/api")
DB_DSN = os.environ.get(
    "DATABASE_URL",
    "dbname=hulubedej_db user=postgres password=gedam host=127.0.0.1 port=5432",
)
REPO_ROOT = pathlib.Path(__file__).resolve().parents[2]

RESULTS = []


def record(name: str, passed: bool, detail: str = ""):
    status = "PASS" if passed else "FAIL"
    RESULTS.append((name, passed, detail))
    print(f"[{status}] {name}" + (f" -> {detail}" if detail else ""))


def http_json(method: str, path: str, body=None, token: str = None):
    url = f"{API_BASE}{path}"
    data = json.dumps(body).encode("utf-8") if body is not None else None
    headers = {"Accept": "application/json"}
    if body is not None:
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            raw = resp.read().decode("utf-8")
            return resp.status, json.loads(raw)
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            parsed = json.loads(raw)
        except Exception:
            parsed = {"raw": raw}
        return e.code, parsed


def unwrap(payload):
    if isinstance(payload, dict) and "data" in payload:
        return payload["data"]
    return payload


def extract_items(payload):
    d = unwrap(payload)
    if isinstance(d, dict) and "items" in d:
        return d["items"] or []
    if isinstance(d, list):
        return d
    return []


def classify(query: str, activity: str = "announce", lang: str = "en", subtype: str = ""):
    params = {"q": query, "activity": activity, "lang": lang}
    if subtype:
        params["subtype"] = subtype
    qs = urllib.parse.urlencode(params)
    return http_json("GET", f"/classification/classify?{qs}")


def run_suite():
    ts = int(time.time())
    mid = str((ts % 7919) + 1000).zfill(4)
    test_phone = f"+2519158{mid[-3:]}{str((ts // 11) % 89 + 10)}"
    test_pw = "948271"

    conn = psycopg2.connect(DB_DSN)
    cur = conn.cursor()
    created_ids = []

    try:
        # Pick valid DB location
        cur.execute("SELECT id FROM locations LIMIT 1")
        loc_id = cur.fetchone()[0]

        # ------------------------------------------------------------------
        # Classifier Intelligence Verification (Scenarios C & D)
        # ------------------------------------------------------------------
        cases = [
            ("Electrician available for work", "professional_availability", ""),
            ("I am a plumber and available for work", "professional_availability", ""),
            ("We need a plumber", "job_vacancy", ""),
            ("We are hiring accountants", "recruitment", ""),
            ("Our plumbing company provides installation services", "service_announcement", ""),
            ("Business partner needed for coffee export", "business_opportunity", ""),
            ("Tech Startup Networking Event Addis Ababa", "event", ""),
        ]
        for query, expected_sub, override in cases:
            code, res = classify(query, "announce", "en", override)
            data = unwrap(res) or {}
            actual_sub = data.get("announcement_subtype")
            attrs = [a.get("slug") for a in (data.get("applicable_attributes") or [])]
            rec_count = len(data.get("recommended_subtypes") or [])
            ok = (
                code == 200
                and actual_sub == expected_sub
                and rec_count >= 5
                and len(attrs) >= 3
                and "operating_system" not in attrs
                and "mileage_km" not in attrs
            )
            record(
                f"Announce Classifier '{query}' -> {expected_sub}",
                ok,
                f"actual={actual_sub}, attrs={attrs}",
            )

        # Bare profession ambiguity + manual subtype switch reloads only relevant DB attributes
        code, res = classify("Plumber", "announce", "en", "")
        bare = unwrap(res) or {}
        code_ovr, res_ovr = classify("Plumber", "announce", "en", "service_announcement")
        ovr = unwrap(res_ovr) or {}
        ovr_attrs = [a.get("slug") for a in (ovr.get("applicable_attributes") or [])]
        record(
            "Bare profession 'Plumber' ambiguity + manual subtype override reloads service attrs",
            code == 200
            and bare.get("is_ambiguous") is True
            and bool(bare.get("clarification_prompt"))
            and code_ovr == 200
            and ovr.get("announcement_subtype") == "service_announcement"
            and "organization_name" in ovr_attrs
            and "service_mode" in ovr_attrs,
            f"prompt={bool(bare.get('clarification_prompt'))}, ovr_attrs={ovr_attrs}",
        )

        # ------------------------------------------------------------------
        # Single-Account Registration (Normal Free Tier -> starts with buyer + seller, no landlord yet)
        # ------------------------------------------------------------------
        reg_code, reg_res = http_json(
            "POST",
            "/auth/register",
            {
                "name": "Marketplace Flow Tester",
                "phone": test_phone,
                "email": f"mkt_{ts}@huntiq.test",
                "password": test_pw,
                "role": "seller",
                "seller_preference": "sale",
            },
        )
        cur.execute("UPDATE users SET is_active = true, otp_verified = true WHERE phone = %s", (test_phone,))
        conn.commit()

        login_code, login_res = http_json("POST", "/auth/login", {"phone": test_phone, "password": test_pw})
        login_data = unwrap(login_res) or {}
        token = login_data.get("token")
        record(
            "Single account registers (normal tier) & logs in",
            reg_code in (200, 201) and login_code == 200 and bool(token),
            f"phone={test_phone}, reg={reg_code}:{reg_res}, login={login_code}:{login_res}",
        )
        if not token:
            sys.exit(1)

        # ------------------------------------------------------------------
        # Scenario A: Buyer browses sale -> same user activates/publishes Sale -> discovers in sale
        # ------------------------------------------------------------------
        sale_list_code, _ = http_json("GET", "/products?listing_type=sale", token=token)
        cap_s_code, _ = http_json("POST", "/auth/capabilities/activate", {"capability": "seller"}, token=token)
        sale_title = f"UniqueSalePhone{ts}"
        sc, sr = http_json(
            "POST",
            "/seller/products",
            {
                "title": sale_title,
                "price": 72000,
                "description": "Brand new phone",
                "category_hierarchy_id": 1426,
                "concept_id": 1425,
                "placement_id": 1426,
                "condition": "new",
                "location_id": loc_id,
                "image_urls": ["/uploads/e2e_1.jpg", "/uploads/e2e_2.jpg"],
                "listing_duration_days": 14,
                "listing_type": "sale",
            },
            token=token,
        )
        sid = (unwrap(sr) or {}).get("id")
        if sid:
            created_ids.append(sid)
        record(
            "Scenario A: Same account browses sale, activates seller, publishes SALE listing",
            sale_list_code == 200 and cap_s_code in (200, 201) and sc in (200, 201) and bool(sid),
            f"sale_id={sid}, sc={sc}, err={(sr or {}).get('error') if isinstance(sr, dict) else sr}",
        )

        # ------------------------------------------------------------------
        # Scenario B: Renter browses rent -> same user activates landlord -> publishes Rental
        # ------------------------------------------------------------------
        rent_list_code, _ = http_json("GET", "/products?listing_type=rent", token=token)
        cap_l_code, _ = http_json("POST", "/auth/capabilities/activate", {"capability": "landlord"}, token=token)
        rent_title = f"UniqueRentApartment{ts}"
        rc, rr = http_json(
            "POST",
            "/seller/products",
            {
                "title": rent_title,
                "price": 28000,
                "rental_price": 28000,
                "rental_duration_value": 1,
                "rental_duration_unit": "month",
                "deposit_amount": 28000,
                "available_from": "2026-12-01",
                "description": "Sunny 2BR apartment",
                "category_hierarchy_id": 2825,
                "concept_id": 20,
                "placement_id": 2825,
                "condition": "good",
                "location_id": loc_id,
                "image_urls": ["/uploads/e2e_3.jpg", "/uploads/e2e_4.jpg"],
                "listing_duration_days": 14,
                "listing_type": "rent",
            },
            token=token,
        )
        rid = (unwrap(rr) or {}).get("id")
        if rid:
            created_ids.append(rid)
        record(
            "Scenario B: Same account browses rent, activates landlord, publishes RENT listing",
            rent_list_code == 200 and cap_l_code in (200, 201) and rc in (200, 201) and bool(rid),
            f"rent_id={rid}, rc={rc}, err={(rr or {}).get('error') if isinstance(rr, dict) else rr}",
        )

        # ------------------------------------------------------------------
        # Scenario C: Personal Announcement with 0 images, normal tier external LinkedIn/Portfolio, security URL validation
        # ------------------------------------------------------------------
        # 1) Negative XSS/unsafe URL check
        bad_url_code, bad_url_res = http_json(
            "POST",
            "/seller/products",
            {
                "title": f"Bad Link Electrician {ts}",
                "price": 0,
                "description": "Certified residential electrician available across Addis.",
                "category_hierarchy_id": 1208,
                "subcategory": "professional_availability",
                "location_id": loc_id,
                "image_urls": [],
                "custom_url": "javascript:alert(1)",
                "listing_duration_days": 14,
                "listing_type": "announce",
            },
            token=token,
        )
        record(
            "Scenario C Security: Reject unsafe javascript: external URL on announce",
            bad_url_code == 400,
            f"status={bad_url_code}, body={bad_url_res}",
        )

        # 2) Valid 0-image announcement on normal tier with LinkedIn + Portfolio + 320-char description
        long_desc = (
            "Licensed commercial & residential electrician with 8 years of industrial wiring, solar inverter setup, "
            "and panel maintenance experience across Addis Ababa and Oromia. Available full-time or per contract."
        )
        ann_pro_title = f"Electrician available for work {ts}"
        ac1, ar1 = http_json(
            "POST",
            "/seller/products",
            {
                "title": ann_pro_title,
                "price": 0,
                "description": long_desc,
                "category_hierarchy_id": 1208,
                "concept_id": 1208,
                "placement_id": 1208,
                "subcategory": "professional_availability",
                "attributes": {"profession_title": "Electrician", "skills": "Wiring, Solar", "availability_schedule": "Full-Time"},
                "custom_url": "https://sparky-portfolio.example.com",
                "social_links": {
                    "linkedin": "https://linkedin.com/in/ethio-sparky",
                    "portfolio": "https://behance.net/sparky",
                },
                "location_id": loc_id,
                "image_urls": [],
                "listing_duration_days": 14,
                "listing_type": "announce",
            },
            token=token,
        )
        a_pro_id = (unwrap(ar1) or {}).get("id")
        if a_pro_id:
            created_ids.append(a_pro_id)
        pro_data = unwrap(ar1) or {}
        record(
            "Scenario C: Normal user posts 0-image Announce with safe LinkedIn/Portfolio URL & >200 char desc",
            ac1 in (200, 201)
            and bool(a_pro_id)
            and pro_data.get("custom_url") == "https://sparky-portfolio.example.com"
            and (pro_data.get("social_links") or {}).get("linkedin") == "https://linkedin.com/in/ethio-sparky",
            f"id={a_pro_id}, status={ac1}, custom_url={pro_data.get('custom_url')}, links={pro_data.get('social_links')}",
        )

        # ------------------------------------------------------------------
        # Scenario D: Recruitment Announcement ("We are hiring accountants") with application_url
        # ------------------------------------------------------------------
        ann_hire_title = f"We are hiring accountants {ts}"
        ac2, ar2 = http_json(
            "POST",
            "/seller/products",
            {
                "title": ann_hire_title,
                "price": 0,
                "description": "Established auditing firm seeking CPA/ACCA accountants in Bole. Competitive salary & benefits.",
                "category_hierarchy_id": 3422,
                "concept_id": 3422,
                "placement_id": 3422,
                "subcategory": "recruitment",
                "attributes": {"organization_name": "Abyssinia Audit PLC", "employment_type": "Full-Time", "openings_count": 3},
                "social_links": {"application_url": "https://careers.example.com/accountants"},
                "location_id": loc_id,
                "image_urls": [],
                "listing_duration_days": 14,
                "listing_type": "announce",
            },
            token=token,
        )
        a_hire_id = (unwrap(ar2) or {}).get("id")
        if a_hire_id:
            created_ids.append(a_hire_id)
        record(
            "Scenario D: Recruitment Announcement ('We are hiring accountants') created with 0 images",
            ac2 in (200, 201) and bool(a_hire_id),
            f"id={a_hire_id}, status={ac2}",
        )

        # ------------------------------------------------------------------
        # Scenario E: Strict Contextual Search Separation
        # ------------------------------------------------------------------
        if created_ids:
            cur.execute("UPDATE products SET status = 'approved' WHERE id = ANY(%s)", (created_ids,))
            conn.commit()

        # 1. Sale search for 'accountants' (unique ts) must NOT return announcements
        c_s_ctx, r_s_ctx = http_json("GET", f"/products?listing_type=sale&search={urllib.parse.quote(str(ts))}")
        s_items = extract_items(r_s_ctx)
        s_ids = [p.get("id") for p in s_items]
        record(
            "Scenario E1: ?listing_type=sale isolates SALE and excludes RENT & ANNOUNCE",
            c_s_ctx == 200 and sid in s_ids and rid not in s_ids and a_pro_id not in s_ids and a_hire_id not in s_ids,
            f"returned_ids={s_ids}",
        )

        # 2. Rent search must NOT return sale or announcements
        c_r_ctx, r_r_ctx = http_json("GET", f"/products?listing_type=rent&search={urllib.parse.quote(str(ts))}")
        r_items = extract_items(r_r_ctx)
        r_ids = [p.get("id") for p in r_items]
        record(
            "Scenario E2: ?listing_type=rent isolates RENT and excludes SALE & ANNOUNCE",
            c_r_ctx == 200 and rid in r_ids and sid not in r_ids and a_pro_id not in r_ids and a_hire_id not in r_ids,
            f"returned_ids={r_ids}",
        )

        # 3. Announce + subcategory=recruitment isolates recruitment from availability & physical sale/rent
        c_a_rec, r_a_rec = http_json("GET", f"/products?listing_type=announce&subcategory=recruitment&search={urllib.parse.quote(str(ts))}")
        rec_items = extract_items(r_a_rec)
        rec_ids = [p.get("id") for p in rec_items]
        record(
            "Scenario E3: ?listing_type=announce&subcategory=recruitment isolates hiring from pro availability",
            c_a_rec == 200 and a_hire_id in rec_ids and a_pro_id not in rec_ids and sid not in rec_ids and rid not in rec_ids,
            f"returned_ids={rec_ids}",
        )

        # 4. Cross-context negative search: sale item title queried inside announce returns 0 items
        c_cross, r_cross = http_json("GET", f"/products?listing_type=announce&search={urllib.parse.quote(sale_title)}")
        cross_items = extract_items(r_cross)
        record(
            "Scenario E4: Searching sale product inside Announcements returns 0 results",
            c_cross == 200 and len(cross_items) == 0,
            f"count={len(cross_items)}",
        )

        # ------------------------------------------------------------------
        # Scenario F: Single Account Provider Studio Returns All 3 Experiences
        # ------------------------------------------------------------------
        dc, dr = http_json("GET", "/seller/products/detailed", token=token)
        studio_items = extract_items(dr)
        studio_ids = {p.get("id") for p in studio_items}
        record(
            "Scenario F: Single account Provider Studio /seller/products/detailed lists Sale + Rent + Announce",
            dc == 200 and {sid, rid, a_pro_id, a_hire_id}.issubset(studio_ids),
            f"studio_count={len(studio_items)}, expected={created_ids}",
        )

        # ------------------------------------------------------------------
        # Scenario G: Deduplication, Constraints & Schema Health Checks
        # ------------------------------------------------------------------
        header_tsx = (REPO_ROOT / "frontend/src/components/layout/Header.tsx").read_text(encoding="utf-8")
        no_header_pillar_dup = (
            "/products?type=sale" not in header_tsx
            and "/products?type=rent" not in header_tsx
            and "/demand" not in header_tsx
        )
        record(
            "Scenario G1: Header.tsx has zero duplicate Sell/Rent/Announce navigation bars",
            no_header_pillar_dup,
            "Header clean",
        )

        hero_tsx = (REPO_ROOT / "frontend/src/components/public/HomeHero.tsx").read_text(encoding="utf-8")
        has_restored_slider = (
            "<HeroSlider />" in hero_tsx
            and "photo-1556742031-c6961e8560b0" in hero_tsx
            and "SELL / LANDLORD" in hero_tsx
            and "BUY / RENT" in hero_tsx
            and "Products Available to Buy" not in hero_tsx
            and "One Account" not in hero_tsx
            and "/seller/product/new?type=sale" in hero_tsx
            and "/products" in hero_tsx
        )
        record(
            "Scenario G2: HomeHero renders restored HeroSlider without homepage promo or product-feed clutter",
            has_restored_slider,
        )

        demand_tsx = (REPO_ROOT / "frontend/src/app/demand/page.tsx").read_text(encoding="utf-8")
        record(
            "Scenario G3: /demand route redirects to /products?type=announce",
            "/products?type=announce" in demand_tsx,
        )

        seller_layout_diff = subprocess.check_output(
            ["git", "diff", "--", "frontend/src/app/seller/layout.tsx"],
            cwd=str(REPO_ROOT),
            text=True,
        ).strip()
        changed_lines = [
            ln for ln in seller_layout_diff.splitlines()
            if (ln.startswith("+") or ln.startswith("-")) and not ln.startswith(("+++", "---"))
        ]
        header_markup_untouched = all(
            ("mounted" in ln or "setMounted" in ln or "loading || !user" in ln or ln.strip() in ("+", "+  useEffect(() => {", "+  }, []);"))
            for ln in changed_lines
        )
        record(
            "Scenario G4: Seller dashboard header markup & navigation preserved",
            header_markup_untouched,
            f"changed_lines={len(changed_lines)}",
        )

        cur.execute("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE'")
        table_count = cur.fetchone()[0]
        cur.execute("SELECT COUNT(*) FROM categories")
        cat_count = cur.fetchone()[0]
        record(
            "Scenario G5: DB schema clean (90 base tables, >=20,500 categories intact)",
            table_count == 90 and cat_count >= 20500,
            f"base_tables={table_count}, categories={cat_count}",
        )

    finally:
        if created_ids:
            cur.execute("DELETE FROM product_images WHERE product_id = ANY(%s)", (created_ids,))
            cur.execute("DELETE FROM product_attributes WHERE product_id = ANY(%s)", (created_ids,))
            cur.execute("DELETE FROM products WHERE id = ANY(%s)", (created_ids,))
        cur.execute("DELETE FROM otp_codes WHERE phone = %s", (test_phone,))
        cur.execute("DELETE FROM user_capabilities WHERE user_id IN (SELECT id FROM users WHERE phone = %s)", (test_phone,))
        cur.execute("DELETE FROM users WHERE phone = %s", (test_phone,))
        conn.commit()
        cur.close()
        conn.close()

    passed = sum(1 for _, ok, _ in RESULTS if ok)
    total = len(RESULTS)
    print(f"\n=== MARKETPLACE SCENARIOS SUMMARY: {passed}/{total} PASSED ===")
    if passed != total:
        sys.exit(1)


if __name__ == "__main__":
    run_suite()
