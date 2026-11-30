//go:generate go run ../../cmd/apic convert -to openapi@3.2 -in openapi.json -out openapi_gen.json
//go:generate go run ../../cmd/apic generate -in openapi_gen.json -out tasks_gen.go -pkg main -components client,server,webhook
//go:generate go tool mockgen -typed -destination=tasks_mock_gen_test.go -package=main . API
package main
