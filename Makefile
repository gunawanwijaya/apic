.PHONY: doctor hooks pre-commit pre-release build vet test cover bench fuzz stats examples smoke-corpus clean

EXAMPLE_DIRS := examples/rest-openapi

doctor:
	go run ./cmd/rig doctor

hooks:
	go run ./cmd/rig hooks -install

pre-commit:
	go run ./cmd/rig check -all

pre-release: pre-commit test cover examples smoke-corpus

cover: vet
	go run ./cmd/rig cover -by=file -pkgs="./cmd/apic/... ./cmd/rig/... ./internal/..." -warn-cover=80 -min-total=85 -fail-on-warn

bench:
	go run ./cmd/rig bench -sort=ns

fuzz:
	go run ./cmd/rig fuzz -time=5s

stats:
	go run ./cmd/rig all -pkgs="./cmd/apic/... ./cmd/rig/... ./internal/..." -warn-loc=450 -warn-cover=80

build:
	mkdir -p bin
	go build -trimpath -o bin/apic ./cmd/apic
	go build -trimpath -o bin/hew ./cmd/hew
	go build -trimpath -o bin/rig ./cmd/rig

vet:
	go vet ./...

test: vet
	go test -race -count=1 -shuffle=on ./...

examples:
