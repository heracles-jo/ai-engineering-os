// Package api holds the versioned contracts: the REST API (openapi), the
// worker stream (protobuf) and the event envelope (events). These tests pin
// the rules in CONTRACTS.md that a general-purpose linter does not know.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type object = map[string]any

func loadJSON(t *testing.T, path string) object {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc object
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return doc
}

// at follows keys into nested objects and fails the test if one is missing.
func at(t *testing.T, doc object, keys ...string) any {
	t.Helper()
	var cur any = doc
	for _, k := range keys {
		m, ok := cur.(object)
		if !ok || m[k] == nil {
			t.Fatalf("missing %s", strings.Join(keys, "."))
		}
		cur = m[k]
	}
	return cur
}

// resolve follows a local "#/a/b" reference, or returns node if it has none.
func resolve(t *testing.T, doc object, node any) object {
	t.Helper()
	m, ok := node.(object)
	if !ok {
		t.Fatalf("not an object: %v", node)
	}
	ref, ok := m["$ref"].(string)
	if !ok {
		return m
	}
	return at(t, doc, strings.Split(strings.TrimPrefix(ref, "#/"), "/")...).(object)
}

func walk(node any, path string, visit func(path string, m object)) {
	switch x := node.(type) {
	case object:
		visit(path, x)
		for k, child := range x {
			walk(child, path+"/"+k, visit)
		}
	case []any:
		for i, child := range x {
			walk(child, fmt.Sprintf("%s/%d", path, i), visit)
		}
	}
}

type operation struct {
	method, path string
	spec         object
}

func operations(t *testing.T, doc object) []operation {
	t.Helper()
	var ops []operation
	for path, item := range at(t, doc, "paths").(object) {
		for method, spec := range item.(object) {
			ops = append(ops, operation{method, path, spec.(object)})
		}
	}
	sort.Slice(ops, func(i, j int) bool { return ops[i].path+ops[i].method < ops[j].path+ops[j].method })
	if len(ops) == 0 {
		t.Fatal("no operations found")
	}
	return ops
}

const openAPIPath = "openapi/openapi.yaml" // JSON syntax, see CONTRACTS.md

// Operations a caller can reach without a session: the two ways to get one,
// and a Worker redeeming its one-time enrollment code (ADR-011). Nothing
// else may be anonymous.
var anonymousOperations = map[string]bool{"redeemSetupCode": true, "signIn": true, "enrollWorker": true}

// Operations on the caller's own session. They change no tenant resource, so
// the Idempotency-Key rule does not apply: a setup code works once, signing
// in twice opens two sessions, signing out twice equals once and switching
// to a tenant twice ends in that tenant.
var sessionOperations = map[string]bool{"redeemSetupCode": true, "signIn": true, "signOut": true, "switchTenant": true}

// Operations around a one-time enrollment code (ADR-011). Neither takes an
// Idempotency-Key: the response that issues a code holds the code and must
// not be stored for replay, and a code is redeemed once.
var enrollmentCodeOperations = map[string]bool{"createWorkerEnrollmentCode": true, "enrollWorker": true}

// Operations whose request body is not JSON but a file, sent as it is
// (ADR-014). The only one is the upload of a Git bundle. It takes no
// Idempotency-Key: its result depends on the bytes of the bundle alone, the
// same bundle gives the same answer, and it publishes nothing —
// publishConfig does, and that one requires the key.
var binaryUploads = map[string]bool{"uploadConfigBundle": true}

// The only schemas that may carry a credential, and only in a request: what
// the user types to sign in (ADR-010).
var credentialInputs = map[string]bool{
	"components/schemas/LocalSetup": true,
	"components/schemas/LocalLogin": true,
}

func TestOpenAPIVersioning(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	version := at(t, doc, "info", "version").(string)
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(version) {
		t.Errorf("info.version %q is not MAJOR.MINOR.PATCH", version)
	}
	for _, op := range operations(t, doc) {
		if !strings.HasPrefix(op.path, "/v1/") {
			t.Errorf("%s: path must carry the major version prefix /v1/", op.path)
		}
	}
}

