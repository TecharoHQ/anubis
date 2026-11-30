#!/usr/bin/env bash
set -euo pipefail
version=0.17.1
case "$(uname -s)/$(uname -m)" in
  Linux/x86_64)
    target=x86_64-linux
    checksum=3581863e3cbcfd0fce0efc682ce7e9e93da96668a977791d356a26d2a7e9b17a
    ;;
  Linux/aarch64|Linux/arm64)
    target=aarch64-linux
    checksum=a1546d5646eb184437918d6635ca6b762a0e889eac09cef720ee7a1ed3fe7795
    ;;
  Darwin/x86_64)
    target=x86_64-macos
    checksum=9af07b20319fbd0c92ee46ad23e81d6a782b1aaea2cfb8dcbff35f1d2c7ddbb7
    ;;
  Darwin/arm64)
    target=aarch64-macos
    checksum=75f1bc7a1e9852f17ec9a0c1895f767c4ec56d46bc8a834920eece1d0359dd8d
    ;;
  *) echo "Unsupported Zig host" >&2; exit 1 ;;
esac
archive="${RUNNER_TEMP}/zig-${target}-${version}.tar.xz"
curl --fail --location --retry 3 "https://ziglang.org/download/${version}/zig-${target}-${version}.tar.xz" -o "$archive"
if command -v sha256sum >/dev/null 2>&1; then
  echo "$checksum  $archive" | sha256sum --check
else
  echo "$checksum  $archive" | shasum -a 256 --check
fi
destination="${RUNNER_TEMP}/zig-${target}-${version}"
mkdir -p "$destination"
tar -xJf "$archive" --strip-components=1 -C "$destination"
"$destination/zig" version
echo "$destination" >> "$GITHUB_PATH"
