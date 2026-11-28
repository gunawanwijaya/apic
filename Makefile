.PHONY: build vet test cover bench fuzz stats hooks pre-commit examples smoke-telegram clean

EXAMPLE_DIRS := examples/rest-openapi examples/swagger2-petstore examples/stripe-checkout examples/github-rest examples/openai-responses

hooks:
	go run ./scripts/devstats pre-commit -install

pre-commit:
	go run ./scripts/devstats pre-commit -all

cover: vet
	go run ./scripts/devstats cover -by=file -warn-cover=80

bench:
	go run ./scripts/devstats bench -sort=ns

stats:
	go run ./scripts/devstats all -warn-loc=450 -warn-cover=80

build:
	mkdir -p bin
	go build -trimpath -o bin/apic ./cmd/apic

vet:
	go vet ./...

test: vet
	go test -race -count=1 -v ./...

fuzz:
	go test -run=^$$ -fuzz=FuzzToJSON -fuzztime=5s ./internal/yaml go test -run=^$$ -fuzz=FuzzParseAndUpgrade -fuzztime=5s ./internal/openapi
	go test -run=^$$ -fuzz=FuzzDiff -fuzztime=5s ./internal/openapi go test -run=^$$ -fuzz=FuzzGenerate -fuzztime=5s ./internal/backend/golang

examples:
	@for dir in $(EXAMPLE_DIRS); do echo "==> $$dir" && (cd $$dir && go generate . && go vet . && go test -race -count=1 -v .) && rm -f $$dir/*_gen.go $$dir/*_gen_test.go $$dir/*_gen.json || exit 1; done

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
	rm -f examples/*/*_gen.go examples/*/*_gen_test.go examples/*/*_gen.json
