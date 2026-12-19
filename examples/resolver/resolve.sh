#!/usr/bin/env bash
set -euo pipefail

if [ $# -ne 1 ] || [ -z "$1" ]; then
  echo "usage: $0 <ref-target>" >&2
  exit 2
fi

target="$1"
root_dir="${RESOLVER_ROOT:-.}"
base_sub="${RESOLVER_BASE:-.}"
allow_http="${RESOLVER_ALLOW_HTTP:-0}"
cache_dir="${RESOLVER_CACHE_DIR:-}"
refresh="${RESOLVER_REFRESH:-0}"

case "$target" in
  http://*|https://*)
    if [ "$allow_http" != "1" ]; then
      echo "remote ref '$target' denied (set RESOLVER_ALLOW_HTTP=1)" >&2
      exit 1
    fi
    cache_file=""
    if [ -n "$cache_dir" ]; then
      mkdir -p "$cache_dir"
      key=$(printf '%s' "$target" | sha256sum | awk '{print $1}')
      cache_file="${cache_dir}/${key}.body"
      if [ "$refresh" != "1" ] && [ -f "$cache_file" ]; then
        cat "$cache_file"
        exit 0
      fi
    fi
    args=(-fsSL --max-time 30 --max-filesize 33554432)
    if [ -n "${BEARER_TOKEN:-}" ]; then
      args+=(-H "Authorization: Bearer ${BEARER_TOKEN}")
    elif [ -n "${BASIC_AUTH:-}" ]; then
      args+=(-u "${BASIC_AUTH}")
    fi
    if [ -n "$cache_file" ]; then
      tmp=$(mktemp "${cache_dir}/.ref.XXXXXX")
      trap 'rm -f "$tmp"' EXIT
      curl "${args[@]}" "$target" -o "$tmp"
      chmod 600 "$tmp"
      mv -f "$tmp" "$cache_file"
      cat "$cache_file"
    else
      curl "${args[@]}" "$target"
    fi
    ;;
  *://*)
    echo "unsupported URI scheme in ref '$target'" >&2
    exit 1
    ;;
  /*)
    echo "absolute path ref '$target' is forbidden" >&2
    exit 1
    ;;
  *)
    abs_root=$(realpath "$root_dir")
    candidate=$(realpath "${abs_root}/${base_sub}/${target}")
    case "$candidate" in
      "$abs_root"/*)
        exec cat "$candidate"
        ;;
      *)
        echo "ref '$target' escapes RESOLVER_ROOT '$abs_root'" >&2
        exit 1
        ;;
    esac
    ;;
esac
