package wasm

import (
	"encoding/json"
	"strings"
	"testing"
)

func decodeEnv(t *testing.T, raw []byte) (map[string]any, []ABIError) {
	t.Helper()
	var parsed struct {
		Data   map[string]any `json:"data"`
		Errors []ABIError     `json:"errors"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid JSON envelope: %v\n%s", err, string(raw))
	}
	if (parsed.Data == nil) == (len(parsed.Errors) == 0) {
		t.Fatalf("envelope must contain data XOR errors: %s", string(raw))
	}
	return parsed.Data, parsed.Errors
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestVersionAndUnknownOpcode(t *testing.T) {
	e := NewEngine("")
	data, errs := decodeEnv(t, e.Call(OpABIVersion, nil))
	if len(errs) != 0 || data["abi"].(float64) != 2 || data["target"] != "3.2.1" || data["version"] != "dev" {
		t.Fatalf("unexpected version payload: data=%v errs=%v", data, errs)
	}

	_, errs = decodeEnv(t, e.Call(99, nil))
	if len(errs) != 1 || errs[0].Code != "E_UNKNOWN_OPCODE" {
		t.Fatalf("expected E_UNKNOWN_OPCODE, got %v", errs)
	}

	_, errs = decodeEnv(t, ErrorEnvelope("E_TEST", "boom"))
	if len(errs) != 1 || errs[0].Code != "E_TEST" {
		t.Fatalf("unexpected ErrorEnvelope: %v", errs)
	}
}

func TestNormalizeSwaggerAndClampAndFilter(t *testing.T) {
	e := NewEngine("0.7.2")
	swagger2 := `swagger: "2.0"
info:
  title: Pets
  version: 1.0.0
paths:
  /pets:
    get:
      operationId: listPets
      responses:
        "200":
          description: ok
  /users:
    get:
      operationId: listUsers
      responses:
        "200":
          description: ok
`
	data, errs := decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{
		Input: swagger2,
	})))
	if len(errs) != 0 || data["status"] != "done" || data["source_format"] != "swagger@2.0" || data["target"] != "3.2.1" {
		t.Fatalf("unexpected swagger normalize: data=%v errs=%v", data, errs)
	}
	spec := data["spec"].(map[string]any)
	if spec["openapi"] != "3.2.1" {
		t.Fatalf("expected 3.2.1, got %v", spec["openapi"])
	}

	incWebhooks := false
	data, errs = decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{
		Input:           swagger2,
		Target:          "3.1",
		Filter:          []string{"listPets"},
		IncludeWebhooks: &incWebhooks,
	})))
	if len(errs) != 0 || data["target"] != "3.1.1" {
		t.Fatalf("unexpected filtered normalize: data=%v errs=%v", data, errs)
	}
	spec = data["spec"].(map[string]any)
	paths := spec["paths"].(map[string]any)
	if len(paths) != 1 || paths["/pets"] == nil {
		t.Fatalf("expected only /pets after filter, got %v", paths)
	}

	_, errs = decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{
		Input:  swagger2,
		Filter: []string{"doesNotExist"},
	})))
	if len(errs) != 1 || errs[0].Code != "E_FILTER_FAILED" {
		t.Fatalf("expected E_FILTER_FAILED, got %v", errs)
	}

	for _, raw := range [][]byte{[]byte("{"), mustJSON(t, NormalizeRequest{}), mustJSON(t, NormalizeRequest{Input: ":\n  - [\n"})} {
		_, errs = decodeEnv(t, e.Call(OpNormalize, raw))
		if len(errs) != 1 {
			t.Fatalf("expected error for %q, got %v", string(raw), errs)
		}
	}
}

func TestNormalizePreloadAndUnifiedNeedResume(t *testing.T) {
	e := NewEngine("0.7.2")

	// Preloaded local + URL files succeed in 1 call
	vSpec := `openapi: 3.0.3
info:
  title: Multi
  version: 1.0.0
paths:
  /items:
    get:
      operationId: listItems
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: ./defs/item.yaml
`
	data, errs := decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{
		Input: vSpec,
		Files: map[string]string{
			"./defs/item.yaml": "type: object\nproperties:\n  id:\n    type: string\n",
			"https://pre.test": "type: string\n",
		},
	})))
	if len(errs) != 0 || data["status"] != "done" || data["source_format"] != "openapi@3.0" {
		t.Fatalf("preloaded normalize failed: data=%v errs=%v", data, errs)
	}

	// Missing local relative $ref yields unified status=need with refs
	data, errs = decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{
		Input: vSpec,
	})))
	if len(errs) != 0 || data["status"] != "need" {
		t.Fatalf("expected need for unpreloaded local ref, got data=%v errs=%v", data, errs)
	}
	refs := data["refs"].([]any)
	if len(refs) != 1 || refs[0] != "defs/item.yaml" {
		t.Fatalf("unexpected local need refs: %v", refs)
	}
	data, errs = decodeEnv(t, e.Call(OpResume, mustJSON(t, ResumeRequest{
		Session:  data["session"].(string),
		Resolved: map[string]string{"defs/item.yaml": "type: string\n"},
	})))
	if len(errs) != 0 || data["status"] != "done" {
		t.Fatalf("expected done after local resume, got data=%v errs=%v", data, errs)
	}

	// Transitive 2-hop remote $ref coroutine: root -> a.yaml -> b.yaml
	remoteRoot := `openapi: 3.1.0
info:
  title: Remote
  version: 1.0.0
paths:
  /orders:
    get:
      operationId: listOrders
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: https://example.test/a.yaml
`
	data, errs = decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{
		Input: remoteRoot,
	})))
	if len(errs) != 0 || data["status"] != "need" {
		t.Fatalf("expected need status, got data=%v errs=%v", data, errs)
	}
	sessID := data["session"].(string)
	refs = data["refs"].([]any)
	if len(refs) != 1 || refs[0] != "https://example.test/a.yaml" {
		t.Fatalf("unexpected first need refs: %v", refs)
	}

	data, errs = decodeEnv(t, e.Call(OpResume, mustJSON(t, ResumeRequest{
		Session: sessID,
		Resolved: map[string]string{
			"https://example.test/a.yaml": "type: object\nproperties:\n  sub:\n    $ref: ./b.yaml\n",
		},
	})))
	if len(errs) != 0 || data["status"] != "need" {
		t.Fatalf("expected second need status, got data=%v errs=%v", data, errs)
	}
	refs = data["refs"].([]any)
	if len(refs) != 1 || refs[0] != "https://example.test/b.yaml" {
		t.Fatalf("unexpected second need refs: %v", refs)
	}

	data, errs = decodeEnv(t, e.Call(OpResume, mustJSON(t, ResumeRequest{
		Session: sessID,
		Resolved: map[string]string{
			"https://example.test/b.yaml": "type: string\n",
		},
	})))
	if len(errs) != 0 || data["status"] != "done" || data["source_format"] != "openapi@3.1" {
		t.Fatalf("expected done after second resume, got data=%v errs=%v", data, errs)
	}

	_, errs = decodeEnv(t, e.Call(OpResume, mustJSON(t, ResumeRequest{Session: sessID})))
	if len(errs) != 1 || errs[0].Code != "E_SESSION_NOT_FOUND" {
		t.Fatalf("expected E_SESSION_NOT_FOUND, got %v", errs)
	}

	// Host resolver failure terminates session cleanly
	data, _ = decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{Input: remoteRoot})))
	failSess := data["session"].(string)
	_, errs = decodeEnv(t, e.Call(OpResume, mustJSON(t, ResumeRequest{
		Session: failSess,
		Failed:  map[string]string{"https://example.test/a.yaml": "HTTP 403"},
	})))
	if len(errs) != 1 || errs[0].Code != "E_NORMALIZE_FAILED" || !strings.Contains(errs[0].Message, "HTTP 403") {
		t.Fatalf("expected host resolver error, got %v", errs)
	}

	// Session cap eviction (> maxSessions) and OpClear
	var ids []string
	for range maxSessions + 1 {
		d, _ := decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{Input: remoteRoot})))
		ids = append(ids, d["session"].(string))
	}
	if len(e.sessions) != maxSessions {
		t.Fatalf("expected %d active sessions after eviction, got %d", maxSessions, len(e.sessions))
	}
	data, _ = decodeEnv(t, e.Call(OpClear, mustJSON(t, ClearRequest{Session: ids[1]})))
	if data["cleared"].(float64) != 1 || data["active"].(float64) != float64(maxSessions-1) {
		t.Fatalf("unexpected single clear: %v", data)
	}
	data, _ = decodeEnv(t, e.Call(OpClear, nil))
	if data["active"].(float64) != 0 {
		t.Fatalf("expected 0 active sessions after clear all: %v", data)
	}

	_, errs = decodeEnv(t, e.Call(OpResume, []byte("{")))
	if len(errs) != 1 || errs[0].Code != "E_INVALID_INPUT" {
		t.Fatalf("expected E_INVALID_INPUT on resume, got %v", errs)
	}
	_, errs = decodeEnv(t, e.Call(OpClear, []byte("{")))
	if len(errs) != 1 || errs[0].Code != "E_INVALID_INPUT" {
		t.Fatalf("expected E_INVALID_INPUT on clear, got %v", errs)
	}
}

func TestDiffOpcode(t *testing.T) {
	e := NewEngine("0.7.2")
	base := `openapi: 3.2.1
info:
  title: API
  version: 1.0.0
paths:
  /pets:
    get:
      operationId: listPets
      responses:
        "200":
          description: ok
`
	head := `openapi: 3.2.1
info:
  title: API
  version: 2.0.0
paths:
  /animals:
    get:
      operationId: listAnimals
      responses:
        "200":
          description: ok
`
	data, errs := decodeEnv(t, e.Call(OpDiff, mustJSON(t, DiffRequest{Base: base, Head: head})))
	if len(errs) != 0 || data["has_breaking"] != true || data["breaking_count"].(float64) < 1 {
		t.Fatalf("expected breaking diff, got data=%v errs=%v", data, errs)
	}

	data, errs = decodeEnv(t, e.Call(OpDiff, mustJSON(t, DiffRequest{Base: base, Head: base})))
	if len(errs) != 0 || data["has_breaking"] != false || data["breaking_count"].(float64) != 0 {
		t.Fatalf("expected clean diff, got data=%v errs=%v", data, errs)
	}

	for _, raw := range [][]byte{
		[]byte("{"),
		mustJSON(t, DiffRequest{Base: "", Head: head}),
		mustJSON(t, DiffRequest{Base: "not_openapi: true", Head: head}),
		mustJSON(t, DiffRequest{Base: base, Head: "not_openapi: true"}),
	} {
		_, errs = decodeEnv(t, e.Call(OpDiff, raw))
		if len(errs) != 1 {
			t.Fatalf("expected diff error for %q, got %v", string(raw), errs)
		}
	}
}

func TestNormalizeWSDLNeedResume(t *testing.T) {
	e := NewEngine("0.7.2")
	wsdlRoot := `<wsdl:definitions xmlns:wsdl="http://schemas.xmlsoap.org/wsdl/" xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/" xmlns:tns="http://ex.test/s" targetNamespace="http://ex.test/s">
  <wsdl:types><xs:schema><xs:import namespace="http://ex.test/s" schemaLocation="types.xsd"/></xs:schema></wsdl:types>
  <wsdl:message name="Req"><wsdl:part name="p" element="tns:Ping"/></wsdl:message>
  <wsdl:message name="Res"><wsdl:part name="p" element="tns:Pong"/></wsdl:message>
  <wsdl:portType name="PT"><wsdl:operation name="Ping"><wsdl:input message="tns:Req"/><wsdl:output message="tns:Res"/></wsdl:operation></wsdl:portType>
  <wsdl:binding name="B" type="tns:PT"><soap:binding style="document" transport="http://schemas.xmlsoap.org/soap/http"/><wsdl:operation name="Ping"><soap:operation soapAction=""/><wsdl:input><soap:body use="literal"/></wsdl:input><wsdl:output><soap:body use="literal"/></wsdl:output></wsdl:operation></wsdl:binding>
</wsdl:definitions>`

	data, errs := decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{Input: wsdlRoot})))
	if len(errs) != 0 || data["status"] != "need" {
		t.Fatalf("expected need for WSDL import, got data=%v errs=%v", data, errs)
	}
	data, errs = decodeEnv(t, e.Call(OpResume, mustJSON(t, ResumeRequest{
		Session: data["session"].(string),
		Resolved: map[string]string{
			"types.xsd": `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/s"><xs:element name="Ping" type="xs:string"/><xs:element name="Pong" type="xs:string"/></xs:schema>`,
		},
	})))
	if len(errs) != 0 || data["status"] != "done" || data["source_format"] != "wsdl@1.1" {
		t.Fatalf("expected done WSDL normalize, got data=%v errs=%v", data, errs)
	}
}

