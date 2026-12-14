#!/bin/bash

# Verifies that every dynamically linked ELF file in a glibc-based container
# rootfs has all of its shared library dependencies resolvable by the glibc
# dynamic loader shipped in that rootfs.
#
# The loader is run in list mode inside a chroot of the container rootfs, so
# the container's own ld.so.conf, ld.so.cache, RPATH/RUNPATH and symlinks are
# honored exactly as they would be at runtime on Talos.
#
# Usage: check-glibc-libs <container-rootfs>

set -euo pipefail

if [ $# -ne 1 ]; then
  echo "usage: $0 <container-rootfs>" >&2
  exit 2
fi

root="${1%/}"

loader=""

for candidate in "${root}"/usr/local/lib/ld-linux-*.so.*; do
  if [ -f "${candidate}" ]; then
    loader="/${candidate#"${root}"/}"

    break
  fi
done

if [ -z "${loader}" ]; then
  echo "no glibc dynamic loader found in ${root}/usr/local/lib" >&2
  exit 1
fi

checked=0
failed=0

while IFS= read -r -d '' file; do
  # only ELF files
  [ "$(head -c 4 "${file}" | od -An -c | tr -d ' ')" = '177ELF' ] || continue

  path="/${file#"${root}"/}"

  # capture the output first: piping readelf into `grep -q` under pipefail
  # fails on SIGPIPE and would silently skip the file
  if ! dynamic=$(readelf -d "${file}" 2>&1); then
    failed=$((failed + 1))

    echo "FAIL: ${path}: readelf failed"
    sed 's/^/    /' <<<"${dynamic}"

    continue
  fi

  # only dynamically linked objects which have dependencies
  grep -q '(NEEDED)' <<<"${dynamic}" || continue

  checked=$((checked + 1))

  if ! output=$(chroot "${root}" "${loader}" --list "${path}" 2>&1) || grep -qE 'not found|error while loading' <<<"${output}"; then
    failed=$((failed + 1))

    echo "FAIL: ${path}"
    sed 's/^/    /' <<<"${output}"
  fi
done < <(find "${root}" -type f -print0 | sort -z)

echo "checked ${checked} ELF files in ${root} with ${loader}, ${failed} failed"

if [ "${failed}" -ne 0 ]; then
  exit 1
fi
