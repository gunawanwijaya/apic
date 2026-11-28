// Package apic documents the apic OpenAPI 2.0–3.2.1 and zero-dependency Go SDK compiler.
//
// Pin the compiler CLI via Go tool dependencies:
//
//	go get -tool github.com/gunawanwijaya/apic/cmd/apic@latest
//
// Compile upstream vendor documentation into a normalized OpenAPI 3.2.1 contract:
//
//	go tool apic spec -format telegram/bot -in https://core.telegram.org/bots/api.md -out openapi.json
//
// Upgrade Swagger 2.0 or OpenAPI 3.0/3.1 JSON/YAML contracts (including local $ref shards) to OpenAPI 3.2.1:
//
//	go tool apic upgrade -in swagger.yaml -out openapi.json
//
// Generate all-in-one, layer-split, or method-sliced Go SDKs from JSON or YAML via go:generate:
//
//	//go:generate go tool apic gen -in openapi.yaml -out sdk_gen.go -pkg sdk
//
// Gate breaking API changes in CI between two OpenAPI JSON/YAML contracts:
//
//	go tool apic diff -fail-on-breaking old_openapi.yaml new_openapi.yaml
package apic
