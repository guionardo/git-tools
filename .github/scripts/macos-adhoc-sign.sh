#!/bin/sh
# Full ad-hoc sign darwin binaries for GoReleaser's binary_signs hook.
# macOS 26+ rejects linker-signed ad-hoc binaries; `codesign --sign -` produces
# a complete ad-hoc signature. Non-darwin artifacts are left untouched.
set -eu

target=$1
binary=$2
case "$target" in
darwin_*) ;;
*) exit 0 ;;
esac

codesign --force --sign - "$binary"
