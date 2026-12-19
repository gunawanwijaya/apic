// Package main implements the apic command-line OpenAPI transpiler and Go SDK compiler.
//
// Usage:
//
//	apic convert  -to <protocol>@<version> [-in <spec.json|yaml|->] [-out <spec.json|yaml|->] [-remote-tool ./examples/remote-ref/ref.sh] [-cache-dir .cache/refs] [-refresh]
//	apic generate [-in <openapi-3.2.json|yaml|->] [-out <apic_gen.go|->] [-pkg sdk] [-components client,server,webhook|none] [-methods list] [-remote-tool ./examples/remote-ref/ref.sh]
//	apic version
package main