// x-implemented-tags names the tags whose operations a server implements.
// The compatibility check (make contract-breaking) and the server's own
// contract test read it, so it must name real tags, and an operation must
// not be half in: all of its tags are implemented or none is.
func TestOpenAPIImplementedTags(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	declared := map[string]bool{}
	for _, tag := range at(t, doc, "tags").([]any) {
		declared[tag.(object)["name"].(string)] = true
	}
	implemented := map[string]bool{}
	for _, tag := range at(t, doc, "x-implemented-tags").([]any) {
		name, _ := tag.(string)
		if !declared[name] || implemented[name] {
			t.Errorf("x-implemented-tags: %q is not a declared tag or is listed twice", tag)
		}
		implemented[name] = true
	}
	if len(implemented) == 0 {
		t.Fatal("x-implemented-tags is empty")
	}
	covered := 0
	for _, op := range operations(t, doc) {
		tags, _ := op.spec["tags"].([]any)
		in := 0
		for _, tag := range tags {
			if name, _ := tag.(string); implemented[name] {
				in++
			}
		}
		if in != 0 && in != len(tags) {
			t.Errorf("%s %s: tags %v mix implemented and draft", op.method, op.path, tags)
		}
		if in != 0 {
			covered++
		}
	}
	if covered == 0 {
		t.Fatal("no operation carries an implemented tag")
	}
}

func TestOpenAPIOperationRules(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	if sec, _ := doc["security"].([]any); len(sec) == 0 {
		t.Fatal("no global security requirement: operations would be anonymous by default")
	}
	errorCodes := []string{"400", "401", "403", "404", "409", "422", "429", "503"}

	anonymous := 0
	for _, op := range operations(t, doc) {
		name := strings.ToUpper(op.method) + " " + op.path
		id, _ := op.spec["operationId"].(string)
		override, overridden := op.spec["security"]
		switch {
		case anonymousOperations[id]:
			anonymous++
			if list, ok := override.([]any); !overridden || !ok || len(list) != 0 {
				t.Errorf("%s: an anonymous operation must declare an empty security requirement", name)
			}
		case overridden:
			t.Errorf("%s: overrides the global security requirement", name)
		}

		responses := at(t, op.spec, "responses").(object)
		for _, code := range errorCodes {
			if responses[code] == nil {
				t.Errorf("%s: missing %s response", name, code)
				continue
			}
			schema := at(t, resolve(t, doc, responses[code]), "content", "application/json", "schema")
			if ref, _ := schema.(object)["$ref"].(string); ref != "#/components/schemas/Error" {
				t.Errorf("%s: %s response must use the Error schema, got %v", name, code, schema)
			}
		}

		mutation := op.method != "get" && op.method != "head" && op.method != "options"
		hasKey := false
		params, _ := op.spec["parameters"].([]any)
		for _, p := range params {
			param := resolve(t, doc, p)
			if param["name"] == "Idempotency-Key" && param["in"] == "header" && param["required"] == true {
				hasKey = true
			}
		}
		exempt := sessionOperations[id] || enrollmentCodeOperations[id] || binaryUploads[id]
		if mutation && !hasKey && !exempt {
			t.Errorf("%s: a mutation must require the Idempotency-Key header", name)
		}
		if hasKey && enrollmentCodeOperations[id] {
			t.Errorf("%s: its response would be stored for replay, with the code in it", name)
		}
	}
	if anonymous != len(anonymousOperations) {
		t.Errorf("found %d of the %d anonymous operations", anonymous, len(anonymousOperations))
	}
}

