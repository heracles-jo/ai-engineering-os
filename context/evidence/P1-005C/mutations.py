"""One entry per original output line, in order. Unmarked cases are kept.
Each pair replaces exactly one occurrence. An adapted case explains the change.
"""

from typing import NamedTuple


class Case(NamedTuple):
    source: str
    test: str
    edits: tuple
    note: str = "kept"


core = "db/migrations/00001_tenant_core.sql"
local = "db/migrations/00002_local_identity.sql"
api = "db/migrations/00003_tenant_api.sql"
auth = "internal/controlplane/auth.go"
routes = "internal/controlplane/tenants.go"
identity = "internal/identity/identity.go"
policy = "internal/authz/authz.go"
service = "internal/tenant/service.go"
members = "internal/tenant/members.go"


def change(source, test, old, new, *more, note="kept"):
    return Case(source, "Test" + test, ((old, new), *more), note)


def field(source, test, path, old, new):
    return Case(source, "Test" + test, ((path, (old, new)),))


def db(name, *args, **kwargs):
    return change(core, name, *args, **kwargs)


scoped = "tenant_id = app_tenant_id() AND app_scope_is_member()"
projects = f"CREATE POLICY projects_all ON projects\n  USING ({scoped})\n  WITH CHECK ({scoped});"
audit = f"CREATE POLICY audit_log_select ON audit_log FOR SELECT\n  USING ({scoped});"
rls = [
    db("ForgedTenantScopeIsDenied", projects, projects.replace(" AND app_scope_is_member()", "")),
    db("RolesAndTablesAreHardened", "ALTER TABLE projects    ENABLE", "ALTER TABLE projects    DISABLE"),
    db("RolesAndTablesAreHardened", "audit_log   FORCE", "audit_log   NO FORCE"),
    db("AuditLogIsAppendOnly", "SELECT, INSERT ON audit_log", "SELECT, INSERT, UPDATE, DELETE ON audit_log"),
    db("ForgedTenantScopeIsDenied", " AND NOT app_tenant_has_members()", ""),
    db("NoScopeSeesNothing", audit, audit.replace(scoped, "true")),
    db("IdentityColumnsAreNotWritable", "UPDATE (display_name,", "UPDATE (subject, display_name,"),
]