func TestNormalizePartialWSDLNeedResume(t *testing.T) {
	e := NewEngine("0.7.2")
	frag := `<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" targetNamespace="http://ex.test/v2" xmlns:cmn="http://ex.test/cmn">
  <xs:import namespace="http://ex.test/cmn" schemaLocation="Common.xsd"/>
  <xs:complexType name="Broken"><xs:sequence><xs:element name="x" type="cmn:Money"/></xs:sequence></xs:complexType>
  <xs:complexType name="Healthy"><xs:sequence><xs:element name="id" type="xs:string"/></xs:sequence></xs:complexType>
</xs:schema>`

	data, errs := decodeEnv(t, e.Call(OpNormalize, mustJSON(t, NormalizeRequest{Input: frag, Partial: true})))
	if len(errs) != 0 || data["status"] != "need" {
		t.Fatalf("expected need in partial mode before host fails ref, got data=%v errs=%v", data, errs)
	}
	data, errs = decodeEnv(t, e.Call(OpResume, mustJSON(t, ResumeRequest{
		Session: data["session"].(string),
		Failed:  map[string]string{"Common.xsd": "file not dropped"},
	})))
	if len(errs) != 0 || data["status"] != "done" || data["partial"] != true {
		t.Fatalf("expected done partial result, got data=%v errs=%v", data, errs)
	}
	graph := data["graph"].(map[string]any)
	if len(graph["missing"].([]any)) != 1 {
		t.Fatalf("unexpected graph: %v", graph)
	}
	schemas := data["spec"].(map[string]any)["components"].(map[string]any)["schemas"].(map[string]any)
	if schemas["Healthy"] == nil || schemas["Broken"] != nil {
		t.Fatalf("expected Healthy kept and Broken pruned, got %v", schemas)
	}
}
