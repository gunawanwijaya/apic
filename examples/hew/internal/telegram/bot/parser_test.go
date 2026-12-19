package bot_test

import (
	"testing"

	"github.com/gunawanwijaya/apic/examples/hew/internal/telegram/bot"
)

func TestCompileShardedSpec(t *testing.T) {
	bundle := &bot.Bundle{
		Changelog: "### 2026\n#### November 22, 2026\n##### Bot API 10.5\n",
		Types: map[string]string{
			"inputfile": "# InputFile\n\nThis object represents the contents of a file to be uploaded.\n",
			"user": `# User
|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier|
|is_bot|Boolean|*True*, if bot|
|username|String|*Optional*. Bot username|
`,
			"message": `# Message
|Field|Type|Description|
|-----------|
|message_id|Integer|Unique message identifier|
|from|[User](/bots/api/types/user.md)|*Optional*. Sender of the message|
`,
			"chatmember": `# ChatMember
Currently, the following 2 types of chat members are supported:
- [ChatMemberOwner](/bots/api/types/chatmemberowner.md)
- [ChatMemberLeft](/bots/api/types/chatmemberleft.md)
`,
			"chatmemberowner": `# ChatMemberOwner
Represents a [chat member](/bots/api/types/chatmember.md) that owns the chat.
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
			"update": `# Update
|Field|Type|Description|
|-----------|
|update_id|Integer|The update's unique identifier|
|message|[Message](/bots/api/types/message.md)|*Optional*. New incoming message|
`,
		},
		Methods: map[string]string{
			"sendphoto": `# sendPhoto
Use this method to send photos. On success, the sent [Message](/bots/api/types/message.md) is returned.
|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat|
|photo|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Photo to send|
`,
			"editmessagetext": `# editMessageText
Use this method to edit text. On success, if the edited message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned.
|Parameter|Type|Required|Description|
|-----------|
|text|String|Yes|New text|
`,
		},
	}

	doc, err := bot.Compile(bundle)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if doc.Info.Version != "10.5" || doc.XReleaseDate != "November 22, 2026" {
		t.Fatalf("unexpected version/date: %s / %s", doc.Info.Version, doc.XReleaseDate)
	}

	cm := doc.Components.Schemas["ChatMember"]
	if cm.Discriminator == nil || cm.Discriminator.PropertyName != "status" {
		t.Fatalf("expected status discriminator on ChatMember, got %+v", cm.Discriminator)
	}
	if cm.Discriminator.Mapping["creator"] != "#/components/schemas/ChatMemberOwner" {
		t.Fatalf("unexpected discriminator mapping: %+v", cm.Discriminator.Mapping)
	}

	sp := doc.Paths["/sendPhoto"].Post
	if sp.XMultipart != "direct" {
		t.Fatalf("expected sendPhoto multipart=direct, got %q", sp.XMultipart)
	}
	if _, ok := sp.RequestBody.Content["multipart/form-data"]; !ok {
		t.Fatal("expected multipart/form-data content on sendPhoto")
	}

	em := doc.Paths["/editMessageText"].Post
	if len(em.Responses["200"].XUnwrapped.OneOf) != 2 {
		t.Fatalf("expected dual Message|bool OneOf return on editMessageText, got %+v", em.Responses["200"].XUnwrapped)
	}
	if doc.Webhooks["update"] == nil {
		t.Fatal("expected OpenAPI 3.1 update webhook")
	}
}
