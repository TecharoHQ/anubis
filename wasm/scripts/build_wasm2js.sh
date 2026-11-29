#!/usr/bin/env bash

set -euo pipefail
shopt -s nullglob

source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

WASM2JS_VERSION="130"
WASM2JS_FLAGS="-all --strip-debug --rse --rereloop --optimize-for-js --flatten --dce --dfo --fpcast-emu --denan --dealign --remove-imports --remove-unused-names --remove-unused-brs --reorder-functions --reorder-locals --strip-target-features --untee --vacuum -s 4 -ffm -lmu -tnh -iit -n"
src_dirs=(./web/static/wasm/baseline ./wasm/scripts/build_wasm2js.sh)
dst_dirs=(./web/js/gen/wasm2js)

# Newest source file timestamp (unix seconds).
newest_src="$(mtimes "${src_dirs[@]}" -type f | sort -n | tail -1)"

# Oldest destination file timestamp (unix seconds). Empty if no outputs exist yet
# (e.g. the output dirs haven't been created, in which case find would error out).
oldest_dst="$(mtimes "${dst_dirs[@]}" -type f -name '*.wasm.js' 2>/dev/null | sort -n | head -1 || true)"

if all_populated '*.wasm.js' "${dst_dirs[@]}" && [ -n "$oldest_dst" ] && awk "BEGIN { exit !($newest_src <= $oldest_dst) }"; then
	echo "wasm2js artifacts are up to date, skipping build"
	exit 0
fi

run_wasm2js() {
	if command -v wasm2js 2>&1 >/dev/null; then
		echo ">> wasm2js (sys) ${*}"
		wasm2js $WASM2JS_FLAGS $*
	elif command -v wasmtime 2>&1 >/dev/null; then
		echo ">> wasm2js (wasmtime) ${*}"
		wasmtime run -W exceptions=y --dir . ./utils/wasm/wasm2js/wasm2js_130.wasm $WASM2JS_FLAGS $*
	elif node_runs_wasm; then
		echo ">> node execer.mjs ${*}"
		node --no-warnings ./wasm/scripts/execer.mjs ./utils/wasm/wasm2js/wasm2js_130.wasm $WASM2JS_FLAGS $*
	else
		echo ">> wasm2js (wazero-exec, slow) ${*}"
		go run ./utils/cmd/wazero-exec ./utils/wasm/wasm2js/wasm2js_130.wasm $WASM2JS_FLAGS $*
	fi
}

mkdir -p ./web/js/gen/wasm2js

srcs=(./web/static/wasm/baseline/*.wasm)
if [ "${#srcs[@]}" -eq 0 ]; then
	echo "no modules in ./web/static/wasm/baseline, run wasm/scripts/build_wasm.sh first" >&2
	exit 1
fi

for fname in "${srcs[@]}"; do
	output="./web/js/gen/wasm2js/$(basename "${fname}").js"
	run_wasm2js "${fname}" -o "${output}"
	# wasm2js emits an import of the anubis host module on line 1; replace it with
	# the worker progress bridge. Use a temp file rather than sed -i because BSD sed
	# reads the next argument as a mandatory backup suffix and GNU sed does not.
	tmp="$(mktemp)"
	sed '1s$.*$import * as anubis from "@lib/wasm2js-progress";$' "${output}" >"${tmp}"
	mv -f "${tmp}" "${output}"
done