// ADR-010: the API authenticates with a session cookie that scripts cannot
// read. There is no bearer scheme, and what the user types to sign in never
// comes back in a response.
func TestOpenAPIAuthenticationIsASessionCookie(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	schemes := at(t, doc, "components", "securitySchemes").(object)
	scheme, _ := schemes["sessionCookie"].(object)
	cookieName, _ := scheme["name"].(string)
	if len(schemes) != 1 || scheme["type"] != "apiKey" || scheme["in"] != "cookie" || !strings.HasPrefix(cookieName, "__Host-") {
		t.Errorf("securitySchemes = %v, want only a __Host- prefixed cookie", schemes)
	}
	global, _ := json.Marshal(doc["security"])
	if string(global) != `[{"sessionCookie":[]}]` {
		t.Errorf("global security = %s, want the session cookie", global)
	}

	for path := range credentialInputs {
		name := path[strings.LastIndex(path, "/")+1:]
		schema := at(t, doc, "components", "schemas", name).(object)
		if at(t, schema, "properties", "passphrase").(object)["writeOnly"] != true {
			t.Errorf("%s: passphrase must be writeOnly", name)
		}
		ref := `"#/components/schemas/` + name + `"`
		for _, op := range operations(t, doc) {
			responses, _ := json.Marshal(op.spec["responses"])
			if bytes.Contains(responses, []byte(ref)) {
				t.Errorf("%s %s: a response refers to the credential input %s", op.method, op.path, name)
			}
		}
		for other, schema := range at(t, doc, "components", "schemas").(object) {
			raw, _ := json.Marshal(schema)
			if other != name && bytes.Contains(raw, []byte(ref)) {
				t.Errorf("schema %s refers to the credential input %s", other, name)
			}
		}
		for responseName, response := range at(t, doc, "components", "responses").(object) {
			raw, _ := json.Marshal(response)
			if bytes.Contains(raw, []byte(ref)) {
				t.Errorf("response %s refers to the credential input %s", responseName, name)
			}
		}
	}
}

// ADR-011: a one-time enrollment code is the only credential a response
// carries, and only the response that issues it. It goes back to the server
// write-only. What an enrolled Worker gets is public: certificates, never a
// key.
func TestOpenAPIEnrollmentCode(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	schemas := at(t, doc, "components", "schemas").(object)

	issued := `"#/components/schemas/WorkerEnrollmentCode"`
	redeemed := `"#/components/schemas/WorkerEnrollment"`
	issuers := 0
	for _, op := range operations(t, doc) {
		id, _ := op.spec["operationId"].(string)
		responses, _ := json.Marshal(op.spec["responses"])
		request, _ := json.Marshal(op.spec["requestBody"])
		if bytes.Contains(responses, []byte(issued)) {
			issuers++
			if id != "createWorkerEnrollmentCode" {
				t.Errorf("%s %s: a response carries an enrollment code", op.method, op.path)
			}
			if _, overridden := op.spec["security"]; overridden {
				t.Errorf("%s %s: issuing a code must need a session", op.method, op.path)
			}
		}
		if bytes.Contains(responses, []byte(redeemed)) {
			t.Errorf("%s %s: a response refers to the request that redeems a code", op.method, op.path)
		}
		if bytes.Contains(request, []byte(redeemed)) != (id == "enrollWorker") {
			t.Errorf("%s %s: only enrollWorker takes a code", op.method, op.path)
		}
	}
	if issuers != 1 {
		t.Errorf("%d operations issue an enrollment code, want 1", issuers)
	}
	for name, schema := range schemas {
		raw, _ := json.Marshal(schema)
		if bytes.Contains(raw, []byte(issued)) || bytes.Contains(raw, []byte(redeemed)) {
			t.Errorf("schema %s refers to an enrollment code schema", name)
		}
	}
	for name, response := range at(t, doc, "components", "responses").(object) {
		raw, _ := json.Marshal(response)
		if bytes.Contains(raw, []byte(issued)) || bytes.Contains(raw, []byte(redeemed)) {
			t.Errorf("response %s refers to an enrollment code schema", name)
		}
	}

	if at(t, schemas, "WorkerEnrollment", "properties", "code").(object)["writeOnly"] != true {
		t.Error("WorkerEnrollment: code must be writeOnly")
	}
	if at(t, schemas, "WorkerEnrollmentCode", "properties", "code").(object)["readOnly"] != true {
		t.Error("WorkerEnrollmentCode: code must be readOnly")
	}
	// The Worker names itself in nothing: its tenant, owner and name come
	// from the code.
	request := at(t, schemas, "WorkerEnrollment", "properties").(object)
	if len(request) != 2 || request["csr"] == nil {
		t.Errorf("WorkerEnrollment has properties %v, want only code and csr", request)
	}
	credential := at(t, schemas, "WorkerCredential", "properties").(object)
	for name := range credential {
		switch name {
		case "worker", "certificate", "caCertificates", "expiresAt":
		default:
			t.Errorf("WorkerCredential: unexpected property %q; only public material may be returned", name)
		}
	}
	for _, name := range []string{"Worker", "WorkerCredential"} {
		for property := range at(t, schemas, name, "properties").(object) {
			if strings.Contains(strings.ToLower(property), "key") {
				t.Errorf("%s: property %q; a Worker's key is never part of the API", name, property)
			}
		}
	}
}

