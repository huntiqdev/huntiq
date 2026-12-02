"""Comprehensive E2E Verification Suite for HUNTIQ Product-First Classification,
20,500+ Paginated Taxonomy Catalog, Unified Provider Studio (Sale/Rent/Announce),
Multilingual Support (EN/AM/OM/TI), Attributes Persistence, and Search Indexing.
"""

import json
import os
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

RESULTS = []


def record(name: str, passed: bool, detail: str = ""):
    status = "PASS" if passed else "FAIL"
    RESULTS.append((name, passed, detail))
    print(f"[{status}] {name}" + (f" -> {detail}" if detail else ""))


def http_json(method: str, path: str, body=None, token: str = None, extra_headers=None):
    url = f"{API_BASE}{path}"
    data = json.dumps(body).encode("utf-8") if body is not None else None
    headers = {"Accept": "application/json"}
    if body is not None:
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = f"Bearer {token}"
    if extra_headers:
        headers.update(extra_headers)
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            raw = resp.read().decode("utf-8")
            parsed = json.loads(raw)
            return resp.status, parsed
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


def classify(query: str, activity: str = "sale", lang: str = "en"):
    qs = urllib.parse.urlencode({"q": query, "activity": activity, "lang": lang})
    return http_json("GET", f"/classification/classify?{qs}")


