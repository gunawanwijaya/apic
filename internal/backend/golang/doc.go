// Package golang compiles normalized OpenAPI 3.2.1 documents into gofmt-formatted,
// zero-dependency single-file Go SDKs without vendor-specific runtime dependencies.
//
// Architecture:
//   - generate.go         : Public Generate entrypoint, import pruning, and embedded template execution.
//   - views.go            : Template ViewModel structs and parameter formatting helpers.
//   - spec_views.go       : Server URL variable and response envelope ViewModel builders.
//   - inspect.go          : Compile-time client/server helper reachability flags.
//   - emitter.go          : Emitter state, cycle detection, and shared schema/parameter helpers.
//   - build.go            : Top-level schema, struct/allOf, enum, union, and request-body builders.
//   - schemas.go          : Type resolution, inline oneOf/anyOf unions, and response type mapping.
//   - formats.go          : OpenAPI string/numeric format mappings (Date, time.Time, base64, UUID).
//   - methods.go          : Operation, webhook, response header, and streaming/binary builders.
//   - form.go             : Zero-reflect application/x-www-form-urlencoded and querystring codegen.
//   - multipart.go        : Compile-time file reachability and streaming io.Pipe multipart codegen.
//   - errors.go           : Typed 4xx/5xx/default StatusError[T] and RFC 9457 Problem Details builders.
//   - security.go         : HTTP Bearer/Basic, API key, OAuth2, and OpenID Connect auth ViewModels.
//   - naming.go           : Idiomatic Go initialisms and deterministic identifier helpers.
//   - templates/*.go.tmpl : Modular templates for types, API contract, client, server, auth, and webhooks.
package golang
