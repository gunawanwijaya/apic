package internal_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestEndToEndGeneratedSDK(t *testing.T) {
	envelopeWrap := func(res *openapi.Schema) *openapi.Response {
		return &openapi.Response{
			Description: "ok",
			Content: map[string]*openapi.MediaType{
				"application/json": {
					Schema: &openapi.Schema{
						Type:     "object",
						Required: []string{"ok"},
						Properties: map[string]*openapi.Schema{
							"ok":          {Type: "boolean"},
							"result":      res,
							"error_code":  {Type: "integer", Format: "int32"},
							"description": {Type: "string"},
						},
					},
				},
			},
			XUnwrapped: res,
		}
	}
	chatIDSchema := &openapi.Schema{
		OneOf: []*openapi.Schema{{Type: "integer", Format: "int64"}, {Type: "string"}},
	}
	fileOrStr := &openapi.Schema{
		OneOf: []*openapi.Schema{{Ref: "#/components/schemas/InputFile"}, {Type: "string"}},
	}

	doc := &openapi.Document{
		OpenAPI: openapi.Version32,
		Info:    openapi.Info{Title: "Telegram Bot API", Version: "10.5"},
		Servers: []openapi.Server{{
			URL:       "https://api.telegram.org/bot{token}",
			Variables: map[string]openapi.ServerVariable{"token": {Default: "123456:ABC-DEF"}},
		}},
		XEnvelope: &openapi.Envelope{
			OKField:          "ok",
			ResultField:      "result",
			ErrorCodeField:   "error_code",
			DescriptionField: "description",
			ParametersField:  "parameters",
			ParametersSchema: "ResponseParameters",
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"InputFile": {Type: "string", Format: "binary", XKind: "file"},
				"User": {
					Type:     "object",
					Required: []string{"id", "is_bot", "first_name"},
					Properties: map[string]*openapi.Schema{
						"id":         {Type: "integer", Format: "int64"},
						"is_bot":     {Type: "boolean"},
						"first_name": {Type: "string"},
					},
				},
				"ResponseParameters": {
					Type: "object",
					Properties: map[string]*openapi.Schema{
						"migrate_to_chat_id": {Type: "integer", Format: "int64"},
						"retry_after":        {Type: "integer", Format: "int64"},
					},
				},
				"Message": {
					Type:     "object",
					Required: []string{"message_id"},
					Properties: map[string]*openapi.Schema{
						"message_id":       {Type: "integer", Format: "int64"},
						"text":             {Type: "string"},
						"reply_to_message": {Ref: "#/components/schemas/Message"},
					},
				},
				"ChatMemberOwner": {
					Type:     "object",
					Required: []string{"status", "user"},
					Properties: map[string]*openapi.Schema{
						"status": {Type: "string", Const: "creator"},
						"user":   {Ref: "#/components/schemas/User"},
					},
				},
				"ChatMemberLeft": {
					Type:     "object",
					Required: []string{"status", "user"},
					Properties: map[string]*openapi.Schema{
						"status": {Type: "string", Const: "left"},
						"user":   {Ref: "#/components/schemas/User"},
					},
				},
				"ChatMember": {
					OneOf: []*openapi.Schema{
						{Ref: "#/components/schemas/ChatMemberOwner"},
						{Ref: "#/components/schemas/ChatMemberLeft"},
					},
					Discriminator: &openapi.Discriminator{
						PropertyName: "status",
						Mapping: map[string]string{
							"creator": "#/components/schemas/ChatMemberOwner",
							"left":    "#/components/schemas/ChatMemberLeft",
						},
					},
				},
				"InputMediaPhoto": {
					Type:     "object",
					Required: []string{"type", "media"},
					Properties: map[string]*openapi.Schema{
						"type":  {Type: "string", Const: "photo"},
						"media": fileOrStr,
					},
				},
				"InputMedia": {
					OneOf: []*openapi.Schema{{Ref: "#/components/schemas/InputMediaPhoto"}},
					Discriminator: &openapi.Discriminator{
						PropertyName: "type",
						Mapping:      map[string]string{"photo": "#/components/schemas/InputMediaPhoto"},
					},
				},
				"Update": {
					Type:     "object",
					Required: []string{"update_id"},
					Properties: map[string]*openapi.Schema{
						"update_id": {Type: "integer", Format: "int64"},
						"message":   {Ref: "#/components/schemas/Message"},
					},
				},
			},
		},
		Paths: map[string]*openapi.PathItem{
			"/sendPhoto": {
				Post: &openapi.Operation{
					OperationID: "sendPhoto",
					XMultipart:  "direct",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"multipart/form-data": {
								Schema: &openapi.Schema{
									Type:     "object",
									Required: []string{"chat_id", "photo"},
									Properties: map[string]*openapi.Schema{
										"chat_id": chatIDSchema,
										"photo":   fileOrStr,
										"caption": {Type: "string"},
									},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": envelopeWrap(&openapi.Schema{Ref: "#/components/schemas/Message"}),
					},
				},
			},
			"/sendMediaGroup": {
				Post: &openapi.Operation{
					OperationID: "sendMediaGroup",
					XMultipart:  "attach",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"multipart/form-data": {
								Schema: &openapi.Schema{
									Type:     "object",
									Required: []string{"chat_id", "media"},
									Properties: map[string]*openapi.Schema{
										"chat_id": chatIDSchema,
										"media":   {Type: "array", Items: &openapi.Schema{Ref: "#/components/schemas/InputMedia"}},
									},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": envelopeWrap(&openapi.Schema{Type: "array", Items: &openapi.Schema{Ref: "#/components/schemas/Message"}}),
					},
				},
			},
			"/getChatMember": {
				Post: &openapi.Operation{
					OperationID: "getChatMember",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"application/json": {
								Schema: &openapi.Schema{
									Type:     "object",
									Required: []string{"chat_id", "user_id"},
									Properties: map[string]*openapi.Schema{
										"chat_id": chatIDSchema,
										"user_id": {Type: "integer", Format: "int64"},
									},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": envelopeWrap(&openapi.Schema{Ref: "#/components/schemas/ChatMember"}),
					},
				},
			},
			"/getChatMemberCount": {
				Post: &openapi.Operation{
					OperationID: "getChatMemberCount",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"application/json": {
								Schema: &openapi.Schema{
									Type:       "object",
									Required:   []string{"chat_id"},
									Properties: map[string]*openapi.Schema{"chat_id": chatIDSchema},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": envelopeWrap(&openapi.Schema{Type: "integer", Format: "int64"}),
					},
				},
			},
			"/editmessagetext": {
				Post: &openapi.Operation{
					OperationID: "editmessagetext",
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"application/json": {
								Schema: &openapi.Schema{
									Type:       "object",
									Required:   []string{"text"},
									Properties: map[string]*openapi.Schema{"text": {Type: "string"}},
								},
							},
						},
					},
					Responses: map[string]*openapi.Response{
						"200": envelopeWrap(&openapi.Schema{
							OneOf: []*openapi.Schema{
								{Ref: "#/components/schemas/Message"},
								{Type: "boolean"},
							},
						}),
					},
				},
			},
		},
		Webhooks: map[string]*openapi.PathItem{
			"update": {
				Post: &openapi.Operation{
					OperationID: "handleWebhookUpdate",
					Parameters: []openapi.Parameter{{
						Name:   "X-Telegram-Bot-Api-Secret-Token",
						In:     "header",
						Schema: &openapi.Schema{Type: "string"},
					}},
					RequestBody: &openapi.RequestBody{
						Required: true,
						Content: map[string]*openapi.MediaType{
							"application/json": {Schema: &openapi.Schema{Ref: "#/components/schemas/Update"}},
						},
					},
					Responses: map[string]*openapi.Response{"200": {Description: "ok"}},
				},
			},
		},
	}
	code, err := golang.Generate(doc, golang.Options{Package: "tgbot"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/tgbot\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "tgbot_gen.go"), code, 0o644); err != nil {
		t.Fatal(err)
	}

	sdkTest := `package tgbot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientServerWebhookRoundTrip(t *testing.T) {
	var gotUpdateID int64

	// 0. Unwired endpoint returns 501 Not Implemented instead of 404
	unwiredTS := httptest.NewServer(NewServer(Handlers{}))
	defer unwiredTS.Close()
	unwiredHC := unwiredTS.Client()
	unwiredHC.Transport = ServerVarTransport{
		Base: unwiredHC.Transport,
		Vars: map[string]string{"token": "123:TOKEN"},
	}
	unwiredCli := NewClient(unwiredHC)
	unwiredCli.BaseURL = unwiredTS.URL + "/bot{token}"

	ctx := context.Background()
	_, err := unwiredCli.Editmessagetext(ctx, EditmessagetextRequest{Text: "unwired"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusNotImplemented {
		t.Fatalf("expected 501 Not Implemented, got %v", err)
	}

	srv := NewServer(Handlers{
		SendPhoto: func(ctx context.Context, req SendPhotoRequest) (SendPhotoResponse, error) {
			if ServerAuthToken(ctx) != "123:TOKEN" {
				return SendPhotoResponse{}, &APIError{ErrorCode: 401, Description: "bad token"}
			}
			if req.ChatID.String == nil || *req.ChatID.String != "@golang" {
				return SendPhotoResponse{}, &APIError{ErrorCode: 400, Description: "bad chat_id"}
			}
			if req.Photo.InputFile == nil || req.Photo.InputFile.Filename != "ktp.png" {
				return SendPhotoResponse{}, &APIError{ErrorCode: 400, Description: "missing InputFile"}
			}
			raw, _ := io.ReadAll(req.Photo.InputFile)
			if string(raw) != "PNGDATA" {
				return SendPhotoResponse{}, &APIError{ErrorCode: 400, Description: "missing direct upload bytes"}
			}
			return SendPhotoResponse{Message: Message{MessageID: 42, Text: req.Caption}}, nil
		},
		SendMediaGroup: func(_ context.Context, req SendMediaGroupRequest) (SendMediaGroupResponse, error) {
			item, ok := req.Media[0].Value.(InputMediaPhoto)
			if !ok || item.Media.InputFile == nil {
				return SendMediaGroupResponse{}, &APIError{ErrorCode: 400, Description: "missing attach:// InputFile"}
			}
			raw, _ := io.ReadAll(item.Media.InputFile)
			if string(raw) != "ALBUMBYTES" {
				return SendMediaGroupResponse{}, &APIError{ErrorCode: 400, Description: "missing attach:// bytes"}
			}
			return SendMediaGroupResponse{Result: []Message{{MessageID: 101}}}, nil
		},
		GetChatMember: func(_ context.Context, req GetChatMemberRequest) (GetChatMemberResponse, error) {
			if req.UserID == 429 {
				retry := int64(7)
				return GetChatMemberResponse{}, &APIError{
					ErrorCode:   429,
					Description: "Too Many Requests",
					Parameters:  &ResponseParameters{RetryAfter: &retry},
				}
			}
			return GetChatMemberResponse{
				ChatMember: ChatMember{
					Value: ChatMemberOwner{User: User{ID: req.UserID, IsBot: false, FirstName: "Gunawan"}},
				},
			}, nil
		},
		GetChatMemberCount: func(context.Context, GetChatMemberCountRequest) (GetChatMemberCountResponse, error) {
			return GetChatMemberCountResponse{Result: 1337}, nil
		},
		Editmessagetext: func(_ context.Context, req EditmessagetextRequest) (EditmessagetextResponse, error) {
			if req.Text == "inline" {
				return EditmessagetextResponse{MessageOrBool: MessageOrBool{Bool: new(true)}}, nil
			}
			return EditmessagetextResponse{MessageOrBool: MessageOrBool{Message: &Message{MessageID: 9, Text: &req.Text}}}, nil
		},
		WebhookSecret: "s3cr3t",
		Webhook: func(_ context.Context, u *Update) error {
			gotUpdateID = u.UpdateID
			return nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	hc := ts.Client()
	hc.Transport = ServerVarTransport{
		Base: hc.Transport,
		Vars: map[string]string{"token": "123:TOKEN"},
	}
	cli := NewClient(hc)
	cli.BaseURL = ts.URL + "/bot{token}"

	// 1. Direct multipart InputFile upload
	msg, err := cli.SendPhoto(ctx, SendPhotoRequest{
		ChatID:  Int64OrString{String: new("@golang")},
		Photo:   InputFileOrString{InputFile: &InputFile{Filename: "ktp.png", Reader: bytes.NewReader([]byte("PNGDATA"))}},
		Caption: new("hello"),
	})
	if err != nil || msg.MessageID != 42 || *msg.Text != "hello" {
		t.Fatalf("SendPhoto mismatch: msg=%+v err=%v", msg, err)
	}

	// 2. Nested attach://file_0 multipart hoisting
	msgs, err := cli.SendMediaGroup(ctx, SendMediaGroupRequest{
		ChatID: Int64OrString{Int64: new(int64(99))},
		Media: []InputMedia{
			{Value: InputMediaPhoto{
				Media: InputFileOrString{InputFile: &InputFile{Filename: "a.jpg", Reader: bytes.NewReader([]byte("ALBUMBYTES"))}},
			}},
		},
	})
	if err != nil || len(msgs.Result) != 1 || msgs.Result[0].MessageID != 101 {
		t.Fatalf("SendMediaGroup mismatch: msgs=%+v err=%v", msgs, err)
	}

	// 3. Discriminated union + auto-tag injection + 429 APIError
	cm, err := cli.GetChatMember(ctx, GetChatMemberRequest{ChatID: Int64OrString{Int64: new(int64(1))}, UserID: 7})
	if err != nil {
		t.Fatalf("GetChatMember: %v", err)
	}
	owner, ok := cm.Value.(ChatMemberOwner)
	if !ok || owner.Status != "creator" || owner.User.FirstName != "Gunawan" {
		t.Fatalf("unexpected union value: %#v", cm.Value)
	}

	_, err = cli.GetChatMember(ctx, GetChatMemberRequest{ChatID: Int64OrString{Int64: new(int64(1))}, UserID: 429})
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != 429 || apiErr.Parameters == nil || *apiErr.Parameters.RetryAfter != 7 {
		t.Fatalf("expected 429 APIError with retry_after=7, got %v", err)
	}

	// 4. Integer & dual Message|bool returns
	n, err := cli.GetChatMemberCount(ctx, GetChatMemberCountRequest{ChatID: Int64OrString{Int64: new(int64(1))}})
	if err != nil || n.Result != 1337 {
		t.Fatalf("GetChatMemberCount: n=%+v err=%v", n, err)
	}
	mb, err := cli.Editmessagetext(ctx, EditmessagetextRequest{Text: "inline"})
	if err != nil || mb.Bool == nil || !*mb.Bool {
		t.Fatalf("Editmessagetext bool branch failed: %+v err=%v", mb, err)
	}

	// 5. Webhook constant-time secret verification on Server
	rec := httptest.NewRecorder()
	badReq := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString(` + "`" + `{"update_id":55}` + "`" + `))
	srv.ServeHTTP(rec, badReq)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on missing secret, got %d", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	okReq := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString(` + "`" + `{"update_id":55}` + "`" + `))
	okReq.Header.Set("X-Telegram-Bot-Api-Secret-Token", "s3cr3t")
	srv.ServeHTTP(rec2, okReq)
	if rec2.Code != http.StatusOK || gotUpdateID != 55 {
		t.Fatalf("webhook failed: code=%d update_id=%d", rec2.Code, gotUpdateID)
	}

	var directUpd Update
	if err := json.Unmarshal([]byte(` + "`" + `{"update_id":88}` + "`" + `), &directUpd); err != nil || directUpd.UpdateID != 88 {
		t.Fatalf("json.Unmarshal Update failed: %+v err=%v", directUpd, err)
	}
}
`
	if err := os.WriteFile(filepath.Join(tmp, "tgbot_test.go"), []byte(sdkTest), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "test", "-race", "-v", "./...")
	cmd.Dir = tmp
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated SDK go test failed: %v\n%s", err, string(out))
	}
}

