#!/usr/bin/env bash
# Every image base is pinned by digest (#21; tacplus-dev/roadmap decisions/security-gates-ship-only-2026-11-23.md,
# point 2): each FROM names `<image>:<tag>@sha256:<digest>`, directly or through an ARG's default, so a rebuild
# of the same commit ships the same, scanned base. A floating tag is refused. `FROM scratch` and a FROM of an
# earlier stage (`AS name`) pull nothing, so they pass. Nightly maintenance moves the digests (tacplus-dev/looper#234).
# Run by `just gates`; needs bash.
#
# Usage:  ci/pinned-bases.sh [DOCKERFILE...]     (default: every Dockerfile git tracks)
set -euo pipefail

files=("$@")
if [[ ${#files[@]} -eq 0 ]]; then
  mapfile -t files < <(git ls-files -- 'Dockerfile' '*/Dockerfile' 'Dockerfile.*' '*/Dockerfile.*' '*.Dockerfile')
fi

failed=0
for file in "${files[@]}"; do
  declare -A args=() stages=()
  n=0
  while IFS= read -r line || [[ -n "$line" ]]; do
    n=$((n + 1))
    read -r -a words <<<"$line"
    [[ ${#words[@]} -gt 0 ]] || continue
    case "${words[0]^^}" in
      ARG)
        for word in "${words[@]:1}"; do
          [[ "$word" == *=* ]] && args["${word%%=*}"]="${word#*=}" || args["$word"]="${args[$word]:-}"
        done
        ;;
      FROM)
        rest=("${words[@]:1}")
        while [[ ${#rest[@]} -gt 0 && "${rest[0]}" == --* ]]; do rest=("${rest[@]:1}"); done
        ref="${rest[0]:-}"
        # ${NAME} or $NAME: the ARG's default, the base a build without --build-arg gets.
        if [[ "$ref" =~ ^\$\{?([A-Za-z_][A-Za-z0-9_]*)\}?$ ]]; then
          name="${BASH_REMATCH[1]}"
          base="${args[$name]:-}"
          where="its ARG $name's default"
        else
          base="$ref"
          where="its image"
        fi
        base="${base%\"}"
        base="${base#\"}"
        if [[ "$base" != scratch && -z "${stages[$base]:-}" && ! "$base" =~ @sha256:[0-9a-f]{64}$ ]]; then
          echo "pinned-bases: $file:$n: FROM ${ref:-(none)}: ${where} '${base}' is not pinned by digest (<image>:<tag>@sha256:<digest>)" >&2
          failed=1
        fi
        if [[ ${#rest[@]} -ge 3 && "${rest[1]^^}" == AS ]]; then
          stages["${rest[2]}"]=1
        fi
        ;;
    esac
  done <"$file"
  unset args stages
done
exit "$failed"
