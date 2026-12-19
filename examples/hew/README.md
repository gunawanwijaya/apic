# `examples/hew` — External Doc Scraper Producer

Demonstrates how opinionated, vendor-specific documentation scrapers stay outside `apic` core and pipe canonical OpenAPI `3.2.1` over stdout into `apic`.

## Usage

```bash
# Offline snapshot -> OpenAPI 3.2.1 -> Go SDK
go run ./examples/hew pull telegram/bot -offline -out - \
  | go run ./cmd/apic generate -pkg telegram -out /tmp/tgbot_gen.go
```
