// Package apic documents the zero-dependency OpenAPI/WSDL-to-OpenAPI 3.2.1
// transpiler and single-file Go SDK compiler.
//
// Pin the compiler CLI in your module's go.mod tool stanza:
//
//	go get -tool github.com/gunawanwijaya/apic/cmd/apic@latest
//
// Normalize Swagger 2.0, OpenAPI 3.0/3.1/3.2, or WSDL 1.1 / XSD 1.0 contracts
// into canonical OpenAPI 3.2.1. Compilation is strictly Sans-I/O; any external
// local or remote $ref/import requires an explicit -resolver executable (or
// WASM need/resume host resolver):
//
//	//go:generate go tool apic convert -to openapi@3.2 -in swagger.yaml -out openapi_gen.json
//	//go:generate go tool apic convert -to openapi@3.2 -in service.wsdl -out service_gen.json -resolver ./examples/resolver/resolve.sh
//
// Use -partial to emit partial output with unresolved references recorded in
// an optional dependency graph (-graph dag.json).
//
// Compile an OpenAPI 3.2.x contract into a single-file, stdlib-only Go SDK
// (types, symmetric API interface, Client, auth RoundTrippers, Server, and
// Webhooks), optionally pruning via -methods or selecting layers via -components:
//
//	//go:generate go tool apic generate -in openapi_gen.json -out sdk_gen.go -pkg sdk
//
// Or stream directly over Unix pipes without intermediate files:
//
//	apic convert -to openapi@3.2 < swagger.yaml | apic generate -out sdk_gen.go -pkg sdk
package apic
