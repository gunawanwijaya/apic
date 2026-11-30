// Package apic documents the zero-dependency OpenAPI 2.0–3.2.1 transpiler and Go SDK compiler.
//
// Pin the compiler CLI in your module's go.mod tool stanza:
//
//	go get -tool github.com/gunawanwijaya/apic/cmd/apic@latest
//
// Normalize Swagger 2.0 or OpenAPI 3.0/3.1/3.2 JSON or YAML contracts (including
// BaseDir-contained local $ref shards) into canonical OpenAPI 3.2.1:
//
//	//go:generate go tool apic convert -to openapi@3.2 -in swagger.yaml -out openapi_gen.json
//
// Compile an OpenAPI 3.2.x contract into a single-file, stdlib-only Go SDK
// (types, symmetric API interface, Client, auth RoundTrippers, Server, and Webhooks):
//
//	//go:generate go tool apic generate -in openapi_gen.json -out sdk_gen.go -pkg sdk
//
// Or stream directly over Unix pipes without intermediate files:
//
//	apic convert -to openapi@3.2 -in swagger.yaml | apic generate -out sdk_gen.go -pkg sdk
package apic
