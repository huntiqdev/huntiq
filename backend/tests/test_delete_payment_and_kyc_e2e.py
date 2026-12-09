#!/usr/bin/env python3
"""
HUNTIQ — End-to-End Verification for:
1. Admin & Seller Anytime Product Deletion + Mandatory Paid Re-Upload Gate across Normal, Gold & Premium tiers.
2. National ID (Fayda FIN) requirement on Normal->Gold and Gold->Premium upgrades.
3. Seamless National ID Carry-Over Pass when upgrading Gold->Premium.
4. Mandatory National ID + Integrated Phone OTP verification when starting fresh directly on Premium (Normal->Premium).
5. Server-side zero-client-trust security checks on checkout & legacy upgrade endpoints.
"""

import json
import os
import random
import string
import sys
import urllib.error
import urllib.parse
import urllib.request

import psycopg2

API_BASE = os.environ.get("API_BASE", "http://127.0.0.1:8091/api")
DB_DSN = os.environ.get(
    "DB_DSN",
    "postgres://postgres:gedam@127.0.0.1:5432/hulubedej_db?sslmode=disable",
)
ADMIN_EMAIL = os.environ.get("ADMIN_EMAIL", "admin@habeshamarket.com")
ADMIN_PASSWORD = os.environ.get("ADMIN_PASSWORD", "Admin123!")

passed = 0
failed = 0
cleanup_user_ids = []
cleanup_phones = []
cleanup_product_ids = []


def check(name: str, cond: bool, detail: str = ""):
    global passed, failed
    if cond:
        passed += 1
        print(f"  PASS: {name}")
    else:
        failed += 1
        print(f"  FAIL: {name}" + (f" — {detail}" if detail else ""))


def api(method: str, path: str, body=None, token: str = None):
    url = f"{API_BASE}{path}"
    data = None if body is None else json.dumps(body).encode("utf-8")
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            raw = resp.read().decode("utf-8")
            return resp.status, (json.loads(raw) if raw else {})
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8")
        try:
            parsed = json.loads(raw) if raw else {}
        except Exception:
            parsed = {"raw": raw}
        return e.code, parsed


def register_verified_user(prefix: str, fin_seed: str = None):
    rand_suffix = "".join(random.choices(string.digits, k=7))
    local_phone = f"091{rand_suffix}"
    canon_phone = f"+25191{rand_suffix}"
    cleanup_phones.extend([local_phone, canon_phone])

    password = "948271"
    st, reg = api(
        "POST",
        "/seller/register",
        {
            "name": f"{prefix} Tester",
            "phone": local_phone,
            "password": password,
            "email": f"{prefix.lower()}_{rand_suffix}@test.local",
        },
    )
    if st not in (200, 201):
        raise RuntimeError(f"register failed {st}: {reg}")

    st_otp, otp_res = api("GET", f"/dev/otp?phone={urllib.parse.quote(canon_phone)}")
    if st_otp != 200:
        st_otp, otp_res = api("GET", f"/dev/otp?phone={urllib.parse.quote(local_phone)}")
    code = (otp_res.get("data") or {}).get("otp") or (otp_res.get("data") or {}).get("code") or otp_res.get("otp") or otp_res.get("code")
    if not code:
        raise RuntimeError(f"missing dev otp for {local_phone}: {otp_res}")

    st_v, v_res = api(
        "POST",
        "/auth/otp/verify",
        {"phone": local_phone, "code": code, "purpose": "register", "user_type": "seller"},
    )
    if st_v != 200:
        raise RuntimeError(f"otp verify failed {st_v}: {v_res}")

    st_l, login_res = api("POST", "/seller/login", {"phone": local_phone, "password": password})
    if st_l != 200:
        raise RuntimeError(f"login failed {st_l}: {login_res}")
    d = login_res.get("data", login_res)
    token = d["token"]
    u_obj = d.get("user") or d.get("seller")
    if not u_obj:
        _, me_res = api("GET", "/auth/me", token=token)
        u_obj = me_res.get("data", me_res)
    user_id = u_obj["id"]
    cleanup_user_ids.append(user_id)
    return user_id, token, canon_phone


