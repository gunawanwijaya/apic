package openapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gunawanwijaya/apic/internal/openapi"
)

var fuzzSeedSpecs = []string{
	// Swagger 2.0
	`{"swagger":"2.0","info":{"title":"Swag","version":"1.0"},"host":"api.example.com","basePath":"/v1","schemes":["https"],"definitions":{"Item":{"type":"object","required":["id"],"properties":{"id":{"type":"integer"},"note":{"type":"string","x-nullable":true}}}},"paths":{"/items/{id}":{"get":{"operationId":"getItem","parameters":[{"name":"id","in":"path","required":true,"type":"integer"}],"responses":{"200":{"description":"ok","schema":{"$ref":"#/definitions/Item"}}}}}}}`,
	// OpenAPI 3.0.3 with nullable, exclusiveMinimum bool, component $refs
	`{"openapi":"3.0.3","info":{"title":"OAS30","version":"1.0"},"paths":{"/users":{"post":{"operationId":"createUser","parameters":[{"$ref":"#/components/parameters/TraceID"}],"requestBody":{"$ref":"#/components/requestBodies/UserBody"},"responses":{"201":{"$ref":"#/components/responses/UserResp"}}}}},"components":{"parameters":{"TraceID":{"name":"X-Trace-ID","in":"header","schema":{"type":"string"}}},"requestBodies":{"UserBody":{"required":true,"content":{"application/json":{"schema":{"$ref":"#/components/schemas/User"}}}}},"responses":{"UserResp":{"description":"created","content":{"application/json":{"schema":{"$ref":"#/components/schemas/User"}}}}},"schemas":{"User":{"type":"object","required":["name"],"properties":{"name":{"type":"string"},"age":{"type":"integer","minimum":0,"exclusiveMinimum":true},"bio":{"type":"string","nullable":true}}}}}}`,
	// OpenAPI 3.1.1 with $defs, boolean schemas, type arrays
	`{"openapi":"3.1.1","info":{"title":"OAS31","version":"1.0"},"$defs":{"Tag":{"type":"string","enum":["a","b"]}},"paths":{"/t":{"get":{"operationId":"getT","responses":{"200":{"content":{"application/json":{"schema":{"type":"object","properties":{"tag":{"$ref":"#/$defs/Tag"},"extra":true,"closed":false,"opt":{"type":["string","null"]}}}}}}}}}}}`,
	// OpenAPI 3.2.1 with query method, querystring, problem+json, date, byte, default
	`{"openapi":"3.2.1","info":{"title":"OAS32","version":"1.0"},"paths":{"/search":{"query":{"operationId":"search","parameters":[{"name":"q","in":"querystring","content":{"application/x-www-form-urlencoded":{"schema":{"type":"object","properties":{"term":{"type":"string","default":"all"},"on":{"type":"string","format":"date"}}}}}}],"responses":{"200":{"content":{"text/plain":{"schema":{"type":"string"}}}},"422":{"content":{"application/problem+json":{}}}}}}}}`,
	// Cyclic schema $ref
	`{"openapi":"3.1.0","info":{"title":"Cycle","version":"1.0"},"components":{"schemas":{"Node":{"type":"object","required":["id","next"],"properties":{"id":{"type":"string"},"next":{"$ref":"#/components/schemas/Node"}}}}},"paths":{"/n":{"get":{"operationId":"getNode","responses":{"200":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Node"}}}}}}}}}`,
}

func FuzzParseAndUpgrade(f *testing.F) {
	for _, seed := range fuzzSeedSpecs {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		doc1, err := openapi.ParseAndUpgrade(data, openapi.UpgradeOptions{})
		if err != nil {
			return
		}
		rewritten, err := json.Marshal(doc1)
		if err != nil {
			t.Fatalf("json.Marshal(upgraded): %v", err)
		}
		doc2, err := openapi.ParseAndUpgrade(rewritten, openapi.UpgradeOptions{})
		if err != nil {
			t.Fatalf("second ParseAndUpgrade failed on upgraded output: %v\n%s", err, rewritten)
		}
		if doc1.OpenAPI != doc2.OpenAPI {
			t.Fatalf("version drift across idempotent upgrade: %q vs %q", doc1.OpenAPI, doc2.OpenAPI)
		}
	})
}

func FuzzDiff(f *testing.F) {
	for i := range fuzzSeedSpecs {
		next := (i + 1) % len(fuzzSeedSpecs)
		f.Add([]byte(fuzzSeedSpecs[i]), []byte(fuzzSeedSpecs[next]))
	}
	f.Fuzz(func(t *testing.T, rawOld, rawNew []byte) {
		oldDoc, err := openapi.ParseAndUpgrade(rawOld, openapi.UpgradeOptions{})
		if err != nil {
			return
		}
		newDoc, err := openapi.ParseAndUpgrade(rawNew, openapi.UpgradeOptions{})
		if err != nil {
			return
		}
		r1 := openapi.Diff(oldDoc, newDoc)
		r2 := openapi.Diff(oldDoc, newDoc)
		if r1.String() != r2.String() {
			t.Fatalf("nondeterministic Diff output:\n--- run 1 ---\n%s\n--- run 2 ---\n%s", r1.String(), r2.String())
		}
	})
}

