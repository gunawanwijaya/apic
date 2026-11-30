// Package openapi defines the canonical OpenAPI 3.2.1 AST and implements
// multi-version transpilation, external $ref bundling, component resolution,
// operation tree-shaking, and semantic contract diffing.
//
// Pipeline stages:
//   - spec.go             : OpenAPI 3.2.1 AST types and deterministic property-order decoding.
//   - bundle.go / _io.go  : BaseDir-contained local $ref and atomic SHA-cached remote $ref bundler.
//   - upgrade*.go         : Swagger 2.0 and OpenAPI 3.0/3.1 to 3.2.1 upgrader (plus 3.1 clamping).
//   - resolve*.go         : Component $ref dereferencing and JSON Schema $defs hoisting.
//   - filter.go           : Transitive operationId and webhook reachability tree-shaker.
//   - diff*.go            : Breaking vs. non-breaking semantic OpenAPI contract comparator.
package openapi