def create_listing(token: str, loc_id: int, cat_id: int, title: str):
    return api(
        "POST",
        "/seller/products",
        {
            "title": title,
            "price": 1500,
            "description": "Precision Drill Set!",
            "listing_type": "sale",
            "condition": "good",
            "location_id": loc_id,
            "location_hierarchy_id": loc_id,
            "category_hierarchy_id": cat_id,
            "category_id": cat_id,
            "listing_duration_days": 30,
            "image_urls": [
                "https://picsum.photos/seed/huntiq1/400/300",
                "https://picsum.photos/seed/huntiq2/400/300",
            ],
        },
        token=token,
    )


def pay_reupload_credit(token: str, phone: str):
    st, chk = api(
        "POST",
        "/payments/checkout",
        {"order_type": "reupload_fee", "provider": "demo_mock", "payer_phone": phone},
        token=token,
    )
    assert st == 200, f"reupload checkout failed: {st} {chk}"
    order_id = chk["data"]["order_id"]
    st2, sim = api(
        "POST",
        "/payments/demo/simulate",
        {"order_id": order_id, "action": "success"},
        token=token,
    )
    assert st2 == 200 and sim["data"]["status"] == "SUCCESSFUL", f"sim failed: {st2} {sim}"
    return order_id


def admin_login(conn):
    st, res = api("POST", "/admin/login", {"email": ADMIN_EMAIL, "password": ADMIN_PASSWORD})
    if st == 200 and (res.get("data") or {}).get("token"):
        return res["data"]["token"]
    if st == 200 and (res.get("data") or {}).get("requires_otp"):
        with conn.cursor() as cur:
            cur.execute("SELECT phone FROM users WHERE email = %s LIMIT 1", (ADMIN_EMAIL,))
            row = cur.fetchone()
            admin_phone = row[0] if row else ""
        st_otp, otp_res = api("GET", f"/dev/otp?phone={urllib.parse.quote(admin_phone)}")
        code = (otp_res.get("data") or {}).get("otp") or (otp_res.get("data") or {}).get("code")
        st2, vres = api("POST", "/admin/login/verify", {"email": ADMIN_EMAIL, "code": code})
        if st2 == 200 and (vres.get("data") or {}).get("token"):
            return vres["data"]["token"]
    raise RuntimeError(f"Admin login failed: {st} {res}")


