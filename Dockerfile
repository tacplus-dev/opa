# Uncle OPA Release Image
# Layers the opa binary onto a minimal Alpine base.

# The launcher every service runs under (github.com/tacplus-dev/launcher): PID 1
# that forwards signals, propagates the exit code, and kills a deadlocked child
# on gRPC health. It comes from a pinned launcher release, each binary's sha256
# from that release's checksums.txt: the build fails on any other binary. To move
# it, change the version and both checksums together.
ARG LAUNCHER_VERSION=v0.1.0
ARG LAUNCHER_SHA256_amd64=903693ab56879b5a5b54779c3e20efa3ddd5f1269fb0c2274882befb7df69e0f
ARG LAUNCHER_SHA256_arm64=f07933da11e08812afa87d814ecbd187087f20c2af7f62d0c1d356754643ec16

# The base is a build argument: a fleet may hand in its own hardened base, the
# default is the public one (no private registry in a public contract's repo).
ARG BASE_IMAGE=alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

# Both launcher binaries are fetched and checked in one stage, and the final stage
# copies its platform's.
FROM scratch AS launcher
ARG LAUNCHER_VERSION
ARG LAUNCHER_SHA256_amd64
ARG LAUNCHER_SHA256_arm64
ADD --chmod=0755 --checksum=sha256:${LAUNCHER_SHA256_amd64} \
    https://github.com/tacplus-dev/launcher/releases/download/${LAUNCHER_VERSION}/launcher-linux-amd64 /launcher-amd64
ADD --chmod=0755 --checksum=sha256:${LAUNCHER_SHA256_arm64} \
    https://github.com/tacplus-dev/launcher/releases/download/${LAUNCHER_VERSION}/launcher-linux-arm64 /launcher-arm64

FROM ${BASE_IMAGE}

ARG BUILD_DATE
ARG VCS_REF
ARG VERSION

LABEL org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.authors="Jody Scott <jody@thescottsweb.com>" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${VCS_REF}" \
      org.opencontainers.image.vendor="tacplus.dev" \
      org.opencontainers.image.title="Uncle OPA" \
      org.opencontainers.image.description="OPA policy evaluation service for Schematic control plane"

RUN apk add --no-cache ca-certificates

# The binary of this image's platform, as the gates built it (`just gates` builds
# bin/opa-linux-<arch> for every platform: they run on one machine, so a single
# bin/opa would ship that machine's binary into every platform's image).
ARG TARGETARCH
COPY bin/opa-linux-${TARGETARCH} /usr/local/bin/opa
COPY --from=launcher /launcher-${TARGETARCH} /usr/local/bin/launcher
ENV LAUNCH_CMD="opa" HEALTH_PORT=8443

# Nothing opa does needs root, and it writes nothing (policies arrive over gRPC,
# the bootstrap config is read only). A fixed UID/GID, not an adduser default, so
# a pod's securityContext (runAsUser, fsGroup) can name it.
RUN addgroup -S -g 65532 opa && \
    adduser -S -D -H -u 65532 -G opa -s /sbin/nologin opa
USER 65532:65532
ENTRYPOINT ["launcher"]