// Tenant and actor come from the authenticated session. A request body that
// could name them would invite the server to trust it.
func TestOpenAPIRequestsCarryNoIdentity(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	bodies, uploads := 0, 0
	for _, op := range operations(t, doc) {
		if op.spec["requestBody"] == nil {
			continue
		}
		bodies++
		if id, _ := op.spec["operationId"].(string); binaryUploads[id] {
			// A file has no fields to carry an identity in. It must be
			// declared as nothing but a bounded run of bytes.
			content := at(t, op.spec, "requestBody", "content").(object)
			schema, _ := at(t, content, "application/octet-stream", "schema").(object)
			if len(content) != 1 || schema["type"] != "string" || schema["format"] != "binary" || schema["maxLength"] == nil {
				t.Errorf("%s %s: an upload must be one bounded application/octet-stream body, got %v", op.method, op.path, content)
			}
			uploads++
			continue
		}
		schema := resolve(t, doc, at(t, op.spec, "requestBody", "content", "application/json", "schema"))
		if schema["additionalProperties"] != false {
			t.Errorf("%s %s: request body must reject unknown fields", op.method, op.path)
		}
		for _, field := range []string{"tenantId", "actorId", "userId", "ownerId"} {
			if at(t, schema, "properties").(object)[field] != nil {
				t.Errorf("%s %s: request body must not carry %q", op.method, op.path, field)
			}
		}
	}
	if bodies == 0 {
		t.Fatal("no request bodies found")
	}
	if uploads != len(binaryUploads) {
		t.Errorf("found %d of the %d binary uploads", uploads, len(binaryUploads))
	}
}

