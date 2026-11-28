package golang_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestFormatsByteDateUUIDTextPlainAndDefaultsE2E(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.2.1",
		"info": { "title": "Formats & Text API", "version": "1.0.0" },
		"paths": {
			"/records/{id}": {
				"post": {
					"operationId": "createRecord",
					"parameters": [
						{ "name": "id", "in": "path", "required": true, "schema": { "type": "string", "format": "uuid" } },
						{ "name": "on_date", "in": "query", "schema": { "type": "string", "format": "date", "default": "2026-01-15" } },
						{ "name": "sig", "in": "query", "schema": { "type": "string", "format": "byte", "default": "ZGVmYXVsdA==" } },
						{ "name": "limit", "in": "query", "schema": { "type": "integer", "default": 25 } }
					],
					"requestBody": {
						"required": true,
						"content": {
							"application/json": {
								"schema": { "$ref": "#/components/schemas/RecordInput" }
							}
						}
					},
					"responses": {
						"201": {
							"description": "Created",
							"headers": {
								"X-Audit-Date": { "required": true, "schema": { "type": "string", "format": "date" } },
								"X-Checksum": { "schema": { "type": "string", "format": "byte" } }
							},
							"content": {
								"application/json": {
									"schema": { "$ref": "#/components/schemas/Record" }
								}
							}
						}
					}
				}
			},
			"/notes": {
				"post": {
					"operationId": "echoNote",
					"requestBody": {
						"required": true,
						"content": {
							"text/plain": {
								"schema": { "type": "string" }
							}
						}
					},
					"responses": {
						"200": {
							"description": "Echoed note",
							"headers": {
								"X-Echo-Date": { "schema": { "type": "string", "format": "date" } }
							},
							"content": {
								"text/plain": {
									"schema": { "type": "string" }
								}
							}
						}
					}
				}
			}
		},
		"components": {
			"schemas": {
				"Priority": {
					"type": "string",
					"enum": ["low", "normal", "high"],
					"default": "normal"
				},
				"RecordInput": {
					"type": "object",
					"required": ["born_on", "payload"],
					"properties": {
						"born_on": { "type": "string", "format": "date" },
						"payload": { "type": "string", "format": "byte" },
						"priority": { "$ref": "#/components/schemas/Priority" },
						"retries": { "type": "integer", "default": 3 },
						"active": { "type": "boolean", "default": true }
					}
				},
				"Record": {
					"type": "object",
					"required": ["id", "born_on", "payload", "priority"],
					"properties": {
						"id": { "type": "string", "format": "uuid" },
						"born_on": { "type": "string", "format": "date" },
						"payload": { "type": "string", "format": "byte" },
						"priority": { "$ref": "#/components/schemas/Priority" },
						"retries": { "type": "integer", "default": 3 }
					}
				}
			}
		}
	}`

	doc, err := openapi.ParseAndUpgrade([]byte(rawSpec), openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	code, err := golang.Generate(doc, golang.Options{Package: "fmtsdk"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	contractOnly, err := golang.Generate(doc, golang.Options{
		Package:    "contract",
		Components: map[string]bool{"none": true},
	})
	if err != nil {
		t.Fatalf("Generate contract-only: %v", err)
	}

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/fmtsdk\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "sdk_gen.go"), code, 0o644)
	_ = os.MkdirAll(filepath.Join(dir, "contract"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "contract", "contract_gen.go"), contractOnly, 0o644)

	harness := `package fmtsdk

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	_ "example.com/fmtsdk/contract"
)

