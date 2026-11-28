// Package golang compiles normalized OpenAPI 3.1.0 specifications into formatted,
// zero-dependency Go source files without any vendor-specific assumptions.
//
// Architecture:
//   - generate.go         : Public Generate entrypoint, import pruning, and embedded template execution.
//   - views.go            : Template ViewModel structs and parameter formatting helpers.
//   - emitter.go          : Emitter state, cycle detection, and shared schema/parameter helpers.
//   - build.go            : Top-level schema, struct/allOf, enum, union, and request-body builders.
//   - schemas.go          : Type resolution, inline oneOf/anyOf unions, and response type mapping.
//   - methods.go          : Server URL, envelope, webhook, operation, and streaming/binary builders.
//   - security.go         : OpenAPI securitySchemes transport and server authentication ViewModels.
//   - multipart.go        : Compile-time file reachability and zero-reflect multipart codec codegen.
//   - naming.go           : Go initialisms and deterministic identifier helpers.
//   - templates/*.go.tmpl : Modular templates for types/API contract, client, server, auth, and webhook emission.
package golang
