# syntax=docker/dockerfile:1
# ==============================================================================
# Global build args. ARGs used in a FROM must be declared before the first FROM.
# ==============================================================================
ARG BUILD_FROM=ghcr.io/hassio-addons/debian-base:9.1.0
ARG OTELCOL_VERSION=0.155.0
ARG OCB_VERSION=0.155.0

# ==============================================================================
# Stage 1: build a custom OpenTelemetry Collector with OCB (incl. MQTT receiver)
# ==============================================================================
FROM golang:1.25-bookworm AS build

ARG OTELCOL_VERSION
ARG OCB_VERSION
ARG BUILD_ARCH=amd64

ENV CGO_ENABLED=0 \
    GOOS=linux

# Install the OpenTelemetry Collector Builder pinned to the target version.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install "go.opentelemetry.io/collector/cmd/builder@v${OCB_VERSION}"

WORKDIR /src
COPY builder-config.yaml ./builder-config.yaml
COPY components ./components

# Map the Home Assistant architecture to the Go architecture and build.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eux; \
    case "${BUILD_ARCH}" in \
      amd64)   export GOARCH=amd64 ;; \
      aarch64) export GOARCH=arm64 ;; \
      armv7)   export GOARCH=arm GOARM=7 ;; \
      armhf)   export GOARCH=arm GOARM=6 ;; \
      i386)    export GOARCH=386 ;; \
      *) echo "unsupported BUILD_ARCH=${BUILD_ARCH}" >&2; exit 1 ;; \
    esac; \
    "$(go env GOPATH)/bin/builder" --config=builder-config.yaml; \
    test -x /src/_build/otelcol-ha || test -x /src/_build/otelcol-ha_linux_${GOARCH}

# ==============================================================================
# Stage 1b: build the config-generation helper binary
# ==============================================================================
FROM golang:1.25-bookworm AS configgen

ARG BUILD_ARCH=amd64
ENV CGO_ENABLED=0 \
    GOOS=linux

WORKDIR /src/configgen
COPY configgen/go.mod configgen/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY configgen/ ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    set -eux; \
    case "${BUILD_ARCH}" in \
      amd64)   export GOARCH=amd64 ;; \
      aarch64) export GOARCH=arm64 ;; \
      armv7)   export GOARCH=arm GOARM=7 ;; \
      armhf)   export GOARCH=arm GOARM=6 ;; \
      i386)    export GOARCH=386 ;; \
      *) echo "unsupported BUILD_ARCH=${BUILD_ARCH}" >&2; exit 1 ;; \
    esac; \
    go build -trimpath -o /out/otelcol-config .; \
    test -x /out/otelcol-config

# ==============================================================================
# Stage 2: runtime image on the Home Assistant Debian base
# ==============================================================================
FROM ${BUILD_FROM}

ARG BUILD_ARCH
ARG BUILD_DATE
ARG BUILD_DESCRIPTION
ARG BUILD_NAME
ARG BUILD_REF
ARG BUILD_REPOSITORY
ARG BUILD_VERSION

# curl is needed for the container health check.
RUN apt-get update \
    && apt-get install -y --no-install-recommends curl \
    && rm -rf /var/lib/apt/lists/*

COPY rootfs /
COPY --from=build /src/_build/otelcol-ha /usr/bin/otelcol
COPY --from=configgen /out/otelcol-config /usr/bin/otelcol-config
RUN chmod +x /usr/bin/otelcol /usr/bin/otelcol-config /etc/services.d/otelcol/run /etc/services.d/otelcol/finish

LABEL \
    io.hass.name="${BUILD_NAME}" \
    io.hass.description="${BUILD_DESCRIPTION}" \
    io.hass.arch="${BUILD_ARCH}" \
    io.hass.type="addon" \
    io.hass.version="${BUILD_VERSION}" \
    org.opencontainers.image.title="${BUILD_NAME}" \
    org.opencontainers.image.description="${BUILD_DESCRIPTION}" \
    org.opencontainers.image.source="https://github.com/${BUILD_REPOSITORY}" \
    org.opencontainers.image.licenses="Apache-2.0" \
    org.opencontainers.image.created="${BUILD_DATE}" \
    org.opencontainers.image.revision="${BUILD_REF}" \
    org.opencontainers.image.version="${BUILD_VERSION}"

HEALTHCHECK --interval=30s --timeout=3s --start-period=60s \
    CMD curl -f http://127.0.0.1:13133/ || exit 1

# No CMD: s6-overlay (/init) already starts /etc/services.d/otelcol/run. Setting it
# here as well would launch a second collector that fails on the ports in use.
