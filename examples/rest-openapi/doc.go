//go:generate go run ../../cmd/apic gen -in openapi.json -out tasks_gen.go -pkg main -components client,server,webhook
//go:generate go tool mockgen -typed -destination=tasks_mock_gen_test.go -package=main . API
package main
