#!/bin/sh
if [ "${1-}" = "sh" ]; then
  shift
  exec /bin/busybox sh "$@"
fi
exec /manager.bin "$@"
