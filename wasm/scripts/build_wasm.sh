#!/usr/bin/env bash

set -euo pipefail
shopt -s nullglob

source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

src_dirs=(./wasm/pow ./wasm/pow-common ./wasm/anubis ./wasm/scripts ./Cargo.toml ./Cargo.lock ./utils/wasm/wasm2js/wasm-opt_130.wasm)
dst_dirs=(./web/static/wasm/simd128 ./web/static/wasm/baseline ./web/static/wasm/mvp)
completion_marker=./web/static/wasm/.build-complete

# rustc enables reference-types, multivalue and friends by default for
# wasm32-unknown-unknown. With reference-types on, LLVM encodes the call_indirect
# table index as an overlong LEB128 (80 80 80 80 00) rather than the MVP's single
# reserved 0x00 byte. Engines predating the proposal read one byte, see 0x80, and
# refuse to compile the module:
#
#	CompileError: expected table index 0, found 128
#
# Clearing the features with -Ctarget-feature is not enough, because the shipped
# std rlibs are already encoded that way; fixing it at the source would mean
# rebuilding std on nightly. Instead each module is round-tripped through wasm-opt
# against the feature set that its oldest supported browser actually implements.
# That re-emits the MVP call_indirect encoding, and makes wasm-opt reject the
# module outright if it ever picks up a feature not on the list, so a toolchain
# upgrade becomes a loud build failure rather than a browser that cannot start.
#
# Keep the existing tiers a pure decode/re-encode. The MVP tier uses explicit
# lowering passes only; the wasm build of wasm-opt exhausts its stack on -O2.
#
# Chrome shipped sign-ext and mutable-globals in 74, bulk-memory and
# nontrapping-fptoint in 75, multivalue in 85 and simd in 91.
baseline_features="-mvp --enable-sign-ext --enable-mutable-globals --enable-bulk-memory --enable-nontrapping-float-to-int"
simd128_features="${baseline_features} --enable-multivalue --enable-simd"

# Check every algorithm in every tier before trusting timestamps. A failed build
# can leave a directory populated with only some of its modules.
all_modules_present() {
	local manifest module dir
	for manifest in ./wasm/pow/*/Cargo.toml; do
		module="$(basename "$(dirname "${manifest}")")"
		for dir in "${dst_dirs[@]}"; do
			[ -s "${dir}/${module}.wasm" ] || return 1
		done
	done
}

run_wasm_opt() {
	if command -v wasm-opt 2>&1 >/dev/null; then
		wasm-opt "$@"
	elif command -v wasmtime 2>&1 >/dev/null; then
		wasmtime run -W exceptions=y --dir . ./utils/wasm/wasm2js/wasm-opt_130.wasm "$@"
	elif node_runs_wasm; then
		node --no-warnings ./wasm/scripts/execer.mjs ./utils/wasm/wasm2js/wasm-opt_130.wasm "$@"
	else
		go run ./utils/cmd/wazero-exec ./utils/wasm/wasm2js/wasm-opt_130.wasm "$@"
	fi
}

copy_modules() {
	local src="${1}" dst="${2}"

	local files=("${src}"/*.wasm)
	if [ "${#files[@]}" -eq 0 ]; then
		echo "cargo built no modules in ${src}" >&2
		exit 1
	fi

	cp -vf "${files[@]}" "${dst}"
}

# reencode DIR FEATURE_FLAGS... rewrites every module in DIR against FEATURE_FLAGS.
reencode() {
	local dir="${1}"
	shift

	local files=("${dir}"/*.wasm)
	if [ "${#files[@]}" -eq 0 ]; then
		echo "no modules to re-encode in ${dir}" >&2
		exit 1
	fi

	local out err
	for fname in "${files[@]}"; do
		out="$(mktemp "${fname}.XXXXXX")"
		err="$(mktemp)"
		# stderr is held back because wasm-opt warns on every module that no passes
		# were specified.
		if ! run_wasm_opt "$@" "${fname}" -o "${out}" 2>"${err}"; then
			cat "${err}" >&2
			rm -f "${out}" "${err}"
			echo "wasm-opt rejected ${fname}" >&2
			exit 1
		fi
		rm -f "${err}"
		mv -f "${out}" "${fname}"
	done
}

# Newest source file timestamp (unix seconds).
newest_src="$(mtimes "${src_dirs[@]}" -type f | sort -n | tail -1)"

# Oldest destination file timestamp (unix seconds). Empty if no outputs exist yet
# (e.g. the output dirs haven't been created, in which case find would error out).
oldest_dst="$(mtimes "${dst_dirs[@]}" -type f -name '*.wasm' 2>/dev/null | sort -n | head -1 || true)"

if [ -f "$completion_marker" ] && all_modules_present && [ -n "$oldest_dst" ] && awk "BEGIN { exit !($newest_src <= $oldest_dst) }"; then
	echo "wasm artifacts are up to date, skipping build"
	exit 0
fi

mkdir -p "${dst_dirs[@]}"
rm -f "$completion_marker"

cargo clean --quiet

# With simd128
RUSTFLAGS='-C target-feature=+simd128' cargo build --quiet --release --target wasm32-unknown-unknown
copy_modules ./target/wasm32-unknown-unknown/release ./web/static/wasm/simd128
reencode ./web/static/wasm/simd128 ${simd128_features}

cargo clean --quiet

# Without simd128
cargo build --quiet --release --target wasm32-unknown-unknown
copy_modules ./target/wasm32-unknown-unknown/release ./web/static/wasm/baseline
reencode ./web/static/wasm/baseline ${baseline_features}

# Derive MVP from the non-SIMD build without a third Cargo compilation. Lower
# extensions while they are enabled, then validate and re-encode with MVP alone.
# Stripping stale compiler feature metadata prevents re-enabling extensions.
copy_modules ./web/static/wasm/baseline ./web/static/wasm/mvp
reencode ./web/static/wasm/mvp ${baseline_features} \
	--llvm-memory-copy-fill-lowering \
	--signext-lowering \
	--llvm-nontrapping-fptoint-lowering \
	--strip-target-features
reencode ./web/static/wasm/mvp -mvp

cargo clean --quiet
touch "$completion_marker"
