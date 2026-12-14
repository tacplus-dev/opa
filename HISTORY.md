# History: opa

Append-only: add entries at the end, never edit or remove one (CI enforces it). One line each:
`- <YYYY-MM-DD> <who: looper|agent|jody> <kind: issue|decision|release|deploy> <one line> (<links>)`

- 2026-10-30 looper issue tacplus floor 2.4 is behind the latest released line (2.5): move the floor to 2.5 (#7, 136d99b)
- 2026-11-06 looper issue Declare the tacplus floor: 2.4 (#1)
- 2026-11-06 looper issue 37 known vulnerabilities in grpc v1.79.3 and golang.org/x/{net,crypto,text,sys}: bump to patched releases (#4)
- 2026-11-08 looper issue tacplus floor 2.5 is behind the latest released line (2.6): move the floor to 2.6 and commit tacplus.lock (#8)
- 2026-11-09 looper issue Work without SeaBeam: no gitlab.com/seabeam module paths, sources or registries (#3)
- 2026-11-15 looper release v0.1.3 (https://github.com/tacplus-dev/opa/releases/tag/v0.1.3)
- 2026-11-15 looper issue Pin the build: floor 2.6 and a committed tacplus.lock, so the build pipeline and its security checks run on this repository (#9, a475fb7)
- 2026-11-15 looper issue No gates: the justfile has no `gates` recipe, so `just gates` fails on main (#5)
- 2026-11-15 looper issue Dockerfile: base image alpine:3.22 is behind the latest Alpine line (3.24) (#6)
- 2026-11-15 looper issue Policies evaluate without network built-ins and within the RPC's deadline (#11)
- 2026-11-15 looper issue Release image runs as root: semgrep missing-user-entrypoint (HIGH) on Dockerfile:30 fails the build's security checks (#10)
- 2026-11-15 looper release v0.2.0 (https://github.com/tacplus-dev/opa/releases/tag/v0.2.0)
- 2026-11-16 looper release v0.2.1 (https://github.com/tacplus-dev/opa/releases/tag/v0.2.1)
- 2026-11-16 looper issue parseTokenUse ignores json.Number: a policy's numeric token_use (documented as accepted) always becomes TOKEN_USE_UNSPECIFIED (#13)
- 2026-11-16 looper issue New non-blocking findings: gosec G706 (LOW, log injection) at main.go:32, :39, :47 (#16)
- 2026-11-16 looper issue GO-2026-6859 (net/http, stdlib) reachable: the pinned build:2.6.1 builds with Go < 1.27.4; move tacplus.lock to 2.6.8 (#14)
- 2026-11-16 looper release v0.3.0 (https://github.com/tacplus-dev/opa/releases/tag/v0.3.0)
- 2026-11-16 looper issue Release: tag vMAJOR.MINOR.PATCH (start at v0.1.0) and publish its image (#2)
- 2026-11-17 looper issue New non-blocking findings: GO-2026-5932 now fixed in golang.org/x/crypto v0.59.0, and trivy DS-0026 (no HEALTHCHECK) on Dockerfile (#18)
- 2026-11-17 looper issue Dockerfile.cross, built by nothing, runs as root: trivy DS-0002 (HIGH) fails the build's security checks (#17)
- 2026-11-21 looper issue A proxy-policy result field of the wrong type fails closed, as token_use does: a dropped append_aud or extra_claims is a token the policy did not mean (#19)
- 2026-11-26 looper issue Pinned images behind their lines: relock (tacplus.lock: tacplus 2.6.8 → 2.6.13, and 1 more) (#20)
- 2026-11-27 looper issue Pinned images behind their lines: relock (tacplus.lock: tacplus 2.6.13 → 2.6.14, and 2 more) (#22)
- 2026-11-28 looper issue Pinned images behind their lines: relock (tacplus.lock: tacplus 2.6.14 → 2.6.16, and 1 more) (#24)
- 2026-11-29 looper issue Pinned images behind their lines: relock (tacplus.lock: tacplus 2.6.16 → 2.6.17, and 1 more) (#25)
- 2026-12-02 looper issue Release image base pinned by digest, not the floating tag (#21)
- 2026-12-01 looper issue tacplus floor 2.6 is behind the latest released line (2.7): move the floor to 2.7 once build:2.7 is published (#23)
- 2026-12-08 looper release pipeline refused the image at publish (main 0142017): gates build bin/opa-linux-{amd64,arm64}, the Dockerfile COPYs its platform's and fetches the launcher v0.1.0 by checksum
- 2026-12-08 looper issue The release image ships alpine 3.24.4's OpenSSL 3.5.9-r0 and busybox 1.37.0-r31 (7 HIGHs the first main release's scan failed on): apk upgrade with floors libssl3, libcrypto3 3.5.10-r0, busybox, ssl_client 1.37.0-r32; base-digest exceptions until 2026-12-31 (#34)
- 2026-12-08 looper issue tacplus pinned to main at 5e7e5901 (its main release) instead of the tag 2.8.0, with the main-built build image 20261207-5728ae2: the release cycle pins a tacplus main build (rule 5), and the fleet refuses a release built with another tacplus than main's (fleet-seatrials ci/releases.sh, D4) (tacplus-dev/tacplus#1169)
- 2026-12-08 project looper Dockerfile: the launcher probes HEALTH_PORT=8444, the chassis's plaintext health_probe_port, not the TLS port 8443: pointed at 8443 without HEALTH_CA the launcher (v0.1.0) fails every probe and kills the child after 5 minutes, which restarted every pod of this image every 5-7 minutes in fleet-seatrials (tacplus-dev/tacplus#1169, the deploys of 2026-12-08); the release test pins the line
- 2026-12-08 project looper Tenant entitlement policies are honored: UserentitlementsOpaEvalConfig compiles every tenant_entitlements_policies entry exactly as the root policy (a bad one, an empty or duplicate namespace refuses the whole push and leaves the loaded policies in force; an entry without a policy falls back to root with a warning) and EvalEntitlement dispatches on the request namespace, exact match on the full path, falling back to the root policy (#35)
- 2026-12-08 project looper Policy results are logged by shape, not value: EvalEntitlement and EvalProxyPolicy log at INFO the namespace, trace_id, result keys, grant count, has_url/has_reason; the result, token_entitlements, url and reason only at DEBUG, since a policy may copy a claim into any of them (#36)
- 2026-12-08 project looper tacplus.lock: tacplus main commit 5e7e5901 → 591a2681 (the chassis: Go pool drops its active endpoint when none is routable, Rust static pool keeps redialing endpoints down at startup, Rust/Java keep the refresh token across renewals: tacplus#1246, #1248, #1249); build image unchanged
- 2026-12-10 project looper: pin tacplus main 4437592c (tacplus#1256: the explicit tenant settings-write grant; stratum's contract now declares its SliceWriter, which an older tacplus cannot read); build image unchanged.
- 2026-12-10 project looper: TestAllEntitlementsUseGeneratedGrantNames knows the explicit grant (tacplus#1256): stratum's SliceWriter tokens reach opa's catalog with no STRATUM_ANY, by design; such a token must be one no wildcard expands to, and none of the roles' wildcards may reach it (stricter than before: the roles are checked not to grant it).
- 2026-12-10 project looper: golang.org/x/net v0.62.0 → v0.64.0 (GO-2026-7051, GO-2026-7052, tacplus#1169); tidy moved golang.org/x/crypto v0.60.0 with it; the go1.27.5 standard library (GO-2026-7037/7038/7039/7049/7051/7052) comes with the tacplus build image published after its go1.27.5 floor, pinned in a following commit
- 2026-12-10 project looper: go.mod selects toolchain go1.27.5 (GO-2026-7037/7038/7039/7049/7051/7052, tacplus#1169): the build image (build:20261207-5728ae2, go1.27.4) runs with GOTOOLCHAIN=auto, so its go switches to go1.27.5 for this module, and the binary and `govulncheck ./...` show go1.27.5; a GOTOOLCHAIN=local build ignores the line rather than failing. Redundant, and harmless, once the build image pin carries go1.27.5
- 2026-12-11 project looper: tacplus pin → main d235a070 (#1261 no network write on fleet config roots, #1260 flock purge) and build image 20261211-b087e16 (go1.27.5, x/net 0.64.0; tacplus#1169)
- 2026-12-11 project looper: launcher v0.1.0 → v0.1.1 (launcher 50b47a5: go1.27.5, x/net 0.64.0; v0.1.0 carried go1.27.4's GO-2026-7037/7038/7039/7049/7051/7052; tacplus#1169)
- 2026-12-11 project looper: tacplus pin → main 6c553eec, tacplus's release commit (same compiler as d235a070; D4 matches records by exact commit; tacplus#1169)
- 2026-12-11 project looper: tacplus pin → main 7fcf10b4, the rustls 0.23.49 builder fix (D4 matches records by exact commit; tacplus#1169)
- 2026-12-12 project looper: tacplus pin → main b02000fe, the post-acceptance batch (kernel#35 tid, #1259, #132 trace publisher import, #1038; tacplus#1169)
- 2026-12-13 project looper: tacplus pin → main 987bf3cd (#1038: the fleet build table from registry declarations; the fleet release check wants records built with tacplus's release record)
- 2026-12-14 project looper: tacplus pin → main 8a65bbc1 (#1169: the Go pool keeps its active endpoint through a health blip; the fleet release check wants records built with tacplus's release record)
