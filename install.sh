#!/usr/bin/env bash
set -Eeuo pipefail

# One-command bootstrap for the published, checksummed Linux amd64 release.
REPOSITORY="yusuijiang01-orz/s-ui"
RELEASE_TAG="v1.6.10-traffic-guard.10"
ASSET="s-ui-linux-amd64.tar.gz"
BASE_URL="https://github.com/$REPOSITORY/releases/download/$RELEASE_TAG"

[[ "$(id -u)" -eq 0 ]] || { echo "Run this installer as root." >&2; exit 1; }
[[ "$(uname -s)" == Linux && "$(uname -m)" == x86_64 ]] || {
  echo "This release currently supports Linux amd64 only." >&2
  exit 1
}

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

download() {
  local url="$1" output="$2"
  if command -v curl >/dev/null 2>&1; then
    curl --fail --location --silent --show-error --retry 3 "$url" -o "$output"
  elif command -v wget >/dev/null 2>&1; then
    wget --quiet -O "$output" "$url"
  else
    echo "Install curl or wget, then run this installer again." >&2
    return 1
  fi
}

download "$BASE_URL/$ASSET" "$tmp_dir/$ASSET"
download "$BASE_URL/SHA256SUMS" "$tmp_dir/SHA256SUMS"
grep -E '^[0-9a-fA-F]{64}[[:space:]]+\*?s-ui-linux-amd64\.tar\.gz$' \
  "$tmp_dir/SHA256SUMS" > "$tmp_dir/asset.sha256" || {
  echo "The release has no checksum entry for $ASSET." >&2
  exit 1
}
(cd "$tmp_dir" && sha256sum --check --status asset.sha256) || {
  echo "Release archive checksum verification failed." >&2
  exit 1
}

tar -xzf "$tmp_dir/$ASSET" -C "$tmp_dir"
bash "$tmp_dir/s-ui/install-traffic-guard.sh"
