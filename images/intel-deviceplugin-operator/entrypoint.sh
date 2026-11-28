#!/bin/sh
set -eu
case "${1:-}" in
    sh) exec "$@" ;;
esac
exec /usr/local/bin/intel_deviceplugin_operator "$@"
