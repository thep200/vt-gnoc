#!/usr/bin/env python3
"""End-to-end check of the dev stack started with dev.sh. Standard library only.

It signs in the fictional LDAP people, gives bui.minh the sr_admin role, creates
its own service types and leaves its requests in the dev database.
"""

import base64, concurrent.futures, hashlib, hmac, json, os, struct, subprocess, sys, time, urllib.error, urllib.request, uuid

HERE = os.path.dirname(os.path.abspath(__file__))
AUTH, SR = "http://127.0.0.1:4001/api/v1", "http://127.0.0.1:4101/api/v1"
RUN = uuid.uuid4().hex[:6].upper()
checks = 0


def call(method, url, token=None, body=None, headers=None):
    req = urllib.request.Request(url, method=method, data=None if body is None else json.dumps(body).encode())
    req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    try:
        with urllib.request.urlopen(req, timeout=60) as res:
            return res.status, json.load(res)
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")


def psql(database, sql):
    cmd = ["docker", "compose", "exec", "-T", "postgres", "psql", "-U", "postgres", "-d", database, "-tAc", sql]
    return subprocess.run(cmd, cwd=HERE, check=True, capture_output=True, text=True).stdout.strip()


def expect(what, got, want):
    global checks
    checks += 1
    if got != want:
        sys.exit(f"FAIL {what}: got {got!r}, want {want!r}")
    print("ok  ", what)


