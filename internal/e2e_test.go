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
			"editmessagetext": `# editMessageText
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
	code, err := golang.Generate(doc, golang.Options{
		Package:    "tgbot",
		Components: map[string]bool{"types": true, "client": true, "webhook": true, "server": true},
	})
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
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type mockSrv struct {
	UnimplementedAPIServer
}

func (mockSrv) SendPhoto(_ context.Context, p SendPhotoParams) (*Message, error) {
	if !p.ChatID.IsText || p.ChatID.Str != "@golang" {
		return nil, &APIError{ErrorCode: 400, Description: "bad chat_id"}
	}
	if p.Photo.Filename != "ktp.png" || string(p.Photo.Data) != "PNGDATA" {
		return nil, &APIError{ErrorCode: 400, Description: "missing direct upload bytes"}
	}
	return &Message{MessageID: 42, Text: p.Caption}, nil
}

func (mockSrv) SendMediaGroup(_ context.Context, p SendMediaGroupParams) ([]Message, error) {
	item, ok := p.Media[0].Value.(InputMediaPhoto)
	if !ok || string(item.Media.Data) != "ALBUMBYTES" {
		return nil, &APIError{ErrorCode: 400, Description: "missing attach:// bytes"}
	}
	return []Message{ {MessageID: 101} }, nil
}

func (mockSrv) GetChatMember(_ context.Context, p GetChatMemberParams) (*ChatMember, error) {
	if p.UserID == 429 {
		retry := int64(7)
		return nil, &APIError{
			ErrorCode:   429,
			Description: "Too Many Requests",
			Parameters:  &ResponseParameters{RetryAfter: &retry},
		}
	}
	return &ChatMember{
		Value: ChatMemberOwner{User: User{ID: p.UserID, IsBot: false, FirstName: "Gunawan"}},
	}, nil
}

func (mockSrv) GetChatMemberCount(context.Context, GetChatMemberCountParams) (int64, error) {
	return 1337, nil
}

func (mockSrv) EditMessageText(_ context.Context, p EditMessageTextParams) (*MessageOrBool, error) {
	if p.Text == "inline" {
		return &MessageOrBool{Bool: new(true)}, nil
	}
	return &MessageOrBool{Message: &Message{MessageID: 9, Text: &p.Text}}, nil
}

func TestClientServerWebhookRoundTrip(t *testing.T) {
	ts := httptest.NewServer(NewServerHandler(mockSrv{}))
	defer ts.Close()

	cli := NewClient("123:TOKEN", WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	ctx := context.Background()

	// 1. Direct multipart InputFile upload
	msg, err := cli.SendPhoto(ctx, SendPhotoParams{
		ChatID:  StringID("@golang"),
		Photo:   FileFromBytes("ktp.png", []byte("PNGDATA")),
		Caption: new("hello"),
	})
	if err != nil || msg.MessageID != 42 || *msg.Text != "hello" {
		t.Fatalf("SendPhoto mismatch: msg=%+v err=%v", msg, err)
	}

	// 2. Nested attach://file_0 multipart hoisting
	msgs, err := cli.SendMediaGroup(ctx, SendMediaGroupParams{
		ChatID: Int64ID(99),
		Media: []InputMedia{
			{Value: InputMediaPhoto{Media: FileFromBytes("a.jpg", []byte("ALBUMBYTES"))}},
		},
	})
	if err != nil || len(msgs) != 1 || msgs[0].MessageID != 101 {
		t.Fatalf("SendMediaGroup mismatch: msgs=%+v err=%v", msgs, err)
	}

	// 3. Discriminated union + auto-tag injection + 429 APIError
	cm, err := cli.GetChatMember(ctx, GetChatMemberParams{ChatID: Int64ID(1), UserID: 7})
	if err != nil {
		t.Fatalf("GetChatMember: %v", err)
	}
	owner, ok := cm.Value.(ChatMemberOwner)
	if !ok || owner.Status != "creator" || owner.User.FirstName != "Gunawan" {
		t.Fatalf("unexpected union value: %#v", cm.Value)
	}

	_, err = cli.GetChatMember(ctx, GetChatMemberParams{ChatID: Int64ID(1), UserID: 429})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != 429 || apiErr.Parameters == nil || *apiErr.Parameters.RetryAfter != 7 {
		t.Fatalf("expected 429 APIError with retry_after=7, got %v", err)
	}

	// 4. Integer & dual Message|bool returns
	n, err := cli.GetChatMemberCount(ctx, GetChatMemberCountParams{ChatID: Int64ID(1)})
	if err != nil || n != 1337 {
		t.Fatalf("GetChatMemberCount: n=%d err=%v", n, err)
	}
	mb, err := cli.EditMessageText(ctx, EditMessageTextParams{Text: "inline"})
	if err != nil || mb.Bool == nil || !*mb.Bool {
		t.Fatalf("EditMessageText bool branch failed: %+v err=%v", mb, err)
	}

	// 5. Webhook constant-time secret verification + io.ReaderFrom
	var gotUpdateID int64
	wh := NewWebhookHandler("s3cr3t", func(_ context.Context, u *Update) error {
		gotUpdateID = u.UpdateID
		return nil
	})
	rec := httptest.NewRecorder()
	badReq := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString(` + "`" + `{"update_id":55}` + "`" + `))
	wh.ServeHTTP(rec, badReq)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on missing secret, got %d", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	okReq := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString(` + "`" + `{"update_id":55}` + "`" + `))
	okReq.Header.Set("X-Telegram-Bot-Api-Secret-Token", "s3cr3t")
	wh.ServeHTTP(rec2, okReq)
	if rec2.Code != http.StatusOK || gotUpdateID != 55 {
		t.Fatalf("webhook failed: code=%d update_id=%d", rec2.Code, gotUpdateID)
	}

	var directUpd Update
	if _, err := directUpd.ReadFrom(strings.NewReader(` + "`" + `{"update_id":88}` + "`" + `)); err != nil || directUpd.UpdateID != 88 {
		t.Fatalf("Update.ReadFrom failed: %+v err=%v", directUpd, err)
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

func TestTreeShakeAndSplitComponents(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/split\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for name, comp := range map[string]string{
		"types_gen.go":  "types",
		"client_gen.go": "client",
		"mock_gen.go":   "mock",
	} {
		code, err := golang.Generate(doc, golang.Options{
			Package:    "split",
			Components: map[string]bool{comp: true},
			Methods:    []string{"getMe"},
		})
		if err != nil {
			t.Fatalf("Generate %s: %v", comp, err)
		}
		if name == "types_gen.go" && bytes.Contains(code, []byte("UnusedType")) {
			t.Fatal("expected UnusedType to be tree-shaken by Methods filter")
		}
		if err := os.WriteFile(filepath.Join(tmp, name), code, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	testSrc := `package split_test

import (
	"context"
	"testing"

	"example.com/split"
)

func TestCrossPackageMock(t *testing.T) {
	var api split.APIClient = &split.MockClient{
		GetMeFunc: func(context.Context) (*split.User, error) {
			return &split.User{ID: 77}, nil
		},
	}
	u, err := api.GetMe(context.Background())
	if err != nil || u.ID != 77 {
		t.Fatalf("unexpected result: u=%+v err=%v", u, err)
	}
}
`
	if err := os.WriteFile(filepath.Join(tmp, "mock_test.go"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("split package go test failed: %v\n%s", err, string(out))
	}
}