// ADR-014: versioned configuration. What a refused revision is told must
// not be able to repeat its content; a revision carries what a verifier
// needs to check the signature; publication is the draft's compare-and-swap.
func TestOpenAPIConfig(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	schemas := at(t, doc, "components", "schemas").(object)

	// A violation says which rule and where. A field for anything else
	// (a match, an excerpt, a message) could carry the secret back out.
	violation := at(t, schemas, "ConfigViolation", "properties").(object)
	for name := range violation {
		if name != "rule" && name != "path" && name != "line" {
			t.Errorf("ConfigViolation: property %q; it may only say which rule and where", name)
		}
	}
	if len(violation) != 3 || at(t, violation, "line", "type") != "integer" {
		t.Errorf("ConfigViolation properties = %v", violation)
	}
	if ref := at(t, schemas, "Error", "properties", "violations", "items", "$ref"); ref != "#/components/schemas/ConfigViolation" {
		t.Errorf("Error.violations items = %v", ref)
	}
	if at(t, schemas, "Error", "properties", "violations", "maxItems") == nil {
		t.Error("Error.violations must be bounded")
	}

	required := fmt.Sprint(at(t, schemas, "ConfigRevision", "required"))
	for _, field := range []string{"id", "tenantId", "scopeId", "seq", "manifestHash", "gitCommit", "policyVersion", "keyId", "signature", "createdBy", "createdAt"} {
		if !strings.Contains(required, field) {
			t.Errorf("ConfigRevision must require %q: a verifier needs every signed field", field)
		}
	}
	publish := at(t, schemas, "ConfigPublish").(object)
	if fmt.Sprint(publish["required"]) != "[scopeId expectedParent manifestHash gitCommit]" || publish["additionalProperties"] != false {
		t.Errorf("ConfigPublish required = %v", publish["required"])
	}

	seen := map[string]bool{}
	for _, op := range operations(t, doc) {
		id, _ := op.spec["operationId"].(string)
		tags, _ := json.Marshal(op.spec["tags"])
		if string(tags) != `["config"]` {
			continue
		}
		seen[id] = true
		responses := at(t, op.spec, "responses").(object)
		switch id {
		case "publishConfig":
			if ref := at(t, responses, "202", "content", "application/json", "schema", "$ref"); ref != "#/components/schemas/ConfigPublishResult" {
				t.Errorf("publishConfig 202 = %v", ref)
			}
			at(t, responses, "202", "headers", "Idempotency-Replayed")
		case "rollbackConfig":
			// A rollback is a publication the server makes: the same
			// answer, and the same refusals when the head moved (409) or
			// the content breaks today's rules (422).
			if ref := at(t, responses, "202", "content", "application/json", "schema", "$ref"); ref != "#/components/schemas/ConfigPublishResult" {
				t.Errorf("rollbackConfig 202 = %v", ref)
			}
			at(t, responses, "202", "headers", "Idempotency-Replayed")
			for _, code := range []string{"403", "404", "409", "422"} {
				if responses[code] == nil {
					t.Errorf("rollbackConfig must declare %s", code)
				}
			}
			body := at(t, doc, "components", "schemas", "ConfigRollback").(object)
			if fmt.Sprint(body["required"]) != "[expectedParent targetRevisionId]" || body["additionalProperties"] != false {
				t.Errorf("ConfigRollback must require expectedParent and targetRevisionId and nothing else: %v", body["required"])
			}
		case "uploadConfigBundle":
			if responses["413"] == nil {
				t.Error("uploadConfigBundle must declare 413")
			}
			for _, p := range op.spec["parameters"].([]any) {
				if resolve(t, doc, p)["name"] == "Idempotency-Key" {
					t.Error("uploadConfigBundle takes no Idempotency-Key: a bundle would have to be held to compare it")
				}
			}
		}
	}
	if len(seen) != 6 || !seen["listRevisionFiles"] || !seen["listConfigScopes"] || !seen["uploadConfigBundle"] || !seen["publishConfig"] || !seen["listRevisions"] || !seen["rollbackConfig"] {
		t.Errorf("config operations = %v", seen)
	}
}

func TestOpenAPIErrorShape(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	schema := at(t, doc, "components", "schemas", "Error").(object)
	required := fmt.Sprint(schema["required"])
	for _, field := range []string{"code", "message", "traceId"} {
		if !strings.Contains(required, field) {
			t.Errorf("Error must require %q, has %s", field, required)
		}
	}
	at(t, schema, "properties", "retryable")
}

