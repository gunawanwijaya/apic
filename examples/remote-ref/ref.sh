#!/bin/sh
# Executable remote $ref fetcher template for `apic convert -remote-tool ./examples/remote-ref/ref.sh`.
#
# apic never imports net/http or reads secrets directly; it invokes this script with
# the resolved external $ref URL as $1 and expects the raw JSON/YAML document on stdout.
#
# Usage:
#   chmod +x examples/remote-ref/ref.sh
#   BEARER_TOKEN=... apic convert -to openapi@3.2 -in spec.yaml -out bundled.yaml -remote-tool ./examples/remote-ref/ref.sh
#   BASIC_AUTH="user:pass" apic convert -to openapi@3.2 -in spec.yaml -remote-tool ./examples/remote-ref/ref.sh
#
# Tip: swap `curl` for `hurl`, `gh api`, or a Vault/OIDC wrapper as needed.

set -eu

URL="${1:?missing external \$ref URL}"

if [ -n "${BEARER_TOKEN:-}" ]; then
  exec curl -fsSL -H "Authorization: Bearer ${BEARER_TOKEN}" "$URL"
elif [ -n "${BASIC_AUTH:-}" ]; then
  exec curl -fsSL -u "${BASIC_AUTH}" "$URL"
else
  exec curl -fsSL "$URL"
fi