def main():
    conn = psycopg2.connect(DB_DSN)
    conn.autocommit = True
    try:
        with conn.cursor() as cur:
            cur.execute("SELECT id FROM categories WHERE is_active = true ORDER BY id LIMIT 1")
            cat_id = cur.fetchone()[0]
            cur.execute("SELECT id FROM locations ORDER BY id LIMIT 1")
            loc_id = cur.fetchone()[0]

        admin_token = admin_login(conn)
        print("\n=== TEST 1: Normal -> Approved -> Seller Anytime Delete -> Blocked Re-Upload -> Pay Unlock ===")
        uid1, tok1, phone1 = register_verified_user("DeleteGateNormal")

        st, created1 = create_listing(tok1, loc_id, cat_id, "Bosch Rotary Hammer Pro")
        check("Normal seller initial upload succeeds (201)", st == 201, f"{st} {created1}")
        pid1 = created1["data"]["id"]
        cleanup_product_ids.append(pid1)

        # Admin approves listing so it is live 'approved'
        st_rev, rev = api("PUT", f"/admin/products/{pid1}/review", {"status": "approved", "notes": "Approved for E2E"}, token=admin_token)
        check("Admin approves listing", st_rev == 200, f"{st_rev} {rev}")

        # Seller deletes EVEN WHILE APPROVED (anytime deletion across statuses)
        st_del, del_res = api("DELETE", f"/seller/products/{pid1}", token=tok1)
        check("Normal seller deletes LIVE approved product anytime (200)", st_del == 200, f"{st_del} {del_res}")

        # Check upload eligibility shows locked
        st_el, el_res = api("GET", "/seller/upload-eligibility", token=tok1)
        el = el_res.get("data", {})
        check("Upload eligibility locked after delete", st_el == 200 and el.get("can_upload") is False and el.get("payment_required") is True, str(el_res))

        # Re-upload attempt without payment MUST fail with 402 REUPLOAD_PAYMENT_REQUIRED
        st_blk, blk = create_listing(tok1, loc_id, cat_id, "Replacement Hammer Free Bypass")
        check("Normal seller re-upload blocked without payment (402)", st_blk == 402 and blk.get("code") == "REUPLOAD_PAYMENT_REQUIRED", f"{st_blk} {blk}")

        # Pay reupload fee -> credit becomes 1
        pay_reupload_credit(tok1, phone1)
        st_el2, el2_res = api("GET", "/seller/upload-eligibility", token=tok1)
        el2 = el2_res.get("data", {})
        check("Upload pass unlocked after payment (paid_upload_credits == 1)", el2.get("can_upload") is True and el2.get("paid_upload_credits") == 1, str(el2_res))

        # Now upload succeeds (201) and credit returns to 0
        st2, created2 = create_listing(tok1, loc_id, cat_id, "Bosch Rotary Hammer Paid Reupload")
        check("Paid re-upload succeeds (201)", st2 == 201, f"{st2} {created2}")
        pid2 = created2["data"]["id"]
        cleanup_product_ids.append(pid2)

        # Another upload without paying again MUST still fail because deleted_listings_count > 0 & credit consumed
        st_blk2, blk2 = create_listing(tok1, loc_id, cat_id, "Third Upload Free Attempt")
        check("Next upload without paying again blocked (402)", st_blk2 == 402 and blk2.get("code") == "REUPLOAD_PAYMENT_REQUIRED", f"{st_blk2} {blk2}")

        print("\n=== TEST 2: Admin Delete Anytime + Gold/Premium Same Payment Gate & National ID Upgrade Flow ===")
        # Verify National ID on User 1 -> upgrade Normal -> Gold -> upgrade Gold -> Premium (carry-over pass!)
        st_gold_fail, gf = api("POST", "/payments/checkout", {"order_type": "tier_upgrade", "target_tier": "gold", "provider": "demo_mock", "payer_phone": phone1}, token=tok1)
        check("Normal -> Gold blocked without National ID (NATIONAL_ID_REQUIRED)", st_gold_fail == 400 and gf.get("code") == "NATIONAL_ID_REQUIRED", f"{st_gold_fail} {gf}")

        fin1 = "91" + "".join(random.choices(string.digits, k=10))
        st_nid, nid = api("POST", "/identity/verify", {"fin": fin1, "full_legal_name": "Abebe Bikila", "phone": phone1, "consent_given": True}, token=tok1)
        check("Normal user verifies National ID (Fayda FIN)", st_nid == 200 and nid["data"]["verification"]["status"] == "verified", f"{st_nid} {nid}")

        st_gc, gc = api("POST", "/payments/checkout", {"order_type": "tier_upgrade", "target_tier": "gold", "provider": "demo_mock", "payer_phone": phone1}, token=tok1)
        check("Normal -> Gold checkout succeeds after National ID", st_gc == 200, f"{st_gc} {gc}")
        api("POST", "/payments/demo/simulate", {"order_id": gc["data"]["order_id"], "action": "success"}, token=tok1)

        # Verify User 1 (now Gold, still having reupload lock!) CANNOT upload without paying on Gold either!
        st_blk_gold, bg = create_listing(tok1, loc_id, cat_id, "Gold Tier Bypass Attempt")
        check("Gold seller still blocked from free re-upload after deletion (402)", st_blk_gold == 402 and bg.get("code") == "REUPLOAD_PAYMENT_REQUIRED", f"{st_blk_gold} {bg}")

        # Now check Gold -> Premium upgrade requirements (MUST carry over National ID pass cleanly, zero phone OTP required!)
        st_req_gp, gp = api("GET", "/payments/upgrade-requirements?target_tier=premium&track=seller", token=tok1)
        gp_data = gp.get("data", {})
        check(
            "Gold -> Premium carries over former National ID pass cleanly",
            st_req_gp == 200
            and gp_data.get("can_carry_over_national_id") is True
            and gp_data.get("requires_integrated_phone") is False
            and gp_data.get("is_eligible_to_checkout") is True,
            str(gp_data),
        )

        st_pc, pc = api("POST", "/payments/checkout", {"order_type": "tier_upgrade", "target_tier": "premium", "provider": "demo_mock", "payer_phone": phone1}, token=tok1)
        check("Gold -> Premium checkout succeeds with carried-over National ID", st_pc == 200, f"{st_pc} {pc}")
        api("POST", "/payments/demo/simulate", {"order_id": pc["data"]["order_id"], "action": "success"}, token=tok1)

        # Now User 1 is PREMIUM! Check upload gate & Admin Delete Anytime:
        pay_reupload_credit(tok1, phone1)
        st_prem_up, prem_up = create_listing(tok1, loc_id, cat_id, "Premium Grinder Admin Delete Target")
        check("Premium user paid upload succeeds (201)", st_prem_up == 201, f"{st_prem_up} {prem_up}")
        pid_prem = prem_up["data"]["id"]
        cleanup_product_ids.append(pid_prem)

        # Admin deletes from Admin Products (/api/admin/products/:id)
        st_adm_del, adm_del = api("DELETE", f"/admin/products/{pid_prem}", token=admin_token)
        check("Admin deletes Premium user's product anytime (200)", st_adm_del == 200, f"{st_adm_del} {adm_del}")

        # Premium seller cannot re-upload without paying again
        st_blk_prem, bp = create_listing(tok1, loc_id, cat_id, "Premium Bypass After Admin Delete")
        check("Premium seller blocked from free re-upload after Admin delete (402)", st_blk_prem == 402 and bp.get("code") == "REUPLOAD_PAYMENT_REQUIRED", f"{st_blk_prem} {bp}")

        print("\n=== TEST 3: Fresh/Direct Normal -> Premium Asks National ID + Integrated Phone Number ===")
        uid2, tok2, phone2 = register_verified_user("DirectPremium")

        # Direct Premium blocked without National ID (even with client spoofing otp_verified: true!)
        st_dp1, dp1 = api("POST", "/payments/checkout", {"order_type": "tier_upgrade", "target_tier": "premium", "provider": "demo_mock", "payer_phone": phone2, "otp_verified": True}, token=tok2)
        check("Direct Normal -> Premium blocked without National ID", st_dp1 == 400 and dp1.get("code") == "NATIONAL_ID_REQUIRED", f"{st_dp1} {dp1}")

        fin2 = "82" + "".join(random.choices(string.digits, k=10))
        api("POST", "/identity/verify", {"fin": fin2, "full_legal_name": "Dawit Bekele", "phone": phone2, "consent_given": True}, token=tok2)

        # After National ID, direct Normal -> Premium MUST still require Integrated Phone verification (no client spoof bypass!)
        st_req_np, np_req = api("GET", "/payments/upgrade-requirements?target_tier=premium&track=seller", token=tok2)
        np_data = np_req.get("data", {})
        check(
            "Direct Normal -> Premium requires integrated phone OTP after National ID",
            st_req_np == 200
            and np_data.get("has_verified_national_id") is True
            and np_data.get("can_carry_over_national_id") is False
            and np_data.get("requires_integrated_phone") is True
            and np_data.get("is_eligible_to_checkout") is False,
            str(np_data),
        )

        st_dp2, dp2 = api("POST", "/payments/checkout", {"order_type": "tier_upgrade", "target_tier": "premium", "provider": "demo_mock", "payer_phone": phone2, "otp_verified": True}, token=tok2)
        check("Direct Normal -> Premium rejects spoofed otp_verified without real OTP proof (INTEGRATED_PHONE_VERIFICATION_REQUIRED)", st_dp2 == 400 and dp2.get("code") == "INTEGRATED_PHONE_VERIFICATION_REQUIRED", f"{st_dp2} {dp2}")

        # Verify legacy seller upgrade endpoint also rejects without integrated phone verification
        st_leg, leg = api("POST", "/seller/upgrade-tier", {"requested_tier": "premium", "payment_method": "telebirr", "payer_phone": phone2, "reference": "REF-1", "amount": 2000}, token=tok2)
        check("Legacy /seller/upgrade-tier enforces same integrated phone KYC (400)", st_leg == 400 and leg.get("code") == "INTEGRATED_PHONE_VERIFICATION_REQUIRED", f"{st_leg} {leg}")

        # Send & Verify Integrated Phone OTP
        st_os, os_res = api("POST", "/membership/otp/send", {"phone": phone2, "target_tier": "premium"}, token=tok2)
        check("Send integrated phone OTP succeeds", st_os == 200, f"{st_os} {os_res}")
        st_peek, peek = api("GET", f"/dev/otp?phone={urllib.parse.quote(phone2)}")
        otp_code2 = (peek.get("data") or {}).get("otp") or (peek.get("data") or {}).get("code")
        st_ov, ov_res = api("POST", "/membership/otp/verify", {"phone": phone2, "code": otp_code2}, token=tok2)
        check("Verify integrated phone OTP succeeds", st_ov == 200 and (ov_res.get("data") or {}).get("verified") is True, f"{st_ov} {ov_res}")

        # Now direct Normal -> Premium checkout MUST succeed!
        st_dp3, dp3 = api("POST", "/payments/checkout", {"order_type": "tier_upgrade", "target_tier": "premium", "provider": "demo_mock", "payer_phone": phone2}, token=tok2)
        check("Direct Normal -> Premium checkout succeeds once National ID + Integrated Phone verified", st_dp3 == 200, f"{st_dp3} {dp3}")
        api("POST", "/payments/demo/simulate", {"order_id": dp3["data"]["order_id"], "action": "success"}, token=tok2)

        with conn.cursor() as cur:
            cur.execute("SELECT tier::text, deleted_listings_count FROM users WHERE id = %s", (uid1,))
            row1 = cur.fetchone()
            cur.execute("SELECT tier::text, integrated_phone_verified FROM users WHERE id = %s", (uid2,))
            row2 = cur.fetchone()
        check("DB verifies User 1 is premium with deleted_listings_count >= 2", row1 == ("premium", 2), str(row1))
        check("DB verifies User 2 is premium with integrated_phone_verified == true", row2 == ("premium", True), str(row2))

    finally:
        with conn.cursor() as cur:
            if cleanup_product_ids:
                cur.execute("DELETE FROM products WHERE id = ANY(%s)", (cleanup_product_ids,))
            if cleanup_user_ids:
                cur.execute("DELETE FROM audit_logs WHERE actor_user_id = ANY(%s) OR target_user_id = ANY(%s)", (cleanup_user_ids, cleanup_user_ids))
                cur.execute("DELETE FROM verification_sessions WHERE user_id = ANY(%s)", (cleanup_user_ids,))
                cur.execute("DELETE FROM identity_verifications WHERE user_id = ANY(%s)", (cleanup_user_ids,))
                cur.execute("DELETE FROM payment_orders WHERE user_id = ANY(%s)", (cleanup_user_ids,))
                cur.execute("DELETE FROM transactions WHERE user_id = ANY(%s)", (cleanup_user_ids,))
                cur.execute("DELETE FROM notifications WHERE user_id = ANY(%s)", (cleanup_user_ids,))
                cur.execute("DELETE FROM user_capabilities WHERE user_id = ANY(%s)", (cleanup_user_ids,))
                cur.execute("DELETE FROM users WHERE id = ANY(%s)", (cleanup_user_ids,))
            if cleanup_phones:
                cur.execute("DELETE FROM otp_codes WHERE phone = ANY(%s)", (cleanup_phones,))
        conn.close()

    print(f"\nSUMMARY: {passed} passed, {failed} failed")
    sys.exit(0 if failed == 0 else 1)


if __name__ == "__main__":
    main()