func TestUpgradeIdempotencyAndDeterminism(t *testing.T) {
	for i, seed := range fuzzSeedSpecs {
		out1, err := openapi.UpgradeBytes([]byte(seed), openapi.UpgradeOptions{})
		if err != nil {
			t.Fatalf("seed[%d] UpgradeBytes #1: %v", i, err)
		}
		out2, err := openapi.UpgradeBytes(out1, openapi.UpgradeOptions{})
		if err != nil {
			t.Fatalf("seed[%d] UpgradeBytes #2: %v", i, err)
		}
		if !bytes.Equal(out1, out2) {
			t.Fatalf("seed[%d] UpgradeBytes not idempotent:\n--- 1 ---\n%s\n--- 2 ---\n%s", i, out1, out2)
		}
	}
}

func syntheticBenchSpec(numOps int) []byte {
	var b bytes.Buffer
	b.WriteString(`{"openapi":"3.2.1","info":{"title":"BenchCorp API","version":"1.0.0"},"servers":[{"url":"https://api.benchcorp.example/v1"}],"paths":{`)
	numEntities := max(numOps/5, 4)
	for i := range numOps {
		if i > 0 {
			b.WriteByte(',')
		}
		ent := fmt.Sprintf("Entity%d", i%numEntities)
		if i%2 == 0 {
			fmt.Fprintf(&b, `"/v1/items/%d/{id}":{"get":{"operationId":"getItem%d","parameters":[{"name":"id","in":"path","required":true,"schema":{"type":"string","format":"uuid"}},{"name":"limit","in":"query","schema":{"type":"integer","default":20}},{"name":"tags","in":"query","style":"form","explode":false,"schema":{"type":"array","items":{"type":"string"}}},{"name":"on_date","in":"query","schema":{"type":"string","format":"date"}}],"responses":{"200":{"description":"ok","headers":{"X-Request-ID":{"required":true,"schema":{"type":"string"}}},"content":{"application/json":{"schema":{"$ref":"#/components/schemas/%s"}}}},"404":{"description":"missing","content":{"application/json":{"schema":{"$ref":"#/components/schemas/NotFoundError"}}}},"4XX":{"description":"problem","content":{"application/problem+json":{}}}}}}`,
				i, i, ent)
		} else {
			fmt.Fprintf(&b, `"/v1/items/%d":{"post":{"operationId":"createItem%d","requestBody":{"required":true,"content":{"application/json":{"schema":{"$ref":"#/components/schemas/%s"}}}},"responses":{"201":{"description":"created","content":{"application/json":{"schema":{"$ref":"#/components/schemas/%s"}}}},"422":{"description":"invalid","content":{"application/json":{"schema":{"$ref":"#/components/schemas/ValidationError"}}}}}}}`,
				i, i, ent, ent)
		}
	}
	b.WriteString(`},"components":{"schemas":{`)
	b.WriteString(`"Status":{"type":"string","enum":["draft","active","archived"],"default":"draft"},`)
	b.WriteString(`"NotFoundError":{"type":"object","required":["code","id"],"properties":{"code":{"type":"string"},"id":{"type":"string"}}},`)
	b.WriteString(`"ValidationError":{"type":"object","required":["field","message"],"properties":{"field":{"type":"string"},"message":{"type":"string"}}},`)
	b.WriteString(`"TextPayload":{"type":"object","required":["kind","body"],"properties":{"kind":{"type":"string","const":"text"},"body":{"type":"string"}}},`)
	b.WriteString(`"BinPayload":{"type":"object","required":["kind","raw"],"properties":{"kind":{"type":"string","const":"bin"},"raw":{"type":"string","format":"byte"}}},`)
	b.WriteString(`"Payload":{"oneOf":[{"$ref":"#/components/schemas/TextPayload"},{"$ref":"#/components/schemas/BinPayload"}],"discriminator":{"propertyName":"kind","mapping":{"text":"#/components/schemas/TextPayload","bin":"#/components/schemas/BinPayload"}}}`)
	for i := range numEntities {
		fmt.Fprintf(&b, `,"Entity%d":{"type":"object","required":["id","name","created_at","payload"],"properties":{"id":{"type":"string","format":"uuid"},"name":{"type":"string"},"status":{"$ref":"#/components/schemas/Status"},"created_at":{"type":"string","format":"date-time"},"due_date":{"type":"string","format":"date"},"digest":{"type":"string","format":"byte"},"payload":{"$ref":"#/components/schemas/Payload"}}}`, i)
	}
	b.WriteString(`}}}`)
	return b.Bytes()
}

func BenchmarkParseAndUpgrade(b *testing.B) {
	for _, tc := range []struct {
		name   string
		numOps int
	}{
		{"Small10Ops", 10},
		{"Medium50Ops", 50},
		{"Large200Ops", 200},
	} {
		raw := syntheticBenchSpec(tc.numOps)
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(raw)))
			for b.Loop() {
				if _, err := openapi.ParseAndUpgrade(raw, openapi.UpgradeOptions{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkDiff(b *testing.B) {
	oldDoc, err := openapi.ParseAndUpgrade(syntheticBenchSpec(100), openapi.UpgradeOptions{})
	if err != nil {
		b.Fatal(err)
	}
	newDoc, err := openapi.ParseAndUpgrade(syntheticBenchSpec(110), openapi.UpgradeOptions{})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		rep := openapi.Diff(oldDoc, newDoc)
		if len(rep.Changes) == 0 {
			b.Fatal("expected diff changes")
		}
	}
}

func BenchmarkFilter(b *testing.B) {
	doc, err := openapi.ParseAndUpgrade(syntheticBenchSpec(200), openapi.UpgradeOptions{})
	if err != nil {
		b.Fatal(err)
	}
	allow := []string{"getItem0", "createItem1", "getItem2", "createItem3", "getItem4"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := openapi.Filter(doc, allow, false); err != nil {
			b.Fatal(err)
		}
	}
}
