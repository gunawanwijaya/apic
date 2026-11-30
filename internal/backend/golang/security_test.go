package golang_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gunawanwijaya/apic/internal/backend/golang"
	"github.com/gunawanwijaya/apic/internal/openapi"
)

func TestSecuritySchemesClientTransportsAndServerAuth(t *testing.T) {
	t.Parallel()
	rawSpec := `{
		"openapi": "3.1.0",
		"info": { "title": "Auth API", "version": "1.0.0" },
		"security": [
			{ "bearerAuth": [] },
			{ "headerKeyTransport": [] },
			{ "queryKey": [] },
			{ "cookieKey": [] }
		],
		"paths": {
			"/health": {
				"get": {
					"operationId": "health",
					"security": [],
					"responses": {
						"200": {
							"description": "OK",
							"content": { "application/json": { "schema": { "type": "string" } } }
						}
					}
				}
			},
			"/optional": {
				"get": {
					"operationId": "getOptional",
					"security": [{ "bearerAuth": [] }, {}],
					"responses": {
						"200": {
							"description": "Optional",
							"content": { "application/json": { "schema": { "type": "string" } } }
						}
					}
				}
			},
			"/unsupported": {
				"get": {
					"operationId": "getUnsupported",
					"security": [{ "mtlsAuth": [] }],
					"responses": {
						"200": {
							"description": "Unsupported fallback",
							"content": { "application/json": { "schema": { "type": "string" } } }
						}
					}
				}
			},
			"/me": {
				"get": {
					"operationId": "getMe",
					"responses": {
						"200": {
							"description": "Principal",
							"content": { "application/json": { "schema": { "type": "string" } } }
						}
					}
				}
			},
			"/admin": {
				"get": {
					"operationId": "getAdmin",
					"security": [{ "basicAuth": [] }],
					"responses": {
						"200": {
							"description": "Admin",
							"content": { "application/json": { "schema": { "type": "string" } } }
						}
					}
				}
			},
			"/oauth": {
				"get": {
					"operationId": "getOAuth",
					"security": [{ "oauth2Auth": ["read"] }, { "openIdAuth": [] }],
					"responses": {
						"200": {
							"description": "OAuth/OIDC",
							"content": { "application/json": { "schema": { "type": "string" } } }
						}
					}
				}
			}
		},
		"components": {
			"securitySchemes": {
				"bearerAuth":         { "type": "http", "scheme": "bearer" },
				"basicAuth":          { "type": "http", "scheme": "basic" },
				"oauth2Auth":         { "type": "oauth2" },
				"openIdAuth":         { "type": "openIdConnect", "openIdConnectUrl": "https://auth.example.com/.well-known/openid-configuration" },
				"headerKeyTransport": { "type": "apiKey", "in": "header", "name": "X-API-Key" },
				"queryKey":           { "type": "apiKey", "in": "query",  "name": "api_key" },
				"cookieKey":          { "type": "apiKey", "in": "cookie", "name": "session_id" },
				"badApiKey":          { "type": "apiKey", "in": "path",   "name": "bad" },
				"mtlsAuth":           { "type": "mutualTLS" }
			}
		}
	}`

	var doc openapi.Document
	if err := json.Unmarshal([]byte(rawSpec), &doc); err != nil {
		t.Fatalf("Unmarshal spec: %v", err)
	}
	doc.Components.SecuritySchemes["nilScheme"] = nil

	fullCode, err := golang.Generate(&doc, golang.Options{Package: "authapi"})
	if err != nil {
		t.Fatalf("Generate full: %v", err)
	}
	clientOnly, err := golang.Generate(&doc, golang.Options{Package: "clientonly", Components: map[string]bool{"client": true}})
	if err != nil {
		t.Fatalf("Generate client-only: %v", err)
	}
	serverOnly, err := golang.Generate(&doc, golang.Options{Package: "serveronly", Components: map[string]bool{"server": true}})
	if err != nil {
		t.Fatalf("Generate server-only: %v", err)
	}
	contractOnly, err := golang.Generate(&doc, golang.Options{Package: "contract", Components: map[string]bool{"none": true}})
	if err != nil {
		t.Fatalf("Generate contract-only: %v", err)
	}
	if strings.Contains(string(contractOnly), `"net/http"`) || strings.Contains(string(contractOnly), "AuthCredentials") {
		t.Fatalf("unexpected auth/http leak in contract-only")
	}

	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/authapi\n\ngo 1.26\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "authapi_gen.go"), fullCode, 0o644)
	for pkg, src := range map[string][]byte{
		"clientonly": clientOnly,
		"serveronly": serverOnly,
		"contract":   contractOnly,
	} {
		_ = os.MkdirAll(filepath.Join(tmp, pkg), 0o755)
		_ = os.WriteFile(filepath.Join(tmp, pkg, pkg+"_gen.go"), src, 0o644)
	}

	testSrc := `package authapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/authapi"
	_ "example.com/authapi/clientonly"
	_ "example.com/authapi/contract"
	_ "example.com/authapi/serveronly"
)

type principalKey struct{}

func TestSecuritySchemesRoundTrip(t *testing.T) {
	t.Parallel()
	srv := authapi.NewServer(authapi.Handlers{
		Auth: func(ctx context.Context, c authapi.AuthCredentials) (context.Context, error) {
			switch {
			case c.Oauth2Auth == "oa_tok":
				return context.WithValue(ctx, principalKey{}, "oauth2:"+c.OperationID), nil
			case c.OpenIDAuth == "oidc_tok":
				return context.WithValue(ctx, principalKey{}, "oidc:"+c.OperationID), nil
			case c.BearerAuth == "tok_123":
				return context.WithValue(ctx, principalKey{}, "bearer:"+c.OperationID), nil
			case c.HeaderKeyTransport == "hk_1":
				return context.WithValue(ctx, principalKey{}, "header:"+c.OperationID), nil
			case c.QueryKey == "qk_1":
				return context.WithValue(ctx, principalKey{}, "query:"+c.OperationID), nil
			case c.CookieKey == "ck_1":
				return context.WithValue(ctx, principalKey{}, "cookie:"+c.OperationID), nil
			case c.BasicAuthUsername == "root" && c.BasicAuthPassword == "s3cr3t":
				return context.WithValue(ctx, principalKey{}, "basic:"+c.OperationID), nil
			default:
				return nil, &authapi.APIError{ErrorCode: http.StatusUnauthorized, Description: "bad creds"}
			}
		},
		Health: func(_ context.Context, _ authapi.HealthRequest) (authapi.HealthResponse, error) {
			return authapi.HealthResponse{Result: "ok"}, nil
		},
		GetOptional: func(_ context.Context, _ authapi.GetOptionalRequest) (authapi.GetOptionalResponse, error) {
			return authapi.GetOptionalResponse{Result: "anon"}, nil
		},
		GetUnsupported: func(_ context.Context, _ authapi.GetUnsupportedRequest) (authapi.GetUnsupportedResponse, error) {
			return authapi.GetUnsupportedResponse{Result: "noop"}, nil
		},
		GetMe: func(ctx context.Context, _ authapi.GetMeRequest) (authapi.GetMeResponse, error) {
			p, _ := ctx.Value(principalKey{}).(string)
			return authapi.GetMeResponse{Result: p}, nil
		},
		GetAdmin: func(ctx context.Context, _ authapi.GetAdminRequest) (authapi.GetAdminResponse, error) {
			p, _ := ctx.Value(principalKey{}).(string)
			return authapi.GetAdminResponse{Result: p}, nil
		},
		GetOAuth: func(ctx context.Context, _ authapi.GetOAuthRequest) (authapi.GetOAuthResponse, error) {
			p, _ := ctx.Value(principalKey{}).(string)
			return authapi.GetOAuthResponse{Result: p}, nil
		},
	})

	ts := httptest.NewServer(srv)
	defer ts.Close()
	ctx := context.Background()
	baseRT := ts.Client().Transport

	newCli := func(rt http.RoundTripper) *authapi.Client {
		if rt == nil {
			rt = baseRT
		}
		c := authapi.NewClient(&http.Client{Transport: rt})
		c.BaseURL = ts.URL
		return c
	}

	if h, err := newCli(nil).Health(ctx, authapi.HealthRequest{}); err != nil || h.Result != "ok" {
		t.Fatalf("Health failed: %+v err=%v", h, err)
	}
	if o, err := newCli(nil).GetOptional(ctx, authapi.GetOptionalRequest{}); err != nil || o.Result != "anon" {
		t.Fatalf("GetOptional failed: %+v err=%v", o, err)
	}
	if u, err := newCli(nil).GetUnsupported(ctx, authapi.GetUnsupportedRequest{}); err != nil || u.Result != "noop" {
		t.Fatalf("GetUnsupported failed: %+v err=%v", u, err)
	}

	_, err := newCli(nil).GetMe(ctx, authapi.GetMeRequest{})
	var apiErr *authapi.APIError
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 APIError, got %v", err)
	}

	me, err := newCli(authapi.BearerAuthTransport{
		Base:      baseRT,
		TokenFunc: func(context.Context) (string, error) { return "tok_123", nil },
	}).GetMe(ctx, authapi.GetMeRequest{})
	if err != nil || me.Result != "bearer:getMe" {
		t.Fatalf("Bearer GetMe failed: %+v err=%v", me, err)
	}

	for _, tc := range []struct {
		rt   http.RoundTripper
		want string
	}{
		{authapi.HeaderKeyTransport{Base: baseRT, KeyFunc: func(context.Context) (string, error) { return "hk_1", nil }}, "header:getMe"},
		{authapi.QueryKeyTransport{Base: baseRT, Key: "qk_1"}, "query:getMe"},
		{authapi.CookieKeyTransport{Base: baseRT, Key: "ck_1"}, "cookie:getMe"},
	} {
		got, err := newCli(tc.rt).GetMe(ctx, authapi.GetMeRequest{})
		if err != nil || got.Result != tc.want {
			t.Fatalf("GetMe want %q, got %+v err=%v", tc.want, got, err)
		}
	}

	_, err = newCli(authapi.HeaderKeyTransport{Base: baseRT, Key: "hk_1"}).GetAdmin(ctx, authapi.GetAdminRequest{})
	if !errors.As(err, &apiErr) || apiErr.ErrorCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 when calling basicAuth route with apiKey, got %v", err)
	}
	adm, err := newCli(authapi.BasicAuthTransport{
		Base:            baseRT,
		CredentialsFunc: func(context.Context) (string, string, error) { return "root", "s3cr3t", nil },
	}).GetAdmin(ctx, authapi.GetAdminRequest{})
	if err != nil || adm.Result != "basic:getAdmin" {
		t.Fatalf("BasicAuth GetAdmin failed: %+v err=%v", adm, err)
	}

	oa, err := newCli(authapi.Oauth2AuthTransport{Base: baseRT, Token: "oa_tok"}).GetOAuth(ctx, authapi.GetOAuthRequest{})
	if err != nil || oa.Result != "oauth2:getOAuth" {
		t.Fatalf("OAuth2 GetOAuth failed: %+v err=%v", oa, err)
	}
	oidc, err := newCli(authapi.OpenIDAuthTransport{
		Base:      baseRT,
		TokenFunc: func(context.Context) (string, error) { return "oidc_tok", nil },
	}).GetOAuth(ctx, authapi.GetOAuthRequest{})
	if err != nil || oidc.Result != "oidc:getOAuth" {
		t.Fatalf("OIDC GetOAuth failed: %+v err=%v", oidc, err)
	}
}
`
	_ = os.WriteFile(filepath.Join(tmp, "security_test.go"), []byte(testSrc), 0o644)
	cmd := exec.Command("go", "test", "-race", "./...")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("security test failed: %v\n%s", err, string(out))
	}
}