// Response and request bodies must be described field by field, and must have
// no field that could carry a credential value.
func TestOpenAPISchemasAreTypedAndCarryNoCredentials(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	credential := regexp.MustCompile(`(?i)(secret|passw|passphrase|token|api_?key|private_?key)`)
	visited := 0
	walk(at(t, doc, "components", "schemas"), "components/schemas", func(path string, m object) {
		visited++
		if m["type"] == "object" && m["properties"] == nil && m["additionalProperties"] == nil {
			t.Errorf("%s: untyped object", path)
		}
		if m["type"] == "array" && m["items"] == nil {
			t.Errorf("%s: array without item schema", path)
		}
		if props, ok := m["properties"].(object); ok {
			for name := range props {
				if credential.MatchString(name) && !credentialInputs[path] {
					t.Errorf("%s: property %q looks like a credential value", path, name)
				}
			}
		}
	})
	if visited == 0 {
		t.Fatal("no schemas visited")
	}
}

// The worker stream carries references and leases. A field that could hold a
// command line, environment or credential would turn it into remote execution.
func TestWorkerProtocolCarriesNoCommandOrSecret(t *testing.T) {
	field := regexp.MustCompile(`(?m)^\s*(?:repeated\s+)?[\w.]+\s+(\w+)\s*=\s*\d+;`)
	forbidden := regexp.MustCompile(`(?i)(command|cmd|shell|script|args|env|secret|passw|token|api_?key|private_?key)`)
	for _, file := range workerProtos(t) {
		proto, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		fields := field.FindAllSubmatch(proto, -1)
		if len(fields) < 20 {
			t.Fatalf("%s: found only %d fields; the field pattern no longer matches the file", file, len(fields))
		}
		for _, m := range fields {
			if name := string(m[1]); forbidden.MatchString(name) {
				t.Errorf("%s: field %q could carry a command or a credential", file, name)
			}
		}
	}
}

// workerProtos returns every file of the Worker protocol: a file added to
// the package is held to its rules without anyone listing it here.
func workerProtos(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("protobuf/engineering/worker/v1/*.proto")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("the Worker protocol has %d files, want worker.proto and config.proto: %v", len(files), files)
	}
	return files
}

// A Worker reads configuration and says where it stands (ADR-015). It
// cannot send a revision or any content over this service: the only bytes
// it receives are a pack, and the only bytes in the whole file besides are
// a signature and a public key.
// What a Worker may ask of the configuration store: read, say where it
// stands, and send one commit to become the next revision of its owner's
// own scope (ADR-016), read the history of a scope and ask for a rollback
// of its owner's own scope, in which it sends no content at all: a number
// (ADR-017). Nothing else is added without this test changing.
func TestWorkerConfigOperations(t *testing.T) {
	proto, err := os.ReadFile("protobuf/engineering/worker/v1/config.proto")
	if err != nil {
		t.Fatal(err)
	}
	rpc := regexp.MustCompile(`(?m)^\s*rpc\s+(\w+)\((stream\s+)?(\w+)\)\s+returns\s+\((stream\s+)?(\w+)\)`)
	got := map[string]string{}
	for _, m := range rpc.FindAllSubmatch(proto, -1) {
		got[string(m[1])] = string(m[2]) + string(m[3]) + " -> " + string(m[4]) + string(m[5])
	}
	// One operation takes a stream from the Worker: the bundle of a
	// commit, in pieces.
	want := map[string]string{
		"ListConfig":          "ListConfigRequest -> ListConfigResponse",
		"FetchConfig":         "FetchConfigRequest -> stream FetchConfigResponse",
		"ReportConfig":        "ReportConfigRequest -> ReportConfigResponse",
		"PublishConfig":       "stream PublishConfigRequest -> PublishConfigResponse",
		"ListConfigRevisions": "ListConfigRevisionsRequest -> ListConfigRevisionsResponse",
		"RollbackConfig":      "RollbackConfigRequest -> RollbackConfigResponse",
		"AwaitConfig":         "AwaitConfigRequest -> AwaitConfigResponse",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("WorkerConfig = %v\nwant         %v", got, want)
	}
	// A message without fields is written on one line and has no line
	// that closes it: left in, it would be read as holding the fields of
	// the message after it.
	bodies := regexp.MustCompile(`(?m)^message\s+\w+\s*\{\}\s*$`).ReplaceAll(proto, nil)
	message := regexp.MustCompile(`(?ms)^message\s+(\w+)\s*\{(.*?)^\}`)
	bytesField := regexp.MustCompile(`(?m)^\s*bytes\s+(\w+)\s*=`)
	holds := map[string]bool{}
	for _, m := range message.FindAllSubmatch(bodies, -1) {
		for _, f := range bytesField.FindAllSubmatch(m[2], -1) {
			holds[string(m[1])+"."+string(f[1])] = true
		}
		// Every request names the Worker's scope, which the gateway
		// holds against the certificate. A publication names it in the
		// message it begins with.
		name := string(m[1])
		carries := "Scope scope = 1;"
		if name == "PublishConfigRequest" {
			carries = "PublishConfigStart start = 1;"
		}
		if (strings.HasSuffix(name, "Request") || name == "PublishConfigStart") && !bytes.Contains(m[2], []byte(carries)) {
			t.Errorf("%s does not carry the Worker's scope as field 1", name)
		}
	}
	wantBytes := map[string]bool{
		"ConfigRevision.signature": true, "ConfigSigningKey.public_key": true, "FetchConfigResponse.pack": true,
		"PublishConfigRequest.bundle": true,
	}
	if !reflect.DeepEqual(holds, wantBytes) {
		t.Fatalf("bytes fields = %v, want %v", holds, wantBytes)
	}
}

