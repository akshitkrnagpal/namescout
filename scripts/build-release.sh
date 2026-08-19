#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: $0 <version> [output-directory]" >&2
  exit 2
}

[[ $# -ge 1 && $# -le 2 ]] || usage

version=${1#v}
output_dir=${2:-dist}
if [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$ ]]; then
  echo "invalid semantic version: $1" >&2
  exit 2
fi

mkdir -p "$output_dir"
output_dir=$(cd "$output_dir" && pwd)
staging_dir=$(mktemp -d "${TMPDIR:-/tmp}/namescout-release.XXXXXX")
trap 'rm -rf "$staging_dir"' EXIT

targets=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
)
archives=()

for target in "${targets[@]}"; do
  os=${target%/*}
  arch=${target#*/}
  target_dir="$staging_dir/${os}_${arch}"
  archive="$output_dir/namescout_${version}_${os}_${arch}.tar.gz"
  archives+=("$(basename "$archive")")
  mkdir -p "$target_dir"

  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build \
    -trimpath \
    -ldflags "-s -w -X main.version=${version}" \
    -o "$target_dir/namescout" .

  COPYFILE_DISABLE=1 tar -C "$target_dir" -czf "$archive" namescout
done

if command -v sha256sum >/dev/null 2>&1; then
  (cd "$output_dir" && sha256sum "${archives[@]}") > "$output_dir/checksums.txt"
elif command -v shasum >/dev/null 2>&1; then
  (cd "$output_dir" && shasum -a 256 "${archives[@]}") > "$output_dir/checksums.txt"
else
  echo "sha256sum or shasum is required" >&2
  exit 1
fi

cat "$output_dir/checksums.txt"
