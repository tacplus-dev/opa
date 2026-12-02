# `generate` is for local development. `gates` is what the nightly scan and every
# land onto main run (just gates).

TACPLUS := env_var_or_default("TACPLUS_BIN", "tacplus")

default: generate

generate:
  #!/usr/bin/env bash
  set -euo pipefail
  {{TACPLUS}} build --tag latest

# What every change (ports, releases) must pass: regenerate with the floor's
# compiler (generated code lives only in tacplus/, so generation touching any
# file git sees is a failure), check no upstream reference crept back, test
# the release scripts (ci/) and that every image base is pinned by digest, then build (static, as the release image does),
# vet and test.
gates:
  #!/usr/bin/env bash
  set -euo pipefail
  tracked="$(git ls-files tacplus)"
  test -z "$tracked" || { echo "gates: generated files are tracked:" >&2; echo "$tracked" >&2; exit 1; }
  # tacplus-dev works without its upstream (#3): no reference to it outside the provenance,
  # the dated records and the planning files (the brackets keep this line from matching itself).
  upstream="$(git grep -n -I -i -E 'sea[b]eam|sona[r]|scott[y]' -- . ':!PROVENANCE.md' ':!decisions/' ':!ROADMAP.md' ':!HISTORY.md' ':!STATE.md' ':!PROPOSALS.md' || true)"
  test -z "$upstream" || { echo "gates: upstream references:" >&2; echo "$upstream" >&2; exit 1; }
  # The release image runs unprivileged (#10): the Dockerfile's last USER is the fixed 65532:65532.
  user="$({ grep -E '^USER[[:space:]]' Dockerfile || true; } | tail -n 1 | awk '{print $2}')"
  test "$user" = "65532:65532" || { echo "gates: Dockerfile's last USER is '${user}', not 65532:65532" >&2; exit 1; }
  # Every image base is pinned by digest, never a floating tag (#21): the check, then its tests.
  ci/pinned-bases.sh
  ci/pinned-bases_test.sh
  before="$(git status --porcelain)"
  {{TACPLUS}} build --tag latest
  if [[ "$(git status --porcelain)" != "$before" ]]; then
    echo "gates: generation changed files outside tacplus/:" >&2
    git status --porcelain >&2
    exit 1
  fi
  ci/release_test.sh
  CGO_ENABLED=0 go build -trimpath -o bin/opa .
  go vet ./...
  go test ./...
  echo "gates: ok"