func TestContractVersionMarkers(t *testing.T) {
	proto, err := os.ReadFile("protobuf/engineering/worker/v1/worker.proto")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"package engineering.worker.v1;",
		`option go_package = "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1;workerv1";`,
		"string protocol_version = 1;",
	} {
		if !bytes.Contains(proto, []byte(want)) {
			t.Errorf("worker.proto: missing %q", want)
		}
	}

	event := loadJSON(t, "events/event.schema.json")
	if v := at(t, event, "properties", "schemaVersion", "const"); v != float64(1) {
		t.Errorf("event schemaVersion const = %v, want 1", v)
	}
	if at(t, event, "additionalProperties") != false {
		t.Error("event envelope must be closed: a new envelope field needs a new schemaVersion")
	}
}

func TestEventEnvelopeSchema(t *testing.T) {
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	schema, err := compiler.Compile("events/event.schema.json")
	if err != nil {
		t.Fatalf("event schema does not compile against its metaschema: %v", err)
	}

	valid := func() object {
		return object{
			"eventId":       "0193d0a8-7c1e-7b2a-9f3e-000000000001",
			"tenantId":      "0193d0a8-7c1e-7b2a-9f3e-0000000000aa",
			"type":          "task.created",
			"schemaVersion": 1,
			"aggregateId":   "0193d0a8-7c1e-7b2a-9f3e-0000000000bb",
			"sequence":      1,
			"occurredAt":    "2026-12-19T05:00:00Z",
			"traceId":       "4bf92f3577b34da6a3ce929d0e0e4736",
			"data":          object{"projectRef": "0193d0a8-7c1e-7b2a-9f3e-0000000000cc"},
		}
	}
	cases := []struct {
		name   string
		mutate func(e object)
		ok     bool
	}{
		{"complete envelope", func(object) {}, true},
		{"unknown optional field inside data", func(e object) { e["data"].(object)["addedLater"] = true }, true},
		{"missing tenantId", func(e object) { delete(e, "tenantId") }, false},
		{"empty tenantId", func(e object) { e["tenantId"] = "" }, false},
		{"unknown event type", func(e object) { e["type"] = "task.deleted" }, false},
		{"unsupported schemaVersion", func(e object) { e["schemaVersion"] = 2 }, false},
		{"sequence below 1", func(e object) { e["sequence"] = 0 }, false},
		{"occurredAt is not a timestamp", func(e object) { e["occurredAt"] = "yesterday" }, false},
		{"data is not an object", func(e object) { e["data"] = "raw text" }, false},
		{"extra envelope field", func(e object) { e["credential"] = "x" }, false},
		// The types a server emits say what their data always has (ADR-019).
		{"worker event without its worker", func(e object) { e["type"] = "worker.connected" }, false},
		{"worker event", func(e object) {
			e["type"], e["data"] = "worker.connected", object{"workerId": "0193d0a8-7c1e-7b2a-9f3e-0000000000dd", "addedLater": 1}
		}, true},
		{"worker event whose worker is not an id", func(e object) {
			e["type"], e["data"] = "worker.revoked", object{"workerId": "laptop"}
		}, false},
		{"publication without its revision", func(e object) {
			e["type"], e["data"] = "config.published", object{"scopeId": "0193d0a8-7c1e-7b2a-9f3e-0000000000dd", "scopeKind": "user", "seq": 1}
		}, false},
		{"conflict with a negative count", func(e object) {
			e["type"] = "config.conflict"
			e["data"] = object{"workerId": "0193d0a8-7c1e-7b2a-9f3e-0000000000dd", "scopeId": "0193d0a8-7c1e-7b2a-9f3e-0000000000ee", "conflicts": -1}
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			event := valid()
			tc.mutate(event)
			raw, err := json.Marshal(event)
			if err != nil {
				t.Fatal(err)
			}
			instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			err = schema.Validate(instance)
			if tc.ok && err != nil {
				t.Errorf("want valid, got %v", err)
			}
			if !tc.ok && err == nil {
				t.Error("want rejected, but the schema accepted it")
			}
		})
	}
}