def totp(secret):
    key = base64.b32decode(secret + "=" * (-len(secret) % 8))
    digest = hmac.new(key, struct.pack(">Q", int(time.time()) // 30), hashlib.sha1).digest()
    at = digest[-1] & 15
    return "%06d" % ((struct.unpack(">I", digest[at : at + 4])[0] & 0x7FFFFFFF) % 1_000_000)


def login(username):
    for _ in range(3):
        code, res = call("POST", AUTH + "/auth/login", body={"username": username, "password": "ldap-pass-123"})
        if code != 200:
            sys.exit(f"login {username}: {res}")
        grant = res["data"]
        path = "activate" if grant.get("mfa_required_activate") else "verify"
        secret = psql("auth_svc", f"select secret from user_mfas m join users u on u.id = m.user_id where username = '{username}'")
        code, res = call("POST", f"{AUTH}/mfa/{path}", grant["mfa_challenge_token"], {"code": totp(secret)})
        if code == 200 and find(res, "access_token"):
            return find(res, "access_token")
        if path == "activate" and code == 200:
            continue  # activated, but no token: sign in again
        time.sleep(30 - time.time() % 30 + 1)  # each code works once
    sys.exit(f"login {username}: {res}")


def find(node, key):
    if isinstance(node, dict):
        if key in node:
            return node[key]
        return next((v for v in (find(x, key) for x in node.values()) if v), None)
    return None


class User:
    def __init__(self, username):
        self.token = login(username)
        self.id = self.get("/me")["user_id"]

    def raw(self, method, path, body=None, **headers):
        return call(method, SR + path, self.token, body, {k.replace("_", "-"): v for k, v in headers.items()})

    def ok(self, method, path, body=None):
        code, res = self.raw(method, path, body)
        if code != 200:
            sys.exit(f"FAIL {method} {path}: {code} {res}")
        return res["data"]

    def get(self, path):
        return self.ok("GET", path)

    def post(self, path, body=None):
        return self.ok("POST", path, body)

    def code(self, method, path, body=None):
        return self.raw(method, path, body)[0]


psql("auth_svc", "insert into user_roles select id, 'sr_admin' from users where username = 'bui.minh' on conflict do nothing")
with concurrent.futures.ThreadPoolExecutor() as pool:  # a used TOTP code costs up to 30 s, so wait for everyone at once
    people = pool.map(User, ("bui.minh", "le.cuong", "tran.binh", "nguyen.an", "vu.khanh", "pham.dung"))
minh, cuong, binh, an, khanh, dung = people
for person in (cuong, binh):  # an interrupted run may have left a delegation in force
    for item in person.get("/delegations")["given"]:
        if item["status"] in ("active", "upcoming"):
            person.post(f"/delegations/{item['id']}/revoke")


def together(*calls):
    with concurrent.futures.ThreadPoolExecutor() as pool:
        return sorted(f.result() for f in [pool.submit(c) for c in calls])

# --- people and organisation
expect("admin flag", (minh.get("/me")["is_admin"], an.get("/me")["is_admin"]), (True, False))
sync = minh.post("/admin/org/sync")
expect("org sync", (sync["units"] >= 4, sync["employees"] >= 6), (True, True))
expect("org sync is for admins", an.code("POST", "/admin/org/sync"), 403)
units = {u["id"]: u for u in an.get("/org-units")}
ops, bu, center = (units[u.get("/me")["unit"]["id"]] for u in (dung, an, cuong))
expect("units", len(units), sync["units"])
expect("heads come from LDAP", (bu["head"]["username"], bu["head_source"]), ("tran.binh", "ldap"))
expect("search ignores accents", [p["username"] for p in an.get("/employees?q=cuong")], ["le.cuong"])
people = [p["username"] for p in an.get(f"/employees?q=khanh&unit_id={ops['id']}")]
expect("search inside a unit", ("vu.khanh" in people, an.get(f"/employees?q=le.cuong&unit_id={ops['id']}")), (True, []))
expect("roles", "sr_admin" in [r["id"] for r in an.get("/roles")], True)
path = f"/admin/org-units/{bu['id']}/head"
expect("manual head", minh.ok("PUT", path, {"user_id": an.id})["head_source"], "manual")
expect("back to the LDAP head", minh.ok("PUT", path, {"user_id": None})["head"]["username"], "tran.binh")

# --- catalogue
category = minh.post("/admin/categories", {"code": "E2E" + RUN, "name": "Kiểm thử " + RUN})
expect("categories", category in minh.get("/admin/categories"), True)
expect("categories are for managers", an.code("GET", "/admin/categories"), 403)
new = {"code": "VM-" + RUN, "name": "Cấp máy ảo " + RUN, "description": "", "category_id": category["id"], "owner_unit_id": ops["id"]}
st = dung.post("/admin/service-types", new)  # the head of the owning unit may
expect("duplicate code", dung.code("POST", "/admin/service-types", new), 400)
expect("only for one's own unit", binh.code("POST", "/admin/service-types", {**new, "code": "X-" + RUN}), 403)
fields = [
    {"key": "qty", "label": "Số lượng", "type": "number", "required": True},
    {"key": "size", "label": "Cấu hình", "type": "select", "required": False, "options": ["S", "L"]},
]
form = dung.ok("PUT", f"/admin/service-types/{st['id']}/form", {"fields": fields})
expect("form version", (form["form"]["version_no"], len(form["form"]["fields"])), (2, 2))
flow = {"scope_unit_id": None, "steps": [
    {"name": "Trưởng đơn vị", "mode": "ANY", "condition": None, "rules": [{"type": "SUPERIOR", "level_offset": 0}]},
    {"name": "Giám đốc trung tâm", "mode": "ANY", "condition": {"field": "qty", "op": "gt", "value": 10},
     "rules": [{"type": "SUPERIOR_AT_TYPE", "unit_type": "CENTER"}]},
]}
expect("workflow version", dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", flow)["version_no"], 2)
override = {"scope_unit_id": center["id"], "steps": flow["steps"][:1]}
dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", override)
expect("override listed", len(dung.get(f"/admin/service-types/{st['id']}/workflows")["workflows"]), 2)
dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", {**override, "steps": []})
expect("override removed", len(dung.get(f"/admin/service-types/{st['id']}/workflows")["workflows"]), 1)
named = {"scope_unit_id": center["id"], "steps": [{"name": "Chỉ định", "mode": "ANY", "condition": None, "rules": [{"type": "USER", "user_id": cuong.id}]}]}
dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", named)
got = [w for w in dung.get(f"/admin/service-types/{st['id']}/workflows")["workflows"] if w["scope_unit"]][0]
expect("rules name the person", got["steps"][0]["rules"][0]["user_name"], "Lê Cường")
dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", {**named, "steps": []})
expect("a field in use cannot go", dung.code("PUT", f"/admin/service-types/{st['id']}/form", {"fields": []}), 400)
listed = [s for s in dung.get("/admin/service-types") if s["id"] == st["id"]][0]
expect("admin list", (listed["form_version"], listed["step_count"]), (2, 2))
expect("catalogue", st["id"] in [s["id"] for s in an.get("/catalog")], True)
expect("service type", an.get("/service-types/" + st["id"])["form"]["fields"][0]["key"], "qty")
sim = dung.post(f"/admin/service-types/{st['id']}/simulate", {"user_id": an.id, "form_data": {"qty": 11}})
expect("simulate", [[p["username"] for p in s["approvers"]] for s in sim], [["tran.binh"], ["le.cuong"]])

# --- two approvals, a return, handling, a reopening
seen = lambda user, rid: next((p["task_id"] for p in user.get("/approvals/pending") if p["request"]["id"] == rid), None)
draft = {"service_type_id": st["id"], "title": "Máy ảo " + RUN, "reason": "Dự án", "priority": "urgent", "form_data": {}}
preview = an.post("/requests/preview-approvers", {"service_type_id": st["id"], "form_data": {"qty": 1}})
expect("preview skips the conditional step", [s["skipped"] for s in preview], [False, True])
key = uuid.uuid4().hex
first, again = (an.raw("POST", "/requests", draft, Idempotency_Key=key) for _ in range(2))
expect("repeated create returns the same draft", first[1]["data"]["id"], again[1]["data"]["id"])
expect("a key belongs to one operation", an.raw("POST", "/requests", {**draft, "title": "x"}, Idempotency_Key=key)[0], 400)
rid = first[1]["data"]["id"]
expect("submit checks required fields", an.code("POST", f"/requests/{rid}/submit"), 400)
expect("a draft is private", binh.code("GET", f"/requests/{rid}"), 403)
an.ok("PATCH", f"/requests/{rid}", {**draft, "form_data": {"qty": 11, "size": "S"}})
r = an.post(f"/requests/{rid}/submit")
expect("submitted", (r["status"], r["waiting_on"]), ("pending_approval", "Trần Bình · bước 1/2"))
expect("submit twice", an.code("POST", f"/requests/{rid}/submit"), 409)
expect("strangers see nothing", khanh.code("GET", f"/requests/{rid}"), 403)
task = seen(binh, rid)
expect("only the assignee decides", an.code("POST", f"/approvals/{task}/approve", {}), 403)
expect("a return needs a reason", binh.code("POST", f"/approvals/{task}/return", {}), 400)
expect("returned", binh.post(f"/approvals/{task}/return", {"comment": "Ghi rõ dự án"})["status"], "returned")
expect("needs the requester", an.get("/me/counts")["need_my_action"] >= 1, True)
r = an.post(f"/requests/{rid}/submit")
expect("second round", (r["round"], r["steps"][0]["status"]), (2, "active"))
expect("the old task is closed", binh.code("POST", f"/approvals/{task}/approve", {}), 409)
r = binh.post(f"/approvals/{seen(binh, rid)}/approve", {"comment": "Đồng ý"})
expect("next step", (r["status"], r["waiting_on"]), ("pending_approval", "Lê Cường · bước 2/2"))
expect("approved", cuong.post(f"/approvals/{seen(cuong, rid)}/approve", {})["status"], "approved")
expect("in the queue", rid in [x["id"] for x in khanh.get("/requests?scope=queue_unclaimed&limit=100")["items"]], True)
expect("only the unit claims", binh.code("POST", f"/requests/{rid}/claim"), 403)
r = khanh.post(f"/requests/{rid}/claim")
expect("claimed", (r["status"], r["handler"]["username"], r["can"]["resolve"]), ("in_progress", "vu.khanh", True))
expect("claimed once", dung.code("POST", f"/requests/{rid}/claim"), 409)
expect("released", khanh.post(f"/requests/{rid}/release")["status"], "approved")
expect("members do not assign", khanh.code("POST", f"/requests/{rid}/assign", {"handler_id": khanh.id}), 403)
expect("handler must be in the unit", dung.code("POST", f"/requests/{rid}/assign", {"handler_id": an.id}), 400)
expect("assigned", dung.post(f"/requests/{rid}/assign", {"handler_id": khanh.id})["status"], "in_progress")
expect("mine to handle", rid in [x["id"] for x in khanh.get("/requests?scope=queue_mine&limit=100")["items"]], True)
expect("resolved", khanh.post(f"/requests/{rid}/resolve", {"note": "Xong"})["resolution"], "Xong")
expect("reopened", an.post(f"/requests/{rid}/reopen", {"note": "Thiếu RAM"})["status"], "in_progress")
khanh.post(f"/requests/{rid}/resolve", {"note": "Đã thêm"})
expect("only the requester confirms", khanh.code("POST", f"/requests/{rid}/confirm"), 403)
an.post(f"/requests/{rid}/comments", {"body": "Cảm ơn"})
r = an.post(f"/requests/{rid}/confirm")
expect("closed", (r["status"], r["comments"][0]["body"]), ("closed", "Cảm ơn"))
expect("done list", rid in [x["id"] for x in khanh.get("/requests?scope=queue_done&limit=100")["items"]], True)
expect("whole queue", rid in [x["id"] for x in dung.get("/requests?scope=queue_all&status=closed&limit=100")["items"]], True)


# --- report
year = time.strftime("%Y")
report = f"/reports/requests?from={year}-01-01&to={year}-12-31"
line = next(x for x in dung.get(report)["by_service_type"] if x["id"] == st["id"])
expect("report counts the request", (line["total"], line["approved"], line["resolved"]), (1, 1, 1))
expect("a head sees only their own units", [u["name"] for u in dung.get(report)["by_unit"]], [ops["name"]])
expect("other heads do not see it", st["id"] in [x["id"] for x in cuong.get(report)["by_service_type"]], False)
expect("the report is for heads and admins", (khanh.code("GET", report), minh.code("GET", report)), (403, 200))
expect("the report needs a period", minh.code("GET", "/reports/requests"), 400)

# --- nobody approves their own request
def submit(user, qty=1):
    d = user.post("/requests", {**draft, "form_data": {"qty": qty}})
    return user.post(f"/requests/{d['id']}/submit")


r = submit(binh)
expect("a head's own request goes up", r["steps"][0]["tasks"][0]["assignee"]["username"], "le.cuong")
expect("rejected", cuong.post(f"/approvals/{seen(cuong, r['id'])}/reject", {"comment": "Không cần"})["status"], "rejected")
r = submit(minh)
expect("the top has no approver", (r["status"], r["steps"][0]["status"]), ("pending_approval", "blocked"))
expect("listed as blocked", r["id"] in [b["request"]["id"] for b in minh.get("/admin/requests/blocked")], True)
expect("blocked list is for admins", an.code("GET", "/admin/requests/blocked"), 403)
expect("not to the requester", minh.code("POST", f"/admin/requests/{r['id']}/reassign", {"assignee_id": minh.id}), 400)
r = minh.post(f"/admin/requests/{r['id']}/reassign", {"assignee_id": dung.id})
expect("reassigned", r["steps"][0]["status"], "active")
expect("approved after reassigning", dung.post(f"/approvals/{seen(dung, r['id'])}/approve", {})["status"], "approved")
r = submit(an)
expect("cancelled", an.post(f"/requests/{r['id']}/cancel")["status"], "cancelled")
expect("gone from the approver's list", seen(binh, r["id"]), None)

# --- approvals handed over while someone is away
now = time.time()
iso = lambda offset: time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(now + offset))
away = lambda delegate, **more: {"delegate_id": delegate.id, "ends_at": iso(3600), **more}
before = submit(an)["id"]
expect("not to oneself", binh.code("POST", "/delegations", away(binh)), 400)
expect("the end must be ahead", binh.code("POST", "/delegations", away(khanh, ends_at=iso(-60))), 400)
expect("unknown delegate", binh.code("POST", "/delegations", {**away(khanh), "delegate_id": "nobody"}), 400)
later = binh.post("/delegations", away(khanh, starts_at=iso(1800)))
expect("a later delegation", (later["status"], submit(an)["steps"][0]["tasks"][0]["assignee"]["username"]), ("upcoming", "tran.binh"))
expect("no overlap", binh.code("POST", "/delegations", away(khanh)), 400)
binh.post(f"/delegations/{later['id']}/revoke")
got = together(*[lambda: binh.code("POST", "/delegations", away(khanh, reason="Nghỉ phép")) for _ in range(3)])
expect("one delegation out of three at once", got, [200, 400, 400])
given = next(d for d in binh.get("/delegations")["given"] if d["status"] == "active")
expect("listed for the delegate", given["id"] in [d["id"] for d in khanh.get("/delegations")["received"]], True)
preview = an.post("/requests/preview-approvers", {"service_type_id": st["id"], "form_data": {"qty": 1}})[0]["approvers"][0]
expect("preview names both", (preview["username"], preview["delegated_from"]["username"]), ("vu.khanh", "tran.binh"))
r = submit(an)
t = r["steps"][0]["tasks"][0]
expect("a new task goes to the delegate", (t["assignee"]["username"], t["delegated_from"]["username"]), ("vu.khanh", "tran.binh"))
expect("the history says for whom", "Vũ Khánh duyệt thay Trần Bình" in " ".join(e["comment"] for e in r["events"] if e["action"] == "delegated"), True)
pending = [p for p in khanh.get("/approvals/pending") if p["request"]["id"] == r["id"]][0]
expect("the inbox says for whom", pending["delegated_from"]["username"], "tran.binh")
expect("older tasks stay", (seen(binh, before) is not None, seen(khanh, before)), (True, None))
expect("the approver still sees the request", (binh.code("GET", "/requests/" + r["id"]), seen(binh, r["id"])), (200, None))
expect("but does not decide", binh.code("POST", f"/approvals/{pending['task_id']}/approve", {}), 403)
expect("the delegate approves", khanh.post(f"/approvals/{pending['task_id']}/approve", {})["status"], "approved")
own = cuong.post("/delegations", away(binh))
expect("never one's own request", submit(binh)["steps"][0]["tasks"][0]["assignee"]["username"], "le.cuong")
cuong.post(f"/delegations/{own['id']}/revoke")
expect("the delegate cannot revoke", khanh.code("POST", f"/delegations/{given['id']}/revoke"), 403)
expect("strangers do not see it", an.code("POST", f"/delegations/{given['id']}/revoke"), 404)
r = submit(an)
psql("service_request", f"update delegations set starts_at = now() - interval '2 h', ends_at = now() - interval '1 s' where id = '{given['id']}'")
expect("it stops by itself", submit(an)["steps"][0]["tasks"][0]["assignee"]["username"], "tran.binh")
expect("over", ([d["status"] for d in binh.get("/delegations")["given"] if d["id"] == given["id"]], binh.code("POST", f"/delegations/{given['id']}/revoke")), (["ended"], 409))
expect("a task already handed over stays", khanh.post(f"/approvals/{seen(khanh, r['id'])}/approve", {})["status"], "approved")

# --- a deadline reminds once and never decides
timed = {"scope_unit_id": None, "steps": [{**flow["steps"][0], "sla_hours": 10}]}
expect("a deadline is at least one hour", dung.code("PUT", f"/admin/service-types/{st['id']}/workflow",
    {**timed, "steps": [{**timed["steps"][0], "sla_hours": 0}]}), 400)
dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", timed)
r = submit(an)
expect("deadline set", (r["due_at"] is not None, r["overdue"], r["steps"][0]["due_at"]), (True, False, r["due_at"]))
psql("service_request", f"""update request_steps set due_at = now() - interval '1 minute', remind_at = now() - interval '2 hours'
    where request_id = '{r['id']}' and status = 'active'""")
reminders = f"select count(*) from outbox_events where message_key = '{r['id']}' and payload->>'type' = 'request.approval_reminder'"
for _ in range(75):  # the worker looks every minute
    if psql("service_request", reminders) != "0":
        break
    time.sleep(1)
expect("reminded", psql("service_request", reminders), "1")
r = an.get("/requests/" + r["id"])
expect("overdue, still with the same approver", (r["overdue"], r["status"], r["waiting_on"]), (True, "pending_approval", "Trần Bình · bước 1/1"))
r = binh.post(f"/approvals/{seen(binh, r['id'])}/approve", {})
expect("a late approval counts", (r["status"], r["overdue"]), ("approved", False))

# --- people acting at the same moment
both = [{"type": "USER", "user_id": binh.id}, {"type": "USER", "user_id": cuong.id}]
for mode, codes in (("ANY", [200, 409]), ("ALL", [200, 200])):
    step = {"name": "Hai người", "mode": mode, "condition": None, "rules": both}
    dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", {"scope_unit_id": None, "steps": [step]})
    rid2 = submit(an)["id"]
    tasks = [(u, seen(u, rid2)) for u in (binh, cuong)]
    got = together(*[lambda u=u, t=t: u.code("POST", f"/approvals/{t}/approve", {}) for u, t in tasks])
    expect(f"{mode}: two approvals at once", (got, an.get("/requests/" + rid2)["status"]), (codes, "approved"))
    got = together(*[lambda u=u: u.code("POST", f"/requests/{rid2}/claim") for u in (khanh, dung)])
    expect(f"{mode}: two claims at once", got, [200, 409])
same = uuid.uuid4().hex
got = together(*[lambda: an.raw("POST", "/requests", draft, Idempotency_Key=same)[0] for _ in range(4)])
made = psql("service_request", f"select count(*) from requests where title = '{draft['title']}' and status = 'draft'")
expect("one draft per key", (made, set(got) <= {200, 409}), ("1", True))
dung.ok("PUT", f"/admin/service-types/{st['id']}/workflow", flow)
dung.ok("PATCH", f"/admin/service-types/{st['id']}", {"fallback_user_id": khanh.id})
expect("fallback approver", submit(minh)["steps"][0]["tasks"][0]["assignee"]["username"], "vu.khanh")
dung.ok("PATCH", f"/admin/service-types/{st['id']}", {"fallback_user_id": None, "is_active": False})
expect("closed service", an.code("POST", "/requests", draft), 400)

# --- events reach Kafka and are handled once
for _ in range(20):
    if psql("service_request", "select count(*) from outbox_events where published_at is null") == "0":
        break
    time.sleep(0.5)
expect("outbox is empty", psql("service_request", "select count(*) from outbox_events where published_at is null"), "0")
missing = f"""select count(*) from outbox_events o, jsonb_array_elements_text(o.payload->'recipients') r
    where o.message_key = '{rid}' and r <> o.payload->>'actor_id' and not exists
    (select 1 from processed_events p where p.event_id = o.id and p.consumer = 'sr-notification:' || r)"""
for _ in range(20):
    if psql("service_request", missing) == "0":
        break
    time.sleep(0.5)
expect("every recipient was notified", psql("service_request", missing), "0")
print(f"\n{checks} checks passed")
