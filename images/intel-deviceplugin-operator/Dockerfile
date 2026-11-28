FROM golang:1.27-trixie AS builder
ARG INTEL_SOURCE=110fa22bddce7209b642364c57e84b70875c5e35
WORKDIR /src
COPY gpu-mount-upgrade.patch /patches/gpu-mount-upgrade.patch
RUN git init && git fetch --depth=1 https://github.com/intel/intel-device-plugins-for-kubernetes.git "$INTEL_SOURCE" \
    && git checkout --detach FETCH_HEAD && git apply --unidiff-zero /patches/gpu-mount-upgrade.patch
RUN go test ./pkg/controllers/gpu && CGO_ENABLED=0 go build -trimpath -o /out/intel_deviceplugin_operator ./cmd/operator

FROM alpine:3.24
COPY --from=builder /out/intel_deviceplugin_operator /usr/local/bin/intel_deviceplugin_operator
COPY --from=builder /src/LICENSE /usr/share/licenses/intel-deviceplugin-operator/LICENSE
RUN mkdir -p /usr/share/intel-deviceplugin-operator \
    && printf '%s\n' '0.37.2-pic.1' >/usr/share/intel-deviceplugin-operator/version
COPY --chmod=755 entrypoint.sh /usr/local/bin/entrypoint
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/entrypoint"]