// ADR-019: the tenant's events are read, never written, through the API.
// The only operation of the tag is the stream. It takes the place to
// resume from in a header the browser sends by itself, and no parameter
// that names a tenant or a user: whose events they are comes from the
// session.
func TestOpenAPIEvents(t *testing.T) {
	doc := loadJSON(t, openAPIPath)
	found := 0
	for _, op := range operations(t, doc) {
		tagged := false
		for _, tag := range op.spec["tags"].([]any) {
			tagged = tagged || tag == "events"
		}
		if !tagged {
			continue
		}
		found++
		if op.method != "get" || op.path != "/v1/events" || op.spec["operationId"] != "streamEvents" {
			t.Errorf("%s %s (%v) carries the events tag", op.method, op.path, op.spec["operationId"])
			continue
		}
		if op.spec["requestBody"] != nil {
			t.Error("the stream takes a request body")
		}
		params := op.spec["parameters"].([]any)
		if len(params) != 1 {
			t.Fatalf("the stream takes %d parameters, want only Last-Event-ID", len(params))
		}
		if p := resolve(t, doc, params[0]); p["name"] != "Last-Event-ID" || p["in"] != "header" || p["required"] == true {
			t.Errorf("the stream's parameter is %v", p)
		}
		content := at(t, op.spec, "responses", "200", "content").(object)
		if _, ok := content["text/event-stream"]; !ok || len(content) != 1 {
			t.Errorf("the stream answers with %v, want text/event-stream only", content)
		}
	}
	if found != 1 {
		t.Fatalf("%d operations carry the events tag, want 1", found)
	}

	// Every event of a Worker or of the configuration that the server
	// tells of is a type of the envelope.
	declared := map[string]bool{}
	for _, name := range at(t, loadJSON(t, "events/event.schema.json"), "properties", "type", "enum").([]any) {
		if declared[name.(string)] {
			t.Errorf("event type %v is listed twice", name)
		}
		declared[name.(string)] = true
	}
	for _, name := range []string{
		"worker.enrolled", "worker.revoked", "worker.connected", "worker.disconnected",
		"config.published", "config.applied", "config.apply_failed", "config.conflict", "config.conflict_resolved",
	} {
		if !declared[name] {
			t.Errorf("event type %s is not in the envelope's enum", name)
		}
	}
}
