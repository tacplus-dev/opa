#!/usr/bin/env bash
# ci/pinned-bases.sh against fixture Dockerfiles: a FROM without @sha256:, directly or through its ARG's
# default, fails; one pinned by digest, scratch and an earlier stage pass (#21). Then this repository's own.
# Run by `just gates`; needs bash and git.
#
# Usage:  ci/pinned-bases_test.sh
set -euo pipefail

ci="$(cd "$(dirname "$0")" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

digest="sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf"

failed=0
check() { # name got want
  if [[ "$2" == "$3" ]]; then
    echo "ok   $1"
  else
    echo "FAIL $1: got '$2', want '$3'"
    failed=1
  fi
}

pinned() { # name dockerfile-text: "pinned" or "refused"
  printf '%s\n' "$2" >"$tmp/$1"
  "$ci/pinned-bases.sh" "$tmp/$1" 2>/dev/null && echo pinned || echo refused
}

check "a FROM by digest passes" "$(pinned digest "FROM alpine:3.24@$digest")" pinned
check "a FROM by a floating tag fails" "$(pinned tag "FROM alpine:3.24")" refused
check "a FROM with no tag fails" "$(pinned bare "FROM alpine")" refused
check "a FROM by a digest that is not sha256 fails" "$(pinned short "FROM alpine:3.24@sha256:f59abe65")" refused
check "an ARG default by digest passes" "$(pinned arg $'ARG BASE_IMAGE=alpine:3.24@'"$digest"$'\nFROM ${BASE_IMAGE}')" pinned
check "an ARG default by a floating tag fails" "$(pinned arg-tag $'ARG BASE_IMAGE=alpine:3.24\nFROM ${BASE_IMAGE}')" refused
check "an ARG without \${} fails on a floating tag" "$(pinned arg-plain $'ARG BASE=alpine:3.24\nFROM $BASE')" refused
check "an ARG with no default fails" "$(pinned arg-none $'ARG BASE_IMAGE\nFROM ${BASE_IMAGE}')" refused
check "a quoted ARG default by digest passes" "$(pinned arg-quoted $'ARG BASE="alpine:3.24@'"$digest"$'"\nFROM ${BASE}')" pinned
check "a --platform flag is skipped" "$(pinned platform "FROM --platform=\$BUILDPLATFORM golang:1.27@$digest AS build")" pinned
check "a --platform flag does not hide a floating tag" "$(pinned platform-tag "FROM --platform=linux/arm64 alpine:3.24")" refused
check "scratch passes" "$(pinned scratch "FROM scratch")" pinned
check "an earlier stage passes" "$(pinned stage $'FROM golang:1.27@'"$digest"$' AS build\nFROM build')" pinned
check "a stage name used before it is declared fails" "$(pinned stage-late $'FROM build\nFROM golang:1.27@'"$digest"$' AS build')" refused
check "every FROM is checked, not only the first" "$(pinned multi $'FROM golang:1.27@'"$digest"$' AS build\nFROM alpine:3.24')" refused
check "a lowercase from is checked" "$(pinned lower "from alpine:3.24")" refused
check "a refusal names the file, the line and the base" "$("$ci/pinned-bases.sh" "$tmp/multi" 2>&1 >/dev/null)" \
  "pinned-bases: $tmp/multi:2: FROM alpine:3.24: its image 'alpine:3.24' is not pinned by digest (<image>:<tag>@sha256:<digest>)"
check "a refusal through an ARG names it" "$("$ci/pinned-bases.sh" "$tmp/arg-tag" 2>&1 >/dev/null)" \
  "pinned-bases: $tmp/arg-tag:2: FROM \${BASE_IMAGE}: its ARG BASE_IMAGE's default 'alpine:3.24' is not pinned by digest (<image>:<tag>@sha256:<digest>)"

# This repository's own Dockerfiles, as `just gates` runs it.
check "this repository's Dockerfiles are pinned by digest" \
  "$(cd "$ci/.." && "$ci/pinned-bases.sh" && echo pinned || echo refused)" pinned

exit "$failed"