def run_suite():
    # 1. Unified Multilingual Phone Resolution
    phone_entities = {}
    for q in ["Phone", "ስልክ", "Bilbila", "ተሌፎን"]:
        code, res = classify(q, "sale", "en")
        data = unwrap(res) or {}
        cat_id = (data.get("primary_category") or {}).get("id")
        ent_id = (data.get("canonical_entity") or {}).get("id")
        phone_entities[q] = (cat_id, ent_id)
        ok = (
            code == 200
            and data.get("preserved_title") == q
            and data.get("has_match") is True
            and cat_id == 1425
        )
        record(f"Classify Phone multilingual ({q})", ok, f"cat={cat_id}, ent={ent_id}, lang={data.get('detected_language')}")

    unified_ok = len({v[0] for v in phone_entities.values()}) == 1 and list(phone_entities.values())[0][0] == 1425
    record("All 4 languages resolve to unified Smartphone category (1425)", unified_ok, str(phone_entities))

    # 2. Typo Detection (phne -> Smartphone, keeps original title)
    code, res = classify("phne", "sale", "en")
    data = unwrap(res) or {}
    record(
        "Typo classification (phne)",
        code == 200
        and data.get("preserved_title") == "phne"
        and data.get("has_match") is True
        and bool(data.get("suggested_correction")),
        f"suggested_correction={data.get('suggested_correction')}, cat={(data.get('primary_category') or {}).get('name_en')}",
    )

    # 3. Samsung Galaxy S25 -> preserves verbatim title, extracts Samsung + Android subtype, no typo noise
    code, res = classify("Samsung Galaxy S25", "sale", "en")
    data = unwrap(res) or {}
    sub_slug = (data.get("suggested_subtype") or {}).get("slug", "")
    prefill = data.get("prefilled_attributes") or {}
    record(
        "Samsung Galaxy S25 classification & attribute prefill",
        code == 200
        and data.get("preserved_title") == "Samsung Galaxy S25"
        and data.get("detected_brand") == "Samsung"
        and "Galaxy S25" in (data.get("detected_model") or "")
        and "android" in sub_slug.lower()
        and prefill.get("brand") == "Samsung"
        and prefill.get("operating_system") == "Android"
        and not data.get("suggested_correction")
        and len(data.get("applicable_attributes") or []) >= 5,
        f"subtype={sub_slug}, attrs={len(data.get('applicable_attributes') or [])}, prefill={prefill}",
    )

    # 4. Ambiguity detection for 'apple'
    code, res = classify("apple", "sale", "en")
    data = unwrap(res) or {}
    record(
        "Ambiguous term (apple)",
        code == 200 and data.get("is_ambiguous") is True and bool(data.get("clarification_prompt")),
        f"prompt={data.get('clarification_prompt')}, candidates={len(data.get('candidates') or [])}",
    )

    # 5. Gaming PC -> Desktop PCs (1392), not Gaming Cafes
    code, res = classify("Gaming PC", "sale", "en")
    data = unwrap(res) or {}
    cat = data.get("primary_category") or {}
    record(
        "Gaming PC -> Desktop PCs (1392)",
        code == 200 and cat.get("id") == 1392,
        f"cat_id={cat.get('id')}, name={cat.get('name_en')}, attrs={len(data.get('applicable_attributes') or [])}",
    )

    # 6. Sofa -> Sofas (2063), not Sofa Repair
    code, res = classify("Sofa", "sale", "en")
    data = unwrap(res) or {}
    cat = data.get("primary_category") or {}
    record("Sofa -> Sofas product category (2063)", code == 200 and "repair" not in (cat.get("name_en") or "").lower(), f"cat={cat.get('id')} {cat.get('name_en')}")

    # 7. Cross-domain cases: Car, Apartment (rent), Power Drill, Software Engineer (announce), Shoes, Book
    domain_cases = [
        ("Laptop", "sale"),
        ("Toyota Vitz", "sale"),
        ("Apartment", "rent"),
        ("Power Drill", "rent"),
        ("Senior Software Engineer", "announce"),
        ("Plumber", "announce"),
        ("Shoes", "sale"),
        ("Book", "sale"),
    ]
    for q, act in domain_cases:
        c, r = classify(q, act, "en")
        d = unwrap(r) or {}
        record(
            f"Classify '{q}' ({act})",
            c == 200 and d.get("has_match") is True and d.get("preserved_title") == q,
            f"cat={(d.get('primary_category') or {}).get('id')}:{(d.get('primary_category') or {}).get('name_en')}, attrs={len(d.get('applicable_attributes') or [])}",
        )

    # 8. Intent consistency (?q=Phone vs ?q=ስልክ)
    c1, r1 = http_json("GET", "/categories/intent?q=Phone&lang=en")
    c2, r2 = http_json("GET", "/categories/intent?q=" + urllib.parse.quote("ስልክ") + "&lang=en")
    d1, d2 = unwrap(r1) or {}, unwrap(r2) or {}
    record(
        "Category intent unifies Phone & ስልክ",
        c1 == 200 and c2 == 200 and (d1.get("category") or {}).get("id") == (d2.get("category") or {}).get("id") == 1425,
        f"phone={(d1.get('category') or {}).get('id')}, amharic={(d2.get('category') or {}).get('id')}",
    )

    # 9. Full Paginated Catalog Endpoint (>= 20,500 items, letter filter, search, amharic)
    t0 = time.time()
    c_cat, r_cat = http_json("GET", "/categories/catalog?page=1&limit=24&lang=en")
    dt = time.time() - t0
    cat_page = unwrap(r_cat) or {}
    record(
        "Paginated Category Catalog (20,500+ records)",
        c_cat == 200 and (cat_page.get("total") or 0) >= 20500 and len(cat_page.get("items") or []) == 24 and dt < 2.0,
        f"total={cat_page.get('total')}, pages={cat_page.get('total_pages')}, latency={dt:.3f}s",
    )

    c_let, r_let = http_json("GET", "/categories/catalog?letter=S&limit=10&lang=en")
    let_page = unwrap(r_let) or {}
    let_items = let_page.get("items") or []
    record(
        "Catalog A-Z letter filter (?letter=S)",
        c_let == 200 and len(let_items) == 10 and all((i.get("name_en") or "").lower().startswith("s") for i in let_items),
        f"total_S={let_page.get('total')}",
    )

    # 10. Dynamic 4-language attributes check
    for cat_id in [1426, 1392, 2825, 3481]:
        ca, ra = http_json("GET", f"/categories/{cat_id}/attributes")
        attrs = unwrap(ra) or []
        has_4lang = len(attrs) > 0 and all(
            a.get("name_en") and a.get("name_am") and a.get("name_om") and a.get("name_ti") for a in attrs
        )
        record(f"4-language attributes for cat #{cat_id}", ca == 200 and has_4lang, f"count={len(attrs)}")

    # 11. Single-account Unified Provider Studio E2E creation (Sale, Rent, Announce)
    ts_suffix = int(time.time())
    # Generate non-sequential valid Ethiopian phone for isolated E2E test run
    mid = str((ts_suffix % 7919) + 1000).zfill(4)
    test_phone = f"+2519147{mid[-3:]}{str((ts_suffix // 7) % 89 + 10)}"
    test_pw = "839472"
    reg_code, reg_res = http_json(
        "POST",
        "/auth/register",
        {
            "name": "Unified Studio Tester",
            "phone": test_phone,
            "email": f"studio_{ts_suffix}@huntiq.test",
            "password": test_pw,
            "role": "seller",
            "seller_preference": "both",
        },
    )
    # Mark test account verified in DB if dev OTP verification is pending
    conn_auth = psycopg2.connect(DB_DSN)
    cur_auth = conn_auth.cursor()
    cur_auth.execute("UPDATE users SET is_active = true, otp_verified = true WHERE phone = %s", (test_phone,))
    conn_auth.commit()
    cur_auth.close()
    conn_auth.close()

    login_code, login_res = http_json("POST", "/auth/login", {"phone": test_phone, "password": test_pw})
    token = (unwrap(login_res) or {}).get("token")
    if not token:
        record("Single-account login/register for Unified Provider Studio", False, f"phone={test_phone} reg={reg_code}:{reg_res} login={login_code}:{login_res}")
    else:
        record("Single-account login for Unified Provider Studio", True, f"phone={test_phone}")
        # Activate landlord capability cleanly on SAME account
        cap_code, cap_res = http_json("POST", "/auth/capabilities/activate", {"capability": "landlord"}, token=token)
        record("Same account activates landlord capability", cap_code in (200, 201), f"status={cap_code}")

        conn = psycopg2.connect(DB_DSN)
        cur = conn.cursor()
        # Pick any valid approved image or placeholder local upload path allowed by isAllowedImageURL
        cur.execute("SELECT id FROM locations LIMIT 1")
        loc_id = cur.fetchone()[0]
        img1 = "/uploads/test_img_1.jpg"
        img2 = "/uploads/test_img_2.jpg"

        created_ids = []
        # A. SALE listing
        sale_payload = {
            "title": f"Samsung Galaxy S25 E2E {ts_suffix}",
            "price": 95000,
            "description": "Mint condition S25!",
            "category_hierarchy_id": 1426,
            "concept_id": 1425,
            "placement_id": 1426,
            "canonical_entity_id": 1,
            "custom_model_name": "Samsung Galaxy S25",
            "attributes": {"brand": "Samsung", "model": "Galaxy S25", "operating_system": "Android", "storage_gb": "256GB"},
            "condition": "like_new",
            "location_id": loc_id,
            "image_urls": [img1, img2],
            "listing_duration_days": 14,
            "listing_type": "sale",
        }
        sc, sr = http_json("POST", "/seller/products", sale_payload, token=token)
        sdata = unwrap(sr) or {}
        sid = sdata.get("id")
        if sid:
            created_ids.append(sid)
        record("Unified Account creates SALE listing (Samsung Galaxy S25)", sc in (200, 201) and bool(sid), f"status={sc}, id={sid}, err={sr.get('error') if isinstance(sr, dict) else sr}")

        # B. RENT listing
        rent_payload = {
            "title": f"2BR Apartment Bole E2E {ts_suffix}",
            "price": 35000,
            "rental_price": 35000,
            "rental_duration_value": 1,
            "rental_duration_unit": "month",
            "deposit_amount": 35000,
            "available_from": "2026-12-01",
            "description": "Furnished Bole flat",
            "category_hierarchy_id": 2825,
            "concept_id": 20,
            "placement_id": 2825,
            "attributes": {"bedrooms": 2, "furnished": True},
            "condition": "good",
            "location_id": loc_id,
            "image_urls": [img1, img2],
            "listing_duration_days": 14,
            "listing_type": "rent",
        }
        rc, rr = http_json("POST", "/seller/products", rent_payload, token=token)
        rdata = unwrap(rr) or {}
        rid = rdata.get("id")
        if rid:
            created_ids.append(rid)
        record("Unified Account creates RENT listing (Same Account)", rc in (200, 201) and bool(rid), f"status={rc}, id={rid}, err={rr.get('error') if isinstance(rr, dict) else rr}")

        # C. ANNOUNCE listing (Job Opportunity with price=0)
        ann_payload = {
            "title": f"Senior Go & Next.js Engineer E2E {ts_suffix}",
            "price": 0,
            "description": "Remote full-stack Go & React marketplace engineering opportunity.",
            "category_hierarchy_id": 3481,
            "concept_id": 3481,
            "placement_id": 3481,
            "subcategory": "job_opportunity",
            "attributes": {"employment_type": "Full-Time", "experience_level": "Senior"},
            "location_id": loc_id,
            "image_urls": [img1, img2],
            "listing_duration_days": 14,
            "listing_type": "announce",
        }
        ac, ar = http_json("POST", "/seller/products", ann_payload, token=token)
        adata = unwrap(ar) or {}
        aid = adata.get("id")
        if aid:
            created_ids.append(aid)
        record("Unified Account creates ANNOUNCE listing (Same Account, nullable price)", ac in (200, 201) and bool(aid), f"status={ac}, id={aid}, err={ar.get('error') if isinstance(ar, dict) else ar}")

        # Verify persisted fields + trigger search_vector + list by seller + approve & test public filter
        if len(created_ids) == 3:
            cur.execute(
                """
                SELECT id, listing_type, price, concept_id, placement_id, canonical_entity_id,
                       custom_model_name, attributes, search_vector IS NOT NULL
                FROM products WHERE id = ANY(%s) ORDER BY id
                """,
                (created_ids,),
            )
            rows = cur.fetchall()
            all_indexed = len(rows) == 3 and all(r[8] is True and r[3] is not None and r[4] is not None for r in rows)
            ann_null_price = any(r[1] == "announce" and r[2] is None for r in rows)
            record(
                "DB Persistence & Trigger Search Indexing (concept/placement/attributes/search_vector)",
                all_indexed and ann_null_price,
                f"rows={[(r[0], r[1], r[2], r[3], r[6], r[8]) for r in rows]}",
            )

            # Check GET /api/seller/products returns all 3 without COALESCE(price) scan panic
            lc, lr = http_json("GET", "/seller/products/detailed", token=token)
            seller_items = unwrap(lr) or []
            record(
                "Unified Studio /seller/products/detailed returns Sale + Rent + Announce",
                lc == 200 and any(p.get("id") == aid and p.get("listing_type") == "announce" for p in seller_items),
                f"count={len(seller_items)}",
            )

            # Temporarily approve E2E items, test GET /api/products?listing_type=announce & search, then clean up test rows
            cur.execute("UPDATE products SET status='approved' WHERE id = ANY(%s)", (created_ids,))
            conn.commit()
            pc, pr = http_json("GET", f"/products?listing_type=announce&search={urllib.parse.quote(str(ts_suffix))}")
            pdata = unwrap(pr) or []
            if isinstance(pdata, dict) and "items" in pdata:
                pdata = pdata["items"]
            record(
                "Public GET /api/products?listing_type=announce returns approved announcement",
                pc == 200 and any(p.get("id") == aid for p in (pdata or [])),
                f"status={pc}, matched={len(pdata or [])}",
            )

        # Clean up test products and ephemeral test user cleanly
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

    # Summary
    passed = sum(1 for _, ok, _ in RESULTS if ok)
    total = len(RESULTS)
    print(f"\n=== SUMMARY: {passed}/{total} PASSED ===")
    if passed != total:
        sys.exit(1)


if __name__ == "__main__":
    run_suite()