func TestTreeShakeAndComponentModes(t *testing.T) {
	wrapResp := func(ref string) *openapi.Response {
		s := &openapi.Schema{Ref: ref}
		return &openapi.Response{
			Description: "ok",
			Content: map[string]*openapi.MediaType{
				"application/json": {
					Schema: &openapi.Schema{
						Type:     "object",
						Required: []string{"ok"},
						Properties: map[string]*openapi.Schema{
							"ok":          {Type: "boolean"},
							"result":      s,
							"error_code":  {Type: "integer", Format: "int32"},
							"description": {Type: "string"},
						},
					},
				},
			},
			XUnwrapped: s,
		}
	}
	doc := &openapi.Document{
		OpenAPI: openapi.Version32,
		Info:    openapi.Info{Title: "Modes", Version: "10.5"},
		Servers: []openapi.Server{{
			URL:       "https://api.telegram.org/bot{token}",
			Variables: map[string]openapi.ServerVariable{"token": {Default: "tok"}},
		}},
		XEnvelope: &openapi.Envelope{
			OKField:          "ok",
			ResultField:      "result",
			ErrorCodeField:   "error_code",
			DescriptionField: "description",
		},
		Components: &openapi.Components{
			Schemas: map[string]*openapi.Schema{
				"InputFile":  {Type: "string", Format: "binary", XKind: "file"},
				"User":       {Type: "object", Required: []string{"id"}, Properties: map[string]*openapi.Schema{"id": {Type: "integer", Format: "int64"}}},
				"UnusedType": {Type: "object", Properties: map[string]*openapi.Schema{"ghost": {Type: "string"}}},
			},
		},
		Paths: map[string]*openapi.PathItem{
			"/getMe":      {Post: &openapi.Operation{OperationID: "getMe", Responses: map[string]*openapi.Response{"200": wrapResp("#/components/schemas/User")}}},
			"/unusedCall": {Post: &openapi.Operation{OperationID: "unusedCall", Responses: map[string]*openapi.Response{"200": wrapResp("#/components/schemas/UnusedType")}}},
		},
	}

	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/modes\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	modes := map[string]map[string]bool{
		"contract":   {"none": true},
		"clientonly": {"client": true},
		"serveronly": {"server": true},
	}

	for pkg, comps := range modes {
		code, err := golang.Generate(doc, golang.Options{
			Package:    pkg,
			Components: comps,
			Methods:    []string{"getMe"},
		})
		if err != nil {
			t.Fatalf("Generate %s: %v", pkg, err)
		}
		if bytes.Contains(code, []byte("UnusedType")) {
			t.Fatalf("%s: expected UnusedType to be tree-shaken by Methods filter", pkg)
		}
		if bytes.Contains(code, []byte("InputFile")) || bytes.Contains(code, []byte("mime/multipart")) {
			t.Fatalf("%s: expected InputFile and multipart to be pruned when unused", pkg)
		}
		dir := filepath.Join(tmp, pkg)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, pkg+"_gen.go"), code, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	testSrc := `package modes_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"example.com/modes/clientonly"
	"example.com/modes/contract"
	"example.com/modes/serveronly"
)

type stubContract struct{}

func (stubContract) GetMe(context.Context, contract.GetMeRequest) (contract.GetMeResponse, error) {
	return contract.GetMeResponse{User: contract.User{ID: 77}}, nil
}

func TestModesCompileAndInteroperate(t *testing.T) {
	var api contract.API = stubContract{}
	res, err := api.GetMe(context.Background(), contract.GetMeRequest{})
	if err != nil || res.ID != 77 {
		t.Fatalf("contract API failed: res=%+v err=%v", res, err)
	}

	srv := serveronly.NewServer(serveronly.Handlers{
		GetMe: func(context.Context, serveronly.GetMeRequest) (serveronly.GetMeResponse, error) {
			return serveronly.GetMeResponse{User: serveronly.User{ID: 99}}, nil
		},
	})
	ts := httptest.NewServer(srv)
	defer ts.Close()

	hc := ts.Client()
	hc.Transport = clientonly.ServerVarTransport{Base: hc.Transport, Vars: map[string]string{"token": "tok"}}
	cli := clientonly.NewClient(hc)
	cli.BaseURL = ts.URL + "/bot{token}"

	got, err := cli.GetMe(context.Background(), clientonly.GetMeRequest{})
	if err != nil || got.ID != 99 {
		t.Fatalf("client->server round-trip failed: got=%+v err=%v", got, err)
	}
}
`
	if err := os.WriteFile(filepath.Join(tmp, "modes_test.go"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("modes go test failed: %v\n%s", err, string(out))
	}
}
