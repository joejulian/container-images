FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS builder

ARG TARGETOS
ARG TARGETARCH
ARG PLUGIN_VERSION=v0.16.0
ARG PLUGIN_COMMIT=cd3b9faeb18466bc1195688589dc20db2b247f15

WORKDIR /src
RUN test "$(go env GOVERSION)" = "go1.27.5" && \
    git init . && \
    git remote add origin https://github.com/cloudnative-pg/plugin-barman-cloud.git && \
    git fetch --depth 1 origin "refs/tags/${PLUGIN_VERSION}" && \
    git checkout --detach FETCH_HEAD && \
    test "$(git rev-parse HEAD)" = "${PLUGIN_COMMIT}" && \
    CGO_ENABLED=0 GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH}" \
      go build -trimpath -buildvcs=false -o /manager ./cmd/manager/main.go && \
    printf '%s\n' "${PLUGIN_VERSION#v}" > /plugin-version

FROM --platform=$TARGETPLATFORM docker.io/library/busybox:1.38.0@sha256:850f8d5ddea5167d5818f023fbbf809d9dcffc9d3c844e597e26b27b401ab7d5 AS busybox

FROM ghcr.io/cloudnative-pg/plugin-barman-cloud:v0.16.0@sha256:6404a416718bd7aad943c67a25a7bb20d0558b43edfeab0bf167f013ca435882

USER 0:0
COPY --from=busybox /bin/busybox /bin/busybox
RUN ["/bin/busybox", "ln", "-sf", "/bin/busybox", "/bin/sh"]
COPY --from=builder --chown=65532:65532 /manager /manager.bin
COPY --from=builder --chown=65532:65532 /plugin-version /plugin-version
COPY --chmod=0755 entrypoint.sh /manager
USER 65532:65532
ENTRYPOINT ["/manager"]
