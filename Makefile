.PHONY: build vet test cover examples smoke-telegram clean

build:
	mkdir -p bin
	go build -trimpath -o bin/apic ./cmd/apic

vet:
	go vet ./...

test: vet
	go test -race -count=1 -v ./...

cover: vet
	go test -race -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 15
	@rm -f coverage.out

examples:
	cd examples/rest-openapi && go generate . && go vet . && go test -race -v .
	rm -f examples/rest-openapi/*_gen.go examples/rest-openapi/*_gen_test.go

smoke-telegram:
	@rm -rf ./tmp/apic-smoke && mkdir -p ./tmp/apic-smoke/contract
	go run ./cmd/apic spec -format telegram/bot -in https://core.telegram.org/bots/api.md -out ./tmp/apic-smoke/openapi.json
	cd ./tmp/apic-smoke && go mod init example.com/tgsmoke
	go run ./cmd/apic gen -in ./tmp/apic-smoke/openapi.json -out ./tmp/apic-smoke/tgbot_gen.go -pkg tgsmoke
	go run ./cmd/apic gen -in ./tmp/apic-smoke/openapi.json -out ./tmp/apic-smoke/contract/contract_gen.go -pkg contract -components none
	cd ./tmp/apic-smoke && go vet ./... && go test -race ./...
	@rm -rf ./tmp/apic-smoke
	@echo "Telegram Bot API live smoke build passed."

clean:
	rm -rf bin coverage.out ./tmp
	rm -f examples/*/*_gen.go examples/*/*_gen_test.go