func TestFormatsAndTextPlainRoundTrip(t *testing.T) {
	t.Parallel()
	var seenNoteCT string

	born := Date{Time: time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)}
	auditDate := Date{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}

	srv := NewServer().
		CreateRecord(func(ctx context.Context, req CreateRecordRequest) (CreateRecordResponse, error) {
			// Verify *OrDefault() helpers when caller omits optional params/fields
			if req.LimitOrDefault() != 25 {
				t.Errorf("LimitOrDefault = %d, want 25", req.LimitOrDefault())
			}
			if req.OnDateOrDefault().String() != "2026-01-15" {
				t.Errorf("OnDateOrDefault = %q, want 2026-01-15", req.OnDateOrDefault().String())
			}
			if string(req.SigOrDefault()) != "default" {
				t.Errorf("SigOrDefault = %q, want default", string(req.SigOrDefault()))
			}
			if req.PriorityOrDefault() != PriorityNormal {
				t.Errorf("PriorityOrDefault = %q, want normal", req.PriorityOrDefault())
			}
			if req.RetriesOrDefault() != 3 || !req.ActiveOrDefault() {
				t.Errorf("Retries/Active defaults wrong: %d %v", req.RetriesOrDefault(), req.ActiveOrDefault())
			}
			return CreateRecordResponse{
				Record: Record{
					ID:       req.ID,
					BornOn:   req.BornOn,
					Payload:  append([]byte("echo:"), req.Payload...),
					Priority: req.PriorityOrDefault(),
				},
				XAuditDate: auditDate,
				XChecksum:  []byte{0xde, 0xad, 0xbe, 0xef},
			}, nil
		}).
		EchoNote(func(ctx context.Context, req EchoNoteRequest) (EchoNoteResponse, error) {
			return EchoNoteResponse{
				Result:    "ACK: " + req.Body,
				XEchoDate: &auditDate,
			}, nil
		})

	spy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/notes" {
			seenNoteCT = r.Header.Get("Content-Type")
		}
		srv.ServeHTTP(w, r)
	})

	ts := httptest.NewServer(spy)
	defer ts.Close()

	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL
	ctx := context.Background()

	rec, err := cli.CreateRecord(ctx, CreateRecordRequest{
		ID:      "550e8400-e29b-41d4-a716-446655440000",
		BornOn:  born,
		Payload: []byte("hello-bytes"),
	})
	if err != nil {
		t.Fatalf("CreateRecord: %v", err)
	}
	if rec.ID != "550e8400-e29b-41d4-a716-446655440000" || rec.BornOn.String() != "2026-11-29" {
		t.Fatalf("unexpected record: %+v", rec.Record)
	}
	if string(rec.Payload) != "echo:hello-bytes" {
		t.Fatalf("unexpected base64 payload: %q", string(rec.Payload))
	}
	if rec.RetriesOrDefault() != 3 {
		t.Fatalf("Record.RetriesOrDefault = %d, want 3", rec.RetriesOrDefault())
	}
	if rec.XAuditDate.String() != "2026-12-01" {
		t.Fatalf("unexpected XAuditDate: %q", rec.XAuditDate.String())
	}
	if !bytes.Equal(rec.XChecksum, []byte{0xde, 0xad, 0xbe, 0xef}) {
		t.Fatalf("unexpected XChecksum: %x", rec.XChecksum)
	}

	// Explicit query Date & []byte override defaults
	customDate := Date{Time: time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC)}
	var gotDate, gotSig string
	srv.CreateRecord(func(ctx context.Context, req CreateRecordRequest) (CreateRecordResponse, error) {
		gotDate = req.OnDateOrDefault().String()
		gotSig = string(req.SigOrDefault())
		return CreateRecordResponse{
			Record:     Record{ID: req.ID, BornOn: req.BornOn, Payload: req.Payload, Priority: PriorityHigh},
			XAuditDate: auditDate,
		}, nil
	})
	_, err = cli.CreateRecord(ctx, CreateRecordRequest{
		ID:      "550e8400-e29b-41d4-a716-446655440000",
		OnDate:  &customDate,
		Sig:     []byte("custom-sig"),
		BornOn:  born,
		Payload: []byte("ok"),
	})
	if err != nil || gotDate != "2026-07-04" || gotSig != "custom-sig" {
		t.Fatalf("explicit Date/byte query failed: err=%v date=%q sig=%q", err, gotDate, gotSig)
	}

	// text/plain request + response + response header
	note, err := cli.EchoNote(ctx, EchoNoteRequest{Body: "plain text line 1\nline 2"})
	if err != nil {
		t.Fatalf("EchoNote: %v", err)
	}
	if !strings.HasPrefix(seenNoteCT, "text/plain") {
		t.Fatalf("expected text/plain Content-Type, got %q", seenNoteCT)
	}
	if note.Result != "ACK: plain text line 1\nline 2" {
		t.Fatalf("unexpected text response: %q", note.Result)
	}
	if note.XEchoDate == nil || note.XEchoDate.String() != "2026-12-01" {
		t.Fatalf("unexpected XEchoDate: %v", note.XEchoDate)
	}
}
`
	_ = os.WriteFile(filepath.Join(dir, "roundtrip_test.go"), []byte(harness), 0o644)

	cmd := exec.Command("go", "test", "-race", "-v", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated SDK test failed: %v\n%s", err, string(out))
	}
}
