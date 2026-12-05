# The builder runs on the build host's own platform and cross-compiles for the
# target, so multi-arch builds never run the Go toolchain under QEMU.
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS builder

ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT

WORKDIR /src

# Dependencies first, so this layer is reused until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
	--mount=type=cache,target=/root/.cache/go-build \
	if [ "$TARGETARCH" = "arm" ]; then export GOARM="${TARGETVARIANT#v}"; fi && \
	CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
	go build -trimpath -ldflags="-s -w" -o /out/wrapperr .

FROM debian:trixie-slim AS runtime
ARG DEBIAN_FRONTEND=noninteractive
LABEL org.opencontainers.image.source=https://github.com/aunefyren/wrapperr

# UID/GID the container drops to at runtime (see entrypoint.sh).
# Override these to match the owner of the mounted ./config volume.
ENV PUID=1000
ENV PGID=1000

WORKDIR /app

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl \
	&& rm -rf /var/lib/apt/lists/*

# Only what Wrapperr reads at runtime: the binary, the web UI, the default
# config/timezone JSON in ./files, and the ./config data directory.
COPY --from=builder /out/wrapperr /app/wrapperr
COPY entrypoint.sh /app/entrypoint.sh
COPY web/ /app/web/
COPY files/*.json /app/files/
COPY config/README.md /app/config/README.md

RUN chmod +x /app/wrapperr /app/entrypoint.sh

ENTRYPOINT ["/app/entrypoint.sh"]
