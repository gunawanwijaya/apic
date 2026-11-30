#!/bin/sh
# End-to-end real-world corpus runner for apic.
# Downloads and caches upstream specs under .apic-cache/corpus/, pipes them through
# `apic convert -to openapi@3.2 | apic generate`, and verifies every generated SDK with `go vet` + `go build`.
#
# Usage:
#   ./examples/corpus.sh              # run all corpora (cleans WORK_DIR on exit)
#   KEEP=1 ./examples/corpus.sh       # persist generated SDKs under ./tmp/apic-corpus
#   ./examples/corpus.sh petstore     # run one (petstore|stripe|github|openai|telegram)
#   REFRESH=1 ./examples/corpus.sh    # bypass .apic-cache/corpus/ and re-fetch

set -eu

CACHE_DIR="${CACHE_DIR:-.apic-cache/corpus}"
WORK_DIR="${WORK_DIR:-./tmp/apic-corpus}"
REFRESH="${REFRESH:-0}"
KEEP="${KEEP:-0}"
TARGET="${1:-all}"

rm -rf "$WORK_DIR"
mkdir -p "$CACHE_DIR" "$WORK_DIR"
if [ "$KEEP" != "1" ]; then
  trap 'rm -rf "$WORK_DIR"' EXIT
fi

# Build binaries once so every corpus run executes at native speed.
go build -o "$WORK_DIR/apic" ./cmd/apic
go build -o "$WORK_DIR/hew" ./cmd/hew

fetch_cached() {
  name="$1"
  url="$2"
  dest="$CACHE_DIR/$name"
  if [ "$REFRESH" = "1" ] || [ ! -s "$dest" ]; then
    curl -fsSL "$url" -o "$dest"
  fi
  printf '%s' "$dest"
}

verify_go_sdk() {
  pkg="$1"
  dir="$WORK_DIR/$pkg"
  (
    cd "$dir"
    go mod init "example.com/corpus/$pkg" >/dev/null 2>&1
    go vet ./...
    go build ./...
  )
}

run_openapi_corpus() {
  pkg="$1"
  url="$2"
  ext="$3"
  shift 3

  spec="$(fetch_cached "${pkg}.${ext}" "$url")"
  dir="$WORK_DIR/$pkg"
  mkdir -p "$dir"

  "$WORK_DIR/apic" convert -to openapi@3.2 -in "$spec" \
    | "$WORK_DIR/apic" generate -out "$dir/${pkg}_gen.go" -pkg "$pkg" "$@"

  verify_go_sdk "$pkg"
}

run_telegram_corpus() {
  dir="$WORK_DIR/telegram"
  mkdir -p "$dir/contract"

  "$WORK_DIR/hew" pull telegram/bot -offline -out - \
    | "$WORK_DIR/apic" generate -out "$dir/tgbot_gen.go" -pkg telegram

  "$WORK_DIR/hew" pull telegram/bot -offline -out - \
    | "$WORK_DIR/apic" generate -out "$dir/contract/contract_gen.go" -pkg contract -components none

  verify_go_sdk "telegram"
}

case "$TARGET" in
  petstore)
    run_openapi_corpus petstore "https://petstore.swagger.io/v2/swagger.yaml" yaml
    ;;
  stripe)
    run_openapi_corpus stripe "https://raw.githubusercontent.com/stripe/openapi/master/openapi/spec3.yaml" yaml
    ;;
  github)
    run_openapi_corpus github "https://raw.githubusercontent.com/github/rest-api-description/main/descriptions/api.github.com/api.github.com.yaml" yaml
    ;;
  openai)
    run_openapi_corpus openai "https://raw.githubusercontent.com/openai/openai-openapi/manual_spec/openapi.yaml" yaml
    ;;
  telegram)
    run_telegram_corpus
    ;;
  all)
    run_openapi_corpus petstore "https://petstore.swagger.io/v2/swagger.yaml" yaml
    run_openapi_corpus stripe "https://raw.githubusercontent.com/stripe/openapi/master/openapi/spec3.yaml" yaml
    run_openapi_corpus github "https://raw.githubusercontent.com/github/rest-api-description/main/descriptions/api.github.com/api.github.com.yaml" yaml
    run_openapi_corpus openai "https://raw.githubusercontent.com/openai/openai-openapi/manual_spec/openapi.yaml" yaml
    run_telegram_corpus
    ;;
  *)
    echo "usage: $0 [all|petstore|stripe|github|openai|telegram]" >&2
    exit 2
    ;;
esac
