package internal_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	tgbot "github.com/gunawanwijaya/apic/internal/frontend/telegram/bot"
)

func TestEndToEndGeneratedSDK(t *testing.T) {
	bundle := &tgbot.Bundle{
		Changelog: "#### November 22, 2026\n##### Bot API 10.5\n",
		Types: map[string]string{
			"inputfile": "# InputFile\nThis object represents the contents of a file to be uploaded.\n",
			"user": `# User
|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier|
|is_bot|Boolean|*True*, if bot|
|first_name|String|First name|
`,
			"responseparameters": `# ResponseParameters
|Field|Type|Description|
|-----------|
|migrate_to_chat_id|Integer|*Optional*. Chat migrated to|
|retry_after|Integer|*Optional*. Seconds to wait|
`,
			"message": `# Message
|Field|Type|Description|
|-----------|
|message_id|Integer|Unique message identifier|
|text|String|*Optional*. Text|
|reply_to_message|[Message](/bots/api/types/message.md)|*Optional*. Original message|
`,
			"chatmember": `# ChatMember
- [ChatMemberOwner](/bots/api/types/chatmemberowner.md)
- [ChatMemberLeft](/bots/api/types/chatmemberleft.md)
`,
			"chatmemberowner": `# ChatMemberOwner
|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "creator"|
|user|[User](/bots/api/types/user.md)|Information about the user|
`,
			"chatmemberleft": `# ChatMemberLeft
|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "left"|
|user|[User](/bots/api/types/user.md)|Information about the user|
`,
			"inputmedia": `# InputMedia
- [InputMediaPhoto](/bots/api/types/inputmediaphoto.md)
`,
			"inputmediaphoto": `# InputMediaPhoto
|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *photo*|
|media|[InputFile](/bots/api/types/inputfile.md) or String|File to send|
`,
			"update": `# Update
|Field|Type|Description|
|-----------|
|update_id|Integer|The update's unique identifier|
|message|[Message](/bots/api/types/message.md)|*Optional*. New incoming message|
`,
		},
		Methods: map[string]string{
			"sendphoto": `# sendPhoto
On success, the sent [Message](/bots/api/types/message.md) is returned.
|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Target chat|
|photo|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Photo to send|
|caption|String|Optional|Caption.\
\
Supports multiline table cells.|
`,
			"sendmediagroup": `# sendMediaGroup
On success, an Array of [Message](/bots/api/types/message.md) is returned.
|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Target chat|
|media|Array of [InputMedia](/bots/api/types/inputmedia.md)|Yes|Album items|
`,
			"getchatmember": `# getChatMember
Returns a [ChatMember](/bots/api/types/chatmember.md) object on success.
|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Target chat|
|user_id|Integer|Yes|Target user|
`,
			"getchatmembercount": `# getChatMemberCount
Use this method to get the number of members in a chat. Returns Integer on success.
|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Target chat|
`,
			"editmessagetext": `# editmessagetext
On success, if the edited message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned.
|Parameter|Type|Required|Description|
|-----------|
|text|String|Yes|New text|
`,
		},
	}

	doc, err := tgbot.Compile(bundle)
	if err != nil {
		t.Fatalf("Compile: %v", err)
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

	srv := NewServer().
		SendPhoto(func(ctx context.Context, req SendPhotoRequest) (SendPhotoResponse, error) {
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
		}).
		SendMediaGroup(func(_ context.Context, req SendMediaGroupRequest) (SendMediaGroupResponse, error) {
			item, ok := req.Media[0].Value.(InputMediaPhoto)
			if !ok || item.Media.InputFile == nil {
				return SendMediaGroupResponse{}, &APIError{ErrorCode: 400, Description: "missing attach:// InputFile"}
			}
			raw, _ := io.ReadAll(item.Media.InputFile)
			if string(raw) != "ALBUMBYTES" {
				return SendMediaGroupResponse{}, &APIError{ErrorCode: 400, Description: "missing attach:// bytes"}
			}
			return SendMediaGroupResponse{Result: []Message{{MessageID: 101}}}, nil
		}).
		GetChatMember(func(_ context.Context, req GetChatMemberRequest) (GetChatMemberResponse, error) {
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
		}).
		GetChatMemberCount(func(context.Context, GetChatMemberCountRequest) (GetChatMemberCountResponse, error) {
			return GetChatMemberCountResponse{Result: 1337}, nil
		}).
		Webhook("s3cr3t", func(_ context.Context, u *Update) error {
			gotUpdateID = u.UpdateID
			return nil
		})
	// Note: Editmessagetext is intentionally left unwired at first to verify 501 Not Implemented.

	ts := httptest.NewServer(srv)
	defer ts.Close()

	hc := ts.Client()
	hc.Transport = ServerVarTransport{
		Base: hc.Transport,
		Vars: map[string]string{"token": "123:TOKEN"},
	}
	cli := NewClient(hc)
	cli.BaseURL = ts.URL + "/bot{token}"
	ctx := context.Background()

	// 0. Unwired endpoint returns 501 Not Implemented instead of 404
	_, err := cli.Editmessagetext(ctx, EditmessagetextRequest{Text: "unwired"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusNotImplemented {
		t.Fatalf("expected 501 Not Implemented, got %v", err)
	}

	// Wire Editmessagetext dynamically
	srv.Editmessagetext(func(_ context.Context, req EditmessagetextRequest) (EditmessagetextResponse, error) {
		if req.Text == "inline" {
			return EditmessagetextResponse{MessageOrBool: MessageOrBool{Bool: new(true)}}, nil
		}
		return EditmessagetextResponse{MessageOrBool: MessageOrBool{Message: &Message{MessageID: 9, Text: &req.Text}}}, nil
	})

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
	bundle := &tgbot.Bundle{
		Changelog: "#### November 22, 2026\n##### Bot API 10.5\n",
		Types: map[string]string{
			"inputfile": "# InputFile\nFile upload.\n",
			"user":      "# User\n|Field|Type|Description|\n|-----------|\n|id|Integer|ID|\n",
			"unused":    "# UnusedType\n|Field|Type|Description|\n|-----------|\n| ghost | String | Should be tree-shaken |\n",
		},
		Methods: map[string]string{
			"getme":      "# getMe\nReturns [User](/bots/api/types/user.md).\n",
			"unusedcall": "# unusedCall\nReturns [UnusedType](/bots/api/types/unused.md).\n",
		},
	}

	doc, err := tgbot.Compile(bundle)
	if err != nil {
		t.Fatalf("Compile: %v", err)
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

	srv := serveronly.NewServer().GetMe(func(context.Context, serveronly.GetMeRequest) (serveronly.GetMeResponse, error) {
		return serveronly.GetMeResponse{User: serveronly.User{ID: 99}}, nil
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
