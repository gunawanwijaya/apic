package golang_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestBackendCoverageMatrixE2E(t *testing.T) {
	t.Parallel()
	const rKey = "\x24ref"
	ref := func(p string) map[string]any { return map[string]any{rKey: p} }

	spec := map[string]any{
		"openapi": "3.2.1",
		"info":    map[string]any{"title": "Coverage Matrix", "version": "1.0.0"},
		"components": map[string]any{
			"mediaTypes": map[string]any{
				"JsonEcho": map[string]any{"schema": ref("#/components/schemas/EchoOut")},
			},
			"schemas": map[string]any{
				// Collides with built-in ProblemDetails to exercise allocProblemDetailsType suffixing
				"ProblemDetails": map[string]any{
					"type":       "object",
					"properties": map[string]any{"custom": map[string]any{"type": "string"}},
				},
				"InputFile": map[string]any{"type": "string", "format": "binary", "x-apic-kind": "file"},
				"IntLevel":  map[string]any{"type": "integer", "enum": []any{1, 2, 3}, "default": 2},
				"StrKind":   map[string]any{"type": "string", "enum": []any{"alpha", "beta"}, "default": "alpha"},
				// Mutual required value cycle to exercise createsValueCycle
				"CycleA": map[string]any{
					"type":       "object",
					"required":   []string{"b"},
					"properties": map[string]any{"b": ref("#/components/schemas/CycleB")},
				},
				"CycleB": map[string]any{
					"type":       "object",
					"required":   []string{"a"},
					"properties": map[string]any{"a": ref("#/components/schemas/CycleA")},
				},
				// Int-const discriminated union (detectIntConstUnion + intConstValue)
				"PacketV1": map[string]any{
					"type":     "object",
					"required": []string{"ver", "v1_msg"},
					"properties": map[string]any{
						"ver":    map[string]any{"type": "integer", "const": 1},
						"v1_msg": map[string]any{"type": "string"},
					},
				},
				"PacketOther": map[string]any{
					"type":     "object",
					"required": []string{"ver", "payload"},
					"properties": map[string]any{
						"ver":     map[string]any{"type": "integer"},
						"payload": map[string]any{"type": "string"},
					},
				},
				"PacketUnion": map[string]any{
					"oneOf": []any{ref("#/components/schemas/PacketV1"), ref("#/components/schemas/PacketOther")},
				},
				"PacketUnionRev": map[string]any{
					"oneOf": []any{ref("#/components/schemas/PacketOther"), ref("#/components/schemas/PacketV1")},
				},
				// Mixed union with defined []InputFile variant (populateDefinedVariants + allocDefinedVariant)
				"MediaNote": map[string]any{
					"type":       "object",
					"required":   []string{"kind", "text"},
					"properties": map[string]any{"kind": map[string]any{"type": "string", "const": "note"}, "text": map[string]any{"type": "string"}},
				},
				"MediaLink": map[string]any{
					"type":       "object",
					"required":   []string{"kind", "url"},
					"properties": map[string]any{"kind": map[string]any{"type": "string", "const": "link"}, "url": map[string]any{"type": "string"}},
				},
				"MediaBundle": map[string]any{
					"oneOf": []any{
						ref("#/components/schemas/MediaNote"),
						ref("#/components/schemas/MediaLink"),
						map[string]any{"type": "array", "items": ref("#/components/schemas/InputFile")},
						map[string]any{"type": "string", "format": "byte"},
					},
					"discriminator": map[string]any{
						"propertyName": "kind",
						"mapping": map[string]string{
							"note": "#/components/schemas/MediaNote",
							"link": "#/components/schemas/MediaLink",
						},
					},
				},
				"NestedMeta": map[string]any{
					"type":       "object",
					"required":   []string{"tag"},
					"properties": map[string]any{"tag": map[string]any{"type": "string"}},
				},
				"DefaultsBag": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"f_str":  map[string]any{"type": "string", "default": "hi"},
						"f_int":  map[string]any{"type": "integer", "default": 42},
						"f_flt":  map[string]any{"type": "number", "default": 3.5},
						"f_bool": map[string]any{"type": "boolean", "default": true},
						"f_date": map[string]any{"type": "string", "format": "date", "default": "2026-06-01"},
						"f_time": map[string]any{"type": "string", "format": "date-time", "default": "2026-06-01T12:00:00Z"},
						"f_byte": map[string]any{"type": "string", "format": "byte", "default": "YWJj"},
						"f_enum": ref("#/components/schemas/IntLevel"),
						"f_snum": ref("#/components/schemas/StrKind"),
					},
				},
				"RequiredQS": map[string]any{
					"type":     "object",
					"required": []string{"term"},
					"properties": map[string]any{
						"term": map[string]any{"type": "string"},
						"rate": map[string]any{"type": "number"},
						"lvl":  ref("#/components/schemas/IntLevel"),
					},
				},
				"EchoOut": map[string]any{
					"type":     "object",
					"required": []string{"ok", "summary"},
					"properties": map[string]any{
						"ok":      map[string]any{"type": "boolean"},
						"summary": map[string]any{"type": "string"},
						"pkt":     ref("#/components/schemas/PacketUnion"),
						"pkt_rev": ref("#/components/schemas/PacketUnionRev"),
						"bag":     ref("#/components/schemas/DefaultsBag"),
						"cycle":   ref("#/components/schemas/CycleA"),
						"prob":    ref("#/components/schemas/ProblemDetails"),
					},
				},
				"VendorErr": map[string]any{
					"type":       "object",
					"required":   []string{"vendor_code"},
					"properties": map[string]any{"vendor_code": map[string]any{"type": "string"}},
				},
			},
		},
		"paths": map[string]any{
			"/rich-form/{d}/{b}/{f}/{ok}/{lvl}": map[string]any{
				"post": map[string]any{
					// Omitted operationId exercises EffectiveOperationID fallback in backend
					"parameters": []any{
						map[string]any{"name": "d", "in": "path", "required": true, "schema": map[string]any{"type": "string", "format": "date"}},
						map[string]any{"name": "b", "in": "path", "required": true, "schema": map[string]any{"type": "string", "format": "byte"}},
						map[string]any{"name": "f", "in": "path", "required": true, "schema": map[string]any{"type": "number"}},
						map[string]any{"name": "ok", "in": "path", "required": true, "schema": map[string]any{"type": "boolean"}},
						map[string]any{"name": "lvl", "in": "path", "required": true, "schema": ref("#/components/schemas/IntLevel")},
						map[string]any{"name": "words", "in": "query", "style": "spaceDelimited", "schema": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}},
						map[string]any{"name": "hdr_b", "in": "header", "schema": map[string]any{"type": "string", "format": "byte"}},
						map[string]any{"name": "ck_d", "in": "cookie", "schema": map[string]any{"type": "string", "format": "date"}},
					},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/x-www-form-urlencoded": map[string]any{
								"schema": map[string]any{
									"type":     "object",
									"required": []string{"s", "i", "fl", "bl", "dt", "ts", "by", "se", "ie", "meta"},
									"properties": map[string]any{
										"s":      map[string]any{"type": "string"},
										"i":      map[string]any{"type": "integer"},
										"fl":     map[string]any{"type": "number"},
										"bl":     map[string]any{"type": "boolean"},
										"dt":     map[string]any{"type": "string", "format": "date"},
										"ts":     map[string]any{"type": "string", "format": "date-time"},
										"by":     map[string]any{"type": "string", "format": "byte"},
										"se":     ref("#/components/schemas/StrKind"),
										"ie":     ref("#/components/schemas/IntLevel"),
										"opt_fl": map[string]any{"type": "number"},
										"opt_bl": map[string]any{"type": "boolean"},
										"opt_dt": map[string]any{"type": "string", "format": "date"},
										"opt_se": ref("#/components/schemas/StrKind"),
										"opt_ie": ref("#/components/schemas/IntLevel"),
										"nums":   map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
										"enums":  map[string]any{"type": "array", "items": ref("#/components/schemas/StrKind")},
										"ienums": map[string]any{"type": "array", "items": ref("#/components/schemas/IntLevel")},
										"metas":  map[string]any{"type": "array", "items": ref("#/components/schemas/NestedMeta")},
										"meta":   ref("#/components/schemas/NestedMeta"),
										"opt_m":  ref("#/components/schemas/NestedMeta"),
										"labels": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}},
										"counts": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "integer"}},
									},
								},
							},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"headers": map[string]any{
								"X-Float": map[string]any{"required": true, "schema": map[string]any{"type": "number"}},
								"X-Bool":  map[string]any{"required": true, "schema": map[string]any{"type": "boolean"}},
								"X-Lvl":   map[string]any{"schema": ref("#/components/schemas/IntLevel")},
							},
							"content": map[string]any{
								"application/json": ref("#/components/mediaTypes/JsonEcho"),
							},
						},
						"418": map[string]any{
							"content": map[string]any{
								"application/vnd.acme.err+json": map[string]any{"schema": ref("#/components/schemas/VendorErr")},
							},
						},
						"5XX": map[string]any{
							"content": map[string]any{
								"application/problem+json": map[string]any{},
							},
						},
					},
				},
			},
			"/qs-variants": map[string]any{
				"get": map[string]any{
					"operationId": "qsRequired",
					"parameters": []any{
						map[string]any{
							"name":     "req_qs",
							"in":       "querystring",
							"required": true,
							"schema":   ref("#/components/schemas/RequiredQS"),
						},
					},
					"responses": map[string]any{"204": map[string]any{}},
				},
				"put": map[string]any{
					"operationId": "qsInline",
					"parameters": []any{
						map[string]any{
							"name":     "inline_qs",
							"in":       "querystring",
							"required": true,
							"content": map[string]any{
								"application/x-www-form-urlencoded": map[string]any{
									"schema": map[string]any{
										"type":       "object",
										"required":   []string{"k"},
										"properties": map[string]any{"k": map[string]any{"type": "string"}},
									},
								},
							},
						},
					},
					"responses": map[string]any{"204": map[string]any{}},
				},
				"delete": map[string]any{
					"operationId": "qsFreeForm",
					"parameters": []any{
						map[string]any{
							"name": "free_qs",
							"in":   "querystring",
							"content": map[string]any{
								"application/custom": map[string]any{
									"schema": map[string]any{"type": "object"},
								},
							},
						},
					},
					"responses": map[string]any{"204": map[string]any{}},
				},
			},
			"/rich-multipart": map[string]any{
				"post": map[string]any{
					"operationId": "uploadRich",
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"multipart/form-data": map[string]any{
								"schema": map[string]any{
									"type":     "object",
									"required": []string{"bundle", "i", "f", "b", "ts", "d", "raw"},
									"properties": map[string]any{
										"bundle":   ref("#/components/schemas/MediaBundle"),
										"opt_file": ref("#/components/schemas/InputFile"),
										"opt_u":    map[string]any{"oneOf": []any{ref("#/components/schemas/InputFile"), map[string]any{"type": "string"}}},
										"i":        map[string]any{"type": "integer"},
										"f":        map[string]any{"type": "number"},
										"opt_f":    map[string]any{"type": "number"},
										"b":        map[string]any{"type": "boolean"},
										"opt_b":    map[string]any{"type": "boolean"},
										"ts":       map[string]any{"type": "string", "format": "date-time"},
										"opt_ts":   map[string]any{"type": "string", "format": "date-time"},
										"d":        map[string]any{"type": "string", "format": "date"},
										"opt_d":    map[string]any{"type": "string", "format": "date"},
										"raw":      map[string]any{"type": "string", "format": "byte"},
									},
								},
							},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{"content": map[string]any{"application/pdf": map[string]any{}}},
					},
				},
			},
		},
	}

	raw, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("marshal spec: %v", err)
	}
	doc, err := openapi.ParseAndUpgrade(raw, openapi.UpgradeOptions{})
	if err != nil {
		t.Fatalf("ParseAndUpgrade: %v", err)
	}
	code, err := golang.Generate(doc, golang.Options{Package: "covsdk"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/covsdk\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "sdk_gen.go"), code, 0o644)

	harness := `package covsdk

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestCoverageMatrixRoundTrip(t *testing.T) {
	t.Parallel()
	day := Date{Time: time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)}
	now := time.Date(2026, 11, 29, 15, 4, 5, 0, time.UTC)

	srv := NewServer().
		PostRichFormByDByBByFByOkByLvl(func(ctx context.Context, req PostRichFormByDByBByFByOkByLvlRequest) (PostRichFormByDByBByFByOkByLvlResponse, error) {
			if req.S == "teapot" {
				return PostRichFormByDByBByFByOkByLvlResponse{}, NewStatusError(http.StatusTeapot, VendorErr{VendorCode: "BREW"})
			}
			if req.S == "503" {
				title := "Down"
				return PostRichFormByDByBByFByOkByLvlResponse{}, NewProblemError(http.StatusServiceUnavailable, ProblemDetails2{Title: &title})
			}
			if req.D.String() != "2026-11-29" || string(req.B) != "sig" || req.F != 2.5 || !req.Ok || req.Lvl != IntLevelVal2 {
				t.Errorf("path params mismatch: %+v", req)
			}
			if !reflect.DeepEqual(req.Words, []string{"one", "two"}) {
				t.Errorf("spaceDelimited words = %v", req.Words)
			}
			if string(req.HdrB) != "hdr" || req.CkD == nil || req.CkD.String() != "2026-11-29" {
				t.Errorf("hdr/cookie mismatch: %q %v", req.HdrB, req.CkD)
			}
			if req.Meta.Tag != "m1" || len(req.Metas) != 1 || req.Labels["k"] != "v" || req.Counts["c"] != 9 {
				t.Errorf("form complex fields mismatch: %+v", req)
			}
			lvl := IntLevelVal3
			return PostRichFormByDByBByFByOkByLvlResponse{
				EchoOut: EchoOut{
					Ok:      true,
					Summary: req.S,
					Pkt:     &PacketUnion{Value: PacketV1{Ver: 1, V1Msg: "hello"}},
					PktRev:  &PacketUnionRev{Value: PacketOther{Ver: 2, Payload: "world"}},
					Bag:     &DefaultsBag{},
				},
				XFloat: 9.25,
				XBool:  true,
				XLvl:   &lvl,
			}, nil
		}).
		QsRequired(func(ctx context.Context, req QsRequiredRequest) (QsRequiredResponse, error) {
			if req.ReqQs.Term != "go" {
				t.Errorf("req_qs term = %q", req.ReqQs.Term)
			}
			return QsRequiredResponse{}, nil
		}).
		QsInline(func(ctx context.Context, req QsInlineRequest) (QsInlineResponse, error) {
			if req.K != "val" {
				t.Errorf("inline qs k = %q", req.K)
			}
			return QsInlineResponse{}, nil
		}).
		QsFreeForm(func(ctx context.Context, req QsFreeFormRequest) (QsFreeFormResponse, error) {
			if req.FreeQs["foo"] != "bar" {
				t.Errorf("free_qs = %v", req.FreeQs)
			}
			return QsFreeFormResponse{}, nil
		}).
		UploadRich(func(ctx context.Context, req UploadRichRequest) (UploadRichResponse, error) {
			files, ok := req.Bundle.Value.(MediaBundleInputFileSlice)
			if !ok || len(files) != 1 {
				t.Fatalf("expected MediaBundleInputFileSlice len 1, got %#v", req.Bundle.Value)
			}
			data, err := io.ReadAll(files[0])
			if err != nil || string(data) != "PDF_IN" {
				t.Fatalf("defined variant upload read: %q err=%v", data, err)
			}
			if req.I != 7 || req.F != 1.5 || !req.B || req.D.String() != "2026-11-29" || string(req.Raw) != "raw" {
				t.Errorf("multipart scalar decode mismatch: %+v", req)
			}
			return UploadRichResponse{
				Body:        io.NopCloser(bytes.NewReader([]byte("%PDF-1.7"))),
				ContentType: "application/pdf",
			}, nil
		})

	ts := httptest.NewServer(srv)
	defer ts.Close()
	cli := NewClient(ts.Client())
	cli.BaseURL = ts.URL
	ctx := context.Background()

	optF := 4.5
	optB := true
	optSE := StrKindBeta
	optIE := IntLevelVal3
	res, err := cli.PostRichFormByDByBByFByOkByLvl(ctx, PostRichFormByDByBByFByOkByLvlRequest{
		D:      day,
		B:      []byte("sig"),
		F:      2.5,
		Ok:     true,
		Lvl:    IntLevelVal2,
		Words:  []string{"one", "two"},
		HdrB:   []byte("hdr"),
		CkD:    &day,
		S:      "go",
		I:      10,
		Fl:     1.25,
		Bl:     true,
		Dt:     day,
		Ts:     now,
		By:     []byte("bytes"),
		Se:     StrKindAlpha,
		Ie:     IntLevelVal1,
		OptFl:  &optF,
		OptBl:  &optB,
		OptDt:  &day,
		OptSe:  &optSE,
		OptIe:  &optIE,
		Nums:   []int64{1, 2},
		Enums:  []StrKind{StrKindAlpha},
		Ienums: []IntLevel{IntLevelVal2},
		Metas:  []NestedMeta{{Tag: "m0"}},
		Meta:   NestedMeta{Tag: "m1"},
		OptM:   &NestedMeta{Tag: "m2"},
		Labels: map[string]string{"k": "v"},
		Counts: map[string]int64{"c": 9},
	})
	if err != nil {
		t.Fatalf("PostRichForm: %v", err)
	}
	if res.XFloat != 9.25 || !res.XBool || res.XLvl == nil || *res.XLvl != IntLevelVal3 {
		t.Fatalf("resp headers mismatch: %+v", res)
	}
	if _, ok := res.Pkt.Value.(PacketV1); !ok {
		t.Fatalf("expected PacketV1, got %#v", res.Pkt.Value)
	}
	if _, ok := res.PktRev.Value.(PacketOther); !ok {
		t.Fatalf("expected PacketOther, got %#v", res.PktRev.Value)
	}
	if res.Bag.FStrOrDefault() != "hi" || res.Bag.FIntOrDefault() != 42 || res.Bag.FFltOrDefault() != 3.5 ||
		!res.Bag.FBoolOrDefault() || res.Bag.FDateOrDefault().String() != "2026-06-01" ||
		res.Bag.FTimeOrDefault().Year() != 2026 || string(res.Bag.FByteOrDefault()) != "abc" ||
		res.Bag.FEnumOrDefault() != IntLevelVal2 || res.Bag.FSnumOrDefault() != StrKindAlpha {
		t.Fatalf("DefaultsBag getters failed")
	}

	// Vendor +json error & ProblemDetails2 (collision-avoided) 5XX error
	_, err = cli.PostRichFormByDByBByFByOkByLvl(ctx, PostRichFormByDByBByFByOkByLvlRequest{D: day, B: []byte("a"), F: 1, Ok: true, Lvl: IntLevelVal1, S: "teapot"})
	var vErr *StatusError[VendorErr]
	if !errors.As(err, &vErr) || vErr.Body.VendorCode != "BREW" {
		t.Fatalf("expected VendorErr, got %#v", err)
	}
	_, err = cli.PostRichFormByDByBByFByOkByLvl(ctx, PostRichFormByDByBByFByOkByLvlRequest{D: day, B: []byte("a"), F: 1, Ok: true, Lvl: IntLevelVal1, S: "503"})
	var pErr *StatusError[ProblemDetails2]
	if !errors.As(err, &pErr) || pErr.StatusCode != 503 {
		t.Fatalf("expected ProblemDetails2 503, got %#v", err)
	}

	// QueryString variants
	if _, err := cli.QsRequired(ctx, QsRequiredRequest{ReqQs: RequiredQS{Term: "go"}}); err != nil {
		t.Fatalf("QsRequired: %v", err)
	}
	if _, err := cli.QsInline(ctx, QsInlineRequest{K: "val"}); err != nil {
		t.Fatalf("QsInline: %v", err)
	}
	if _, err := cli.QsFreeForm(ctx, QsFreeFormRequest{FreeQs: map[string]string{"foo": "bar"}}); err != nil {
		t.Fatalf("QsFreeForm: %v", err)
	}

	// Rich multipart with defined-variant []InputFile + all scalar decoders + PDF binary response
	pdfResp, err := cli.UploadRich(ctx, UploadRichRequest{
		Bundle: MediaBundle{Value: MediaBundleInputFileSlice{{Filename: "in.pdf", Reader: bytes.NewReader([]byte("PDF_IN"))}}},
		I:      7,
		F:      1.5,
		OptF:   &optF,
		B:      true,
		OptB:   &optB,
		Ts:     now,
		OptTs:  &now,
		D:      day,
		OptD:   &day,
		Raw:    []byte("raw"),
	})
	if err != nil {
		t.Fatalf("UploadRich: %v", err)
	}
	defer pdfResp.Body.Close()
	pdfBytes, _ := io.ReadAll(pdfResp.Body)
	if string(pdfBytes) != "%PDF-1.7" {
		t.Fatalf("unexpected pdf response: %q", pdfBytes)
	}
}
`
	_ = os.WriteFile(filepath.Join(dir, "roundtrip_test.go"), []byte(harness), 0o644)

	cmd := exec.Command("go", "test", "-race", "-v", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("coverage matrix generated SDK test failed: %v\n%s", err, string(out))
	}
}
