// Command resolver is a zero-dependency Go reference implementation of apic's
// external $ref/import resolver contract (<resolver> <target> -> stdout).
package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxRefBytes = 32 << 20

func main() {
	if len(os.Args) != 2 || strings.TrimSpace(os.Args[1]) == "" {
		fmt.Fprintf(os.Stderr, "usage: %s <ref-target>\n", os.Args[0])
		os.Exit(2)
	}
	payload, err := resolve(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := os.Stdout.Write(payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func resolve(target string) ([]byte, error) {
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return fetchHTTP(target)
	}
	if strings.Contains(target, "://") {
		return nil, fmt.Errorf("unsupported URI scheme in ref %q", target)
	}
	return readLocal(target)
}

func readLocal(target string) ([]byte, error) {
	if filepath.IsAbs(target) || strings.HasPrefix(target, "/") || strings.Contains(target, "\\") {
		return nil, fmt.Errorf("absolute or non-POSIX path ref %q is forbidden", target)
	}
	rootRaw := os.Getenv("RESOLVER_ROOT")
	if rootRaw == "" {
		rootRaw = "."
	}
	rootAbs, err := filepath.Abs(rootRaw)
	if err != nil {
		return nil, err
	}
	if realRoot, err := filepath.EvalSymlinks(rootAbs); err == nil {
		rootAbs = realRoot
	}
	baseSub := os.Getenv("RESOLVER_BASE")
	if baseSub == "" {
		baseSub = "."
	}
	cand := filepath.Clean(filepath.Join(rootAbs, filepath.FromSlash(baseSub), filepath.FromSlash(target)))
	realCand, err := filepath.EvalSymlinks(cand)
	if err != nil {
		return nil, fmt.Errorf("resolve local ref %q: %w", target, err)
	}
	rel, err := filepath.Rel(rootAbs, realCand)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("ref %q escapes RESOLVER_ROOT %q", target, rootAbs)
	}
	f, err := os.Open(realCand)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxRefBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxRefBytes {
		return nil, fmt.Errorf("ref %q exceeds %d bytes", target, maxRefBytes)
	}
	return data, nil
}

func fetchHTTP(rawURL string) ([]byte, error) {
	if os.Getenv("RESOLVER_ALLOW_HTTP") != "1" {
		return nil, fmt.Errorf("remote ref %q denied (set RESOLVER_ALLOW_HTTP=1)", rawURL)
	}
	cacheDir := strings.TrimSpace(os.Getenv("RESOLVER_CACHE_DIR"))
	refresh := os.Getenv("RESOLVER_REFRESH") == "1"
	var cachePath string
	if cacheDir != "" {
		sum := sha256.Sum256([]byte(rawURL))
		cachePath = filepath.Join(cacheDir, hex.EncodeToString(sum[:])+".body")
		if !refresh {
			if data, err := os.ReadFile(cachePath); err == nil {
				return data, nil
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if bearer := strings.TrimSpace(os.Getenv("BEARER_TOKEN")); bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	} else if basic := strings.TrimSpace(os.Getenv("BASIC_AUTH")); basic != "" {
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(basic)))
	}

	cli := &http.Client{Timeout: 30 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d for %q", resp.StatusCode, rawURL)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRefBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxRefBytes {
		return nil, fmt.Errorf("remote ref %q exceeds %d bytes", rawURL, maxRefBytes)
	}
	if cachePath != "" {
		if err := os.MkdirAll(cacheDir, 0o755); err != nil {
			return nil, err
		}
		tmp, err := os.CreateTemp(cacheDir, ".ref-*.tmp")
		if err != nil {
			return nil, err
		}
		tmpName := tmp.Name()
		_, wErr := tmp.Write(data)
		cErr := tmp.Close()
		if wErr != nil || cErr != nil {
			_ = os.Remove(tmpName)
			return nil, fmt.Errorf("write cache: %v %v", wErr, cErr)
		}
		if err := os.Chmod(tmpName, 0o600); err != nil {
			_ = os.Remove(tmpName)
			return nil, err
		}
		if err := os.Rename(tmpName, cachePath); err != nil {
			_ = os.Remove(tmpName)
			return nil, err
		}
	}
	return data, nil
}
