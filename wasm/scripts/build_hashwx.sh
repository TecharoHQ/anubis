#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# The same fixed module supplies the browser compiler, verifier and JS interpreter.
mkdir -p web/static/hashwx web/js/gen/wasm2js
# Remote architecture tests receive these artifacts from the build host.
outputs=(web/static/hashwx/hashwx.wasm web/js/gen/wasm2js/hashwx.wasm.js web/static/hashwx/LICENSE web/static/hashwx/COPYING)
newest_src="$(mtimes ./wasm/hashwx ./wasm/scripts/build_hashwx.sh ./wasm/scripts/lib.sh -type f | sort -n | tail -1)"
complete=1
for file in "${outputs[@]}"; do [ -s "$file" ] || complete=0; done
if [ "$complete" = 1 ]; then
  oldest_dst="$(mtimes "${outputs[@]}" | sort -n | head -1)"
  if awk "BEGIN { exit !($newest_src <= $oldest_dst) }"; then
    echo "HashWX artifacts are up to date, skipping build"
    exit 0
  fi
fi
command -v zig >/dev/null
work="$(mktemp -d ./web/static/hashwx/.build.XXXXXX)"
trap 'rm -rf "$work"' EXIT
src=wasm/hashwx/vendor
# Zig's default 16 MiB wasm stack makes every wazero instantiation reserve 257
# pages (~38 MiB allocated, several ms) for a verifier that needs 16 KiB of arena.
# A 1 MiB stack and 2 MiB initial memory are enough; see wasm/hashwx_bench_test.go.
zig cc -target wasm32-wasi -mcpu=mvp -mexec-model=reactor -O3 -g0 -Wl,--strip-all \
  -Wl,--initial-memory=2097152 -Wl,-z,stack-size=1048576 -DNDEBUG \
  -I "$src/include" -I "$src/src" \
  "$src/src/compiler.c" "$src/src/compiler_wasm.c" "$src/src/context.c" \
  "$src/src/hashwx.c" "$src/src/program.c" "$src/src/program_exec.c" \
  "$src/src/siphash_rng.c" wasm/hashwx/bridge.c -o "$work/hashwx.wasm"

run_binaryen() {
  local tool="$1"
  shift
  if command -v "$tool" >/dev/null 2>&1; then
    "$tool" "$@"
  elif command -v wasmtime >/dev/null 2>&1; then
    wasmtime run -W exceptions=y --dir . "./utils/wasm/wasm2js/${tool}_130.wasm" "$@"
  elif node_runs_wasm; then
    node --no-warnings ./wasm/scripts/execer.mjs "./utils/wasm/wasm2js/${tool}_130.wasm" "$@"
  else
    go run ./utils/cmd/wazero-exec "./utils/wasm/wasm2js/${tool}_130.wasm" "$@"
  fi
}

# Zig builds libc for the MVP target too; validate without extension-lowering passes.
run_binaryen wasm-opt "$work/hashwx.wasm" -mvp --strip-target-features -o "$work/mvp.wasm"
mv "$work/mvp.wasm" "$work/hashwx.wasm"
run_binaryen wasm2js "$work/hashwx.wasm" -all -O2 -o "$work/hashwx.wasm.js"
cp "$work/hashwx.wasm" web/static/hashwx/hashwx.wasm
cp "$work/hashwx.wasm.js" web/js/gen/wasm2js/hashwx.wasm.js
cp "$src/LICENSE" web/static/hashwx/LICENSE
cp "$src/COPYING" web/static/hashwx/COPYING
