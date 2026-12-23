FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS builder

ARG TARGETOS
ARG TARGETARCH
ARG PLUGIN_VERSION=v0.16.0
ARG PLUGIN_COMMIT=cd3b9faeb18466bc1195688589dc20db2b247f15

WORKDIR /src
COPY entrypoint.go /src/entrypoint.go
RUN test "$(go env GOVERSION)" = "go1.27.5" && \
    git init . && \
    git remote add origin https://github.com/cloudnative-pg/plugin-barman-cloud.git && \
    git fetch --depth 1 origin "refs/tags/${PLUGIN_VERSION}" && \
    git checkout --detach FETCH_HEAD && \
    test "$(git rev-parse HEAD)" = "${PLUGIN_COMMIT}" && \
    CGO_ENABLED=0 GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH}" \
      go build -trimpath -buildvcs=false -o /manager ./cmd/manager/main.go && \
    CGO_ENABLED=0 GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH}" \
      go build -trimpath -buildvcs=false -o /entrypoint ./entrypoint.go && \
    printf '%s\n' "${PLUGIN_VERSION#v}" > /plugin-version

FROM ghcr.io/cloudnative-pg/plugin-barman-cloud-sidecar:v0.16.0@sha256:c669259e20ed1e11fad821f735c396c19d929985aa05b9544b13ecc8b5a386d0

COPY --from=builder --chown=26:26 /manager /manager.bin
COPY --from=builder --chown=26:26 /entrypoint /manager
COPY --from=builder --chown=26:26 /plugin-version /plugin-version
USER 26:26
ENTRYPOINT ["/manager"]
