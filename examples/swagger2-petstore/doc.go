//go:generate go run ../../cmd/apic upgrade -in swagger.yaml -out openapi_gen.json
//go:generate go run ../../cmd/apic gen -in openapi_gen.json -out petstore_gen.go -pkg main -components client,server
//go:generate go tool mockgen -typed -destination=petstore_mock_gen_test.go -package=main . API
package main
