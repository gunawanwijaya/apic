// Package golang compiles normalized OpenAPI 3.1.0 specifications into formatted,
// zero-dependency Go source files without any vendor-specific assumptions.
//
// Architecture:
//   - generate.go         : Public Generate entrypoint, import pruning, and embedded template execution.
//   - emitter.go          : Cycle-safe OpenAPI 3.1 schema, union, server, and method ViewModel builder.
//   - naming.go           : Go initialisms and deterministic identifier helpers.
//   - templates/*.go.tmpl : Modular templates for types/API contract, client, server, and webhook emission.
package golang
