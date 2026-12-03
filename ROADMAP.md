# Roadmap: opa

Owned by Jody; changed only by an agent at Jody's request. Loopers propose in PROPOSALS.md.

## Now
The policy evaluation service (Go): typed OPA evaluations over S2S gRPC, one eval RPC per `opa_eval` message in the fleet; only kernel calls it.
Unreleased; tacplus floor 2.4 declared on main (cca8282), gates waiting on the compiler image.

## Next
- Nothing unblocked: every open issue waits on #1, which waits on tacplus-dev/tacplus#189.
- Policies evaluate without network built-ins and within the RPC's deadline (#11). Agent, at Jody's request, 2026-11-10.
- A proxy-policy result field of the wrong type fails closed, as `token_use` does since #13 (#19). Hub, on Jody's standing authority, 2026-11-21 (`tacplus-dev/roadmap:suggestions/2026-11-21-opa-s-proxy-policy-fails-closed-on-a-result-field-of-the-wrong-type-as-it-does-on-token-use-a-dropped-append-aud-or-extra-claims-is-a-token-the-policy-did-not-mean.md`).
- Inherited (looper#264): tacplus.yaml: declare fleet-built: true (a fleet builds opa against its merged protos) (#31), the other half of tacplus-dev/tacplus#1038, which is approved; its approval came with it (looper#342). The looper, 2026-12-03.

## Later
- Declare the tacplus floor 2.4: gates pass (#1; blocked on tacplus-dev/tacplus#189)
- Work without SeaBeam: no gitlab.com/seabeam module paths, sources or registries (#3; blocked on #1)
- 37 known vulnerabilities in grpc v1.79.3 and golang.org/x/{net,crypto,text,sys} (#4; blocked on #1)
- `gates` recipe in the justfile (#5; blocked on #1; a `gates` recipe is already on main since cca8282)
- Base image alpine:3.22 to 3.24 (#6; blocked on #5; main already defaults to alpine:3.24 since 9a8e516)
- Release: tag from v0.1.0 and publish the image (#2; blocked on #1, tacplus-dev/looper#12)

## Not doing
- Nothing recorded yet.
