#!/usr/bin/env bash
# Retry registry transport failures without changing the immutable test image.
set -euo pipefail

image="${1:?immutable image reference required}"
platform="${2:?platform required}"
if [[ ! "$image" =~ ^[^[:space:]@]+@sha256:[0-9a-f]{64}$ ]]; then
  echo 'An immutable sha256 image reference is required' >&2
  exit 2
fi

for attempt in 1 2 3; do
  if docker pull --platform "$platform" "$image"; then
    exit 0
  fi
  if (( attempt == 3 )); then
    echo 'Pinned image pull failed after three attempts' >&2
    exit 1
  fi
  echo "Pinned image pull failed; retrying attempt $((attempt + 1))/3" >&2
  sleep "$((attempt * 2))"
done