spec = "api/openapi/openapi.yaml"
event = "api/events/event.schema.json"
worker = "api/protobuf/engineering/worker/v1/worker.proto"
operation = "OpenAPIOperationRules"
schemas = "OpenAPISchemasAreTypedAndCarryNoCredentials"
request = "OpenAPIRequestsCarryNoIdentity"
envelope = "EventEnvelopeSchema"
post = ("paths", "/v1/projects", "post")
types = ("components", "schemas")
create = types + ("ProjectCreate",)
# For JSON paths, None denotes an absent field.
contracts = [
    field(spec, operation, post + ("parameters",), [{"$ref": "#/components/parameters/IdempotencyKey"}], []),
    field(spec, operation, post + ("responses", "403"), {"$ref": "#/components/responses/Forbidden"}, None),
    field(spec, operation, post + ("security",), None, []),
    field(spec, schemas, types + ("ProjectList", "properties", "items", "items"), {"$ref": "#/components/schemas/Project"}, None),
    field(spec, schemas, types + ("Project", "properties", "secret"), None, {"type": "string"}),
    change(spec, "OpenAPIVersioning", '"/v1/projects":', '"/projects":'),
    field(spec, "OpenAPIErrorShape", types + ("Error", "required"), ["code", "message", "traceId"], ["code", "message"]),
    field(spec, operation, post + ("responses", "403"), {"$ref": "#/components/responses/Forbidden"},
           {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Project"}}}}),
    change(event, envelope, '    "tenantId",', ""),
    change(event, envelope, '\n  "additionalProperties": false', '\n  "additionalProperties": true'),
    field(event, envelope, ("type",), "object", "invalid"),
    field(spec, request, create + ("properties", "tenantId"), None, {"type": "string"}),
    field(spec, request, create + ("additionalProperties",), False, True),
    change(worker, "WorkerProtocolCarriesNoCommandOrSecret", "message Assignment {", "message Assignment {\n  string command = 100;"),
    change(worker, "ContractVersionMarkers", "string protocol_version = 1;", "string version = 1;"),
]

cookie = "int(time.Until(s.ExpiresAt).Seconds()),\n\t\tHttpOnly: true,\n\t\tSecure:   h.cookieSecure,\n\t\tSameSite: http.SameSiteLaxMode,"
login_unit = [
    change("internal/controlplane/router.go", "CrossOriginRequestsAreRejected", "noStore, h.sameOrigin, limitBody", "noStore, limitBody"),
    change(auth, "LoginSetsTheSessionCookie", cookie, cookie.replace("true", "false")),
    change(auth, "LoginSetsTheSessionCookie", cookie, cookie.replace("SameSiteLaxMode", "SameSiteDefaultMode")),
    change(routes, "RequestBodiesAreValidated", "dec.DisallowUnknownFields()", "", note="adapted: readJSON moved to tenants.go"),
    change(auth, "SignInFailuresMapToTheContract", '"The request could not be completed. Try again."', "err.Error()"),
    change(identity, "AcquireWaitIsBounded", "case <-wait.C:", "case <-chanNever:", ("defer wait.Stop()", "defer wait.Stop()\n var chanNever <-chan time.Time"),
           note="adapted: remove timer wakeup, virtual caller deadline exposes it without a test timeout"),
]

tenant_unit = [
    change(auth, "APIRequiresASession", "if errors.Is(err, identity.ErrUnauthenticated) {", "if errors.Is(err, identity.ErrUnauthenticated) { h.clearCookie(w)"),
    change(routes, "RolesGateProjectMutations", "if !h.allow(w, r, authz.ProjectCreate)", "if false"),
    change(routes, "RolesGateProjectMutations", "if !h.allow(w, r, authz.ProjectRead) {\n\t\treturn\n\t}\n\tafter", "if false { return }; after"),
    change(policy, "RolePolicy", "ProjectCreate: {Owner, Admin}", "ProjectCreate: {Owner, Admin, Member}"),
    change(policy, "RolePolicy", "OwnerManage:   {Owner}", "OwnerManage:   {Owner, Admin}"),
    change(policy, "Check", "p == nil || !p.Allow", "p != nil && !p.Allow"),
    change(routes, "ScopeComesFromTheSession", "return p\n}", 'if id, ok := parseID(r.Header.Get("X-Tenant-Id")); ok { p.TenantID = id }; return p\n}'),
    change(routes, "CreateProjectPassesTheMutation", "sha256.Sum256(raw)", "sha256.Sum256(raw[:0])"),
    change(routes, "CreateProjectPassesTheMutation", 'Key:      r.Header.Get("Idempotency-Key")', 'Key:      ""'),
    change(auth, "TenantErrorsMapToTheContract", 'http.StatusConflict, "idempotency_key_reused"', 'http.StatusBadRequest, "idempotency_key_reused"'),
    change(auth, "TenantErrorsMapToTheContract", 'http.StatusForbidden, "forbidden"', 'http.StatusNotFound, "forbidden"'),
    change(auth, "SwitchTenant", 'http.StatusNotFound, "not_found"', 'http.StatusForbidden, "not_found"'),
    change(routes, "SwitchTenant", "if !ok || err != nil {", "if !ok && err != nil {"),
]

new_unit = [
    change(identity, "UnknownLoginChecksDummy", "if known {", "if !known { return Session{}, ErrInvalidCredentials }; if known {", note="new"),
    change(service, "AdvisoryLockDeadline", "context.WithTimeout(ctx, limit)", "context.WithCancel(ctx)", note="new"),
    # N10-N12 follow the original N3-N9 integration cases.
    change(service, "KeyLockContext", "m, 0, authorize, fn)", "m, tenantLockWait, authorize, fn)", note="new"),
    change(service, "KeyLockContext", "m, tenantLockWait, authorize,", "m, 0, authorize,", note="new"),
    change(service, "KeyLockContext", "err = pgx.BeginFunc(ctx, db,",
           "if lockWait > 0 { var cancel context.CancelFunc; ctx, cancel = context.WithTimeout(ctx, lockWait); defer cancel(); lockWait = 0 }; err = pgx.BeginFunc(ctx, db,", note="new"),
]


def sign(test, *args, **kwargs):
    return change(identity, test, *args, **kwargs)


def confined(*args):
    return change(local, "ApplicationRoleIsConfined", *args)


valid = "WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()"
idle = "AND last_seen_at > now() - make_interval(secs => $2)"
lookup = "SELECT id, user_id, tenant_id FROM sessions\n\t\t\t " + valid
login_db = [
    sign("LoginAndLockout", " || (err == nil && locked)", ""),
    sign("SignInAttemptsAreCountedOneAtATime", "FROM local_credentials WHERE user_id = $1 FOR UPDATE", "FROM local_credentials WHERE user_id = $1"),
    sign("SessionLifecycle", lookup, lookup.replace(" AND revoked_at IS NULL", "")),
    sign("SessionLifecycle", lookup, lookup.replace(" AND expires_at > now()", "")),
    sign("SessionLifecycle", idle + "`,", "AND $2::float8 IS NOT NULL`,"),
    sign("SetupCodeConcurrentRedemption", "UPDATE setup_codes SET used_at = now()", "UPDATE setup_codes SET used_at = NULL"),
    sign("PassphraseResetRevokesSessions", "WHERE user_id = $1 AND revoked_at IS NULL`", "WHERE user_id = $1 AND false`"),
    confined("USING (revoked_at IS NULL AND (", "USING (("),
    confined("CHECK (expires_at <= created_at + interval '12 hours')", "CHECK (true)"),
    confined("INSERT (token_hash, user_id, tenant_id, expires_at) ON sessions", "INSERT ON sessions"),
    confined("USING (token_hash = app_auth_hash() OR user_id = app_user_id());", "USING (true);"),
    confined("USING (user_id = app_user_id());", "USING (true);"),
    confined("GRANT SELECT ON setup_codes", "CREATE POLICY allow_insert ON setup_codes FOR INSERT WITH CHECK (true);\nGRANT SELECT, INSERT ON setup_codes"),
    confined("sessions          FORCE", "sessions          NO FORCE"),
]


def svc(test, *args, **kwargs):
    return change(service, test, *args, **kwargs)


def member(*args):
    return change(members, "MemberManagementFollowsTheRolePolicy", *args)


def sql(*args):
    return change(api, "MutationsAreIdempotent", *args)


def switch(*args):
    return sign("SwitchTenant", *args)


mut = "MutationsAreIdempotent"
check = "if authorize != nil {\n\t\t\tif err := authorize(tx); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t}"
owner = "targetRole == authz.Owner || role == authz.Owner"
protect = "(TG_OP = 'DELETE' OR NEW.role <> 'owner')"
actor = "tenant_id = app_tenant_id() AND actor_user_id = app_user_id() AND app_scope_is_member()"
tenant_db = [
    svc("ServiceChecksTheRole", "return authz.Check(policy, role, action)", "_ = role; return nil"),
    svc("ServiceChecksTheRole", 'return "", authz.ErrForbidden', 'return authz.Owner, nil'),
    svc("ServiceChecksTheRole", check, "", ("// An expired record", check + "\n // An expired record")),
    svc(mut, "expiredSweep = 100", "expiredSweep = 0"),
    svc(mut, "if !bytes.Equal(hash,", "if false && !bytes.Equal(hash,"),
    svc("ProjectMutationLocks", "SELECT pg_advisory_xact_lock($1, hashtext($2))", "SELECT $1::int, hashtext($2)",
        note="adapted: observe the held key directly instead of scheduling eight requests"),
    svc(mut, "AND expires_at > now()`", "AND true`"),
    svc(mut, 'audit(ctx, tx, scope, "project.created", "project:"+FormatID(p.ID))', "nil"),
    svc("OrganizationThroughTheService", " AND t.status = 'active'", ""),
    svc(mut, "return Project{}, false, ErrNameTaken", "return Project{}, false, err"),
    member("if err := authz.Check(policy, actorRole, action); err != nil", "if err := authz.Check(policy, actorRole, action); false"),
    member(owner, "targetRole == authz.Owner"),
    member(owner, "role == authz.Owner"),
    change(members, "LastOwnerIsProtected", "return ErrLastOwner", "return err"),
    change(api, "LastOwnerIsProtected", protect, "TG_OP = 'DELETE'"),
    change(api, "LastOwnerIsProtected", protect, "(TG_OP = 'UPDATE' AND NEW.role <> 'owner')"),
    change(api, "TriggerSerialisesOwnerRemoval", "PERFORM pg_advisory_xact_lock(1002, hashtext(OLD.tenant_id::text));", "NULL;"),
    change(api, "FirstMemberMustBeTheOwner", "IF NEW.role <> 'owner'", "IF false"),
    change(api, "MemberManagementFollowsTheRolePolicy", "GRANT UPDATE (role) ON memberships", "GRANT UPDATE ON memberships"),
    sql("AND expires_at <= now());", ");"),
    sql("USING (" + actor + ");", "USING (" + scoped + ");"),
    sql("WITH CHECK (" + actor + ");", "WITH CHECK (" + scoped + ");"),
    sql("CHECK (expires_at <= created_at + interval '24 hours')", "CHECK (true)"),
    change(api, "RolesAndTablesAreHardened", "idempotency_keys FORCE", "idempotency_keys NO FORCE"),
    sql("GRANT SELECT, DELETE ON idempotency_keys", "CREATE POLICY allow_update ON idempotency_keys FOR UPDATE USING (true);\nGRANT SELECT, DELETE, UPDATE ON idempotency_keys"),
    switch("var member int\n\t\t\treturn tx.QueryRow", "if true { return nil }; var member int\n\t\t\treturn tx.QueryRow"),
    switch("newHash, &expiresAt)", "newHash, nil)"),
    switch("UPDATE sessions SET revoked_at = now()\n\t\t\t " + valid, "UPDATE sessions SET revoked_at = NULL\n\t\t\t " + valid),
    switch(idle + "\n\t\t\t RETURNING", "AND $2::float8 IS NOT NULL\n\t\t\t RETURNING"),
    switch("_, err := loadPrincipal(ctx, tx, oldID, old)\n\t\t\treturn err", "return nil"),
    switch("m.user_id = $2 AND t.status = 'active'`", "m.user_id = $2`"),
]

new_db = [
    sign("ResetWinsOverInFlightLogin", "AND passphrase_hash = $2`, userID, verifier", "`, userID", note="new"),
    svc("ProjectMutationLocks", " AND user_id = $2 FOR SHARE", " AND user_id = $2", note="new"),
    svc("ExpiredSweepBound", "expiredSweep = 100", "expiredSweep = 101", note="new"),
    svc("TenantListBound", "maxTenantsListed = 500", "maxTenantsListed = 501", note="new"),
    svc("ReplayStoredProject", "return json.Unmarshal(stored, &result)", "return nil", note="new"),
    change(members, "OwnersCannotRemoveEachOtherAtOnce", "pg_advisory_xact_lock($1, hashtext($2::uuid::text))", "$1::int, hashtext($2::uuid::text)", note="new"),
    change("internal/tenant/tenant.go", "EnsurePersonalTenantIsIdempotent", "SELECT id FROM tenants WHERE personal_owner_id = $1", "SELECT id FROM tenants WHERE personal_owner_id = $1 AND false", note="new"),
]

cases = {
    "P0-003": ([], rls),
    "P0-004": (contracts, []),
    "P1-005A": (login_unit, login_db),
    "P1-005B": (tenant_unit, tenant_db),
    "P1-005C": (new_unit, new_db),
}
