// Package apic documents the apic OpenAPI 3.1.0 and zero-dependency Go SDK compiler.
//
// Pin the compiler CLI via Go tool dependencies:
//
//	go get -tool github.com/gunawanwijaya/apic/cmd/apic@latest
//
// Compile upstream vendor documentation into a normalized OpenAPI 3.1.0 contract:
//
//	go tool apic spec -format telegram/bot -in https://core.telegram.org/bots/api.md -out openapi.json
//
// Generate all-in-one, layer-split, or method-sliced Go SDKs via go:generate:
//
//	//go:generate go tool apic gen -in openapi.json -out sdk_gen.go -pkg sdk
//
// Gate breaking API changes in CI between two OpenAPI 3.1.0 contracts:
//
//	go tool apic diff -fail-on-breaking old_openapi.json new_openapi.json
package apic
