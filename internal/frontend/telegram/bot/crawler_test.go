package bot_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tgbot "github.com/gunawanwijaya/apic/internal/frontend/telegram/bot"
)

func TestLoadLocalAndRemote(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "api-changelog.md"), []byte("#### November 22, 2026\n##### Bot API 10.5\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(dir, "types"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "methods"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "types", "user.md"), []byte("# User\n|Field|Type|Description|\n|-----------|\n|id|Integer|ID|\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "methods", "getme.md"), []byte("# getMe\nReturns [User](/bots/api/types/user.md).\n"), 0o644)

	b, err := tgbot.Load(context.Background(), dir)
	if err != nil {
		t.Fatalf("Load local: %v", err)
	}
	if b.SHA256() == "" {
		t.Fatal("expected non-empty SHA256")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bots/api.md":
			_, _ = w.Write([]byte("[getMe](/bots/api/methods/getme.md)\n"))
		case "/bots/api/methods/getme.md":
			_, _ = w.Write([]byte("# getMe\nReturns [User](/bots/api/types/user.md).\n"))
		case "/bots/api/types/user.md":
			_, _ = w.Write([]byte("# User\n|Field|Type|Description|\n|-----------|\n|id|Integer|ID|\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rb, err := tgbot.Load(context.Background(), srv.URL+"/bots/api.md")
	if err != nil {
		t.Fatalf("Load remote: %v", err)
	}
	if len(rb.Types) != 1 || len(rb.Methods) != 1 {
		t.Fatalf("unexpected remote bundle: %+v", rb)
	}

	if _, err := tgbot.Load(context.Background(), filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected error for missing local directory")
	}
	if !strings.Contains(b.Changelog, "10.5") {
		t.Fatalf("unexpected changelog: %s", b.Changelog)
	}
}
