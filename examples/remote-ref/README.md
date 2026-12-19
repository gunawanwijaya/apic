# `examples/remote-ref` — External `-remote-tool` Fetcher

`apic` never imports `net/http` or reads auth secrets directly. Pass `-remote-tool ./examples/remote-ref/ref.sh` to resolve external `http://` / `https://` `$ref` URLs while caching responses in `.cache/refs`.

## Usage

```bash
chmod +x examples/remote-ref/ref.sh
BEARER_TOKEN="$TOKEN" apic convert -to openapi@3.2 \
  -in spec.yaml -out bundled.json \
  -remote-tool ./examples/remote-ref/ref.sh
```
