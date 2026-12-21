// Command apic converts API specifications (Swagger 2.0, OpenAPI 3.0.x/3.1.x/3.2.x,
// and WSDL 1.1 / XSD 1.0) into canonical OpenAPI 3.2.1 and generates single-file,
// zero-dependency Go SDKs from OpenAPI 3.2.x contracts.
//
// Usage:
//
//	apic convert  -to <protocol>@<version> [-in <spec|->] [-out <spec|->] [-resolver ./examples/resolver/resolve.sh] [-partial] [-graph <dag.json>]
//	apic generate [-in <openapi-3.2|->] [-out <apic_gen.go|->] [-pkg sdk] [-components client,server,webhook|none] [-methods list] [-resolver ./examples/resolver/resolve.sh]
//	apic version
package main
