# CloudNativePG Barman Cloud plugin with Go 1.27

This image rebuilds the unchanged CloudNativePG Barman Cloud plugin v0.16.0
from its pinned upstream commit with Go 1.27.5. The upstream v0.16.0 Go module
targets Go 1.26.6. The newer compiler supplies the standard-library ML-DSA
certificate parsing and TLS support needed before the plugin can consume
post-quantum certificates.

Use this image with the matching `cloudnative-pg-plugin-barman-cloud-sidecar`
image. The sidecar keeps the upstream Python and Barman runtime and replaces
only its Go manager binary with the same Go 1.27.5 build.
