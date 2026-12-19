// Command apic converts API specifications (Swagger 2.0, OpenAPI 3.0.x/3.1.x/3.2.x)
// and generates zero-dependency Go SDKs from canonical OpenAPI 3.2.x contracts.
//
// Usage:
//
//	apic convert  -to <protocol>@<version> [-in <spec.json|yaml|->] [-out <spec.json|yaml|->] [-resolver ./examples/resolver/resolve.sh]
//	apic generate [-in <openapi-3.2.json|yaml|->] [-out <apic_gen.go|->] [-pkg sdk] [-components client,server,webhook|none] [-methods list] [-resolver ./examples/resolver/resolve.sh]
//	apic version
package main
