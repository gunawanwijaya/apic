package bot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Bundle holds raw sharded Markdown pages before parsing.
type Bundle struct {
	Changelog string
	Types     map[string]string // slug -> markdown
	Methods   map[string]string // slug -> markdown
}

func (b *Bundle) SHA256() string {
	h := sha256.New()
	h.Write([]byte(b.Changelog))

	writeMap := func(prefix string, m map[string]string) {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			h.Write([]byte(prefix + ":" + k + "\n"))
			h.Write([]byte(m[k]))
		}
	}
	writeMap("type", b.Types)
	writeMap("method", b.Methods)
	return hex.EncodeToString(h.Sum(nil))
}

var shardLinkRe = regexp.MustCompile(`/bots/api/(types|methods)/([a-z0-9_]+)\.md`)

// Load fetches a Bundle from an upstream URL, a single Markdown file (e.g. api@YYMMDD.md), or a local shard directory.
func Load(ctx context.Context, input string) (*Bundle, error) {
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		return fetchRemote(ctx, input)
	}
	if fi, err := os.Stat(input); err == nil && !fi.IsDir() {
		raw, rErr := os.ReadFile(input)
		if rErr != nil {
			return nil, rErr
		}
		return ParseSnapshotMarkdown(string(raw))
	}
	return loadLocalDir(input)
}

func loadLocalDir(dir string) (*Bundle, error) {
	b := &Bundle{
		Types:   make(map[string]string),
		Methods: make(map[string]string),
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "api-changelog.md")); err == nil {
		b.Changelog = string(raw)
	}
	readSub := func(sub string, dst map[string]string) error {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(dir, sub, e.Name()))
			if err != nil {
				return err
			}
			slug := strings.TrimSuffix(strings.ToLower(e.Name()), ".md")
			dst[slug] = string(raw)
		}
		return nil
	}
	if err := readSub("types", b.Types); err != nil {
		return nil, fmt.Errorf("read local types: %w", err)
	}
	if err := readSub("methods", b.Methods); err != nil {
		return nil, fmt.Errorf("read local methods: %w", err)
	}
	return b, nil
}

func fetchRemote(ctx context.Context, seedURL string) (*Bundle, error) {
	u, err := url.Parse(seedURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", seedURL, err)
	}
	base := u.Scheme + "://" + u.Host

	client := &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        64,
			MaxIdleConnsPerHost: 32,
			IdleConnTimeout:     30 * time.Second,
		},
	}

	const maxAttempts = 5
	get := func(path string) (string, error) {
		var lastErr error
		backoff := 200 * time.Millisecond
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
			if err != nil {
				return "", err
			}
			req.Header.Set("User-Agent", "apic/0.2 (+https://github.com/gunawanwijaya/apic)")
			resp, err := client.Do(req)
			if err == nil {
				body, readErr := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK && readErr == nil {
					return string(body), nil
				}
				if readErr != nil {
					lastErr = fmt.Errorf("GET %s: %w", path, readErr)
				} else {
					lastErr = fmt.Errorf("GET %s: HTTP %d", path, resp.StatusCode)
				}
				if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
					return "", lastErr
				}
				if ra, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && ra > 0 {
					backoff = max(backoff, time.Duration(ra)*time.Second)
				}
			} else {
				lastErr = fmt.Errorf("GET %s: %w", path, err)
			}

			if attempt == maxAttempts {
				break
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(backoff):
				backoff *= 2
			}
		}
		return "", lastErr
	}

	b := &Bundle{
		Types:   make(map[string]string),
		Methods: make(map[string]string),
	}

	// 1. Seed discovery from index documents + changelog
	seeds := []string{
		"/llms.txt",
		"/bots/api.md",
		"/bots/api/types.md",
		"/bots/api/rich-messages.md",
		"/bots/api/formatting.md",
	}
	if ch, err := get("/bots/api-changelog.md"); err == nil {
		b.Changelog = ch
	}

	type target struct {
		kind string // "types" or "methods"
		slug string
	}
	seen := make(map[target]bool)
	var queue []target

	enqueue := func(text string) {
		for _, m := range shardLinkRe.FindAllStringSubmatch(text, -1) {
			t := target{kind: m[1], slug: m[2]}
			if !seen[t] {
				seen[t] = true
				queue = append(queue, t)
			}
		}
	}

	for _, s := range seeds {
		if body, err := get(s); err == nil {
			enqueue(body)
		}
	}
	if len(queue) == 0 {
		return nil, fmt.Errorf("zero Bot API shard links discovered from %s", base)
	}

	// 2. Transitive BFS fetch using bounded 10-goroutine worker pool
	var mu sync.Mutex
	for len(queue) > 0 {
		batch := queue
		queue = nil

		jobs := make(chan target, len(batch))
		for _, item := range batch {
			jobs <- item
		}
		close(jobs)

		var wg sync.WaitGroup
		var firstErr error
		workers := 10
		if len(batch) < workers {
			workers = len(batch)
		}
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for item := range jobs {
					path := fmt.Sprintf("/bots/api/%s/%s.md", item.kind, item.slug)
					body, err := get(path)
					mu.Lock()
					if err != nil {
						if firstErr == nil {
							firstErr = err
						}
						mu.Unlock()
						continue
					}
					if item.kind == "types" {
						b.Types[item.slug] = body
					} else {
						b.Methods[item.slug] = body
					}
					enqueue(body)
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		if firstErr != nil {
			return nil, firstErr
		}
	}

	return b, nil
}
