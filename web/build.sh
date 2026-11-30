#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")"

LICENSE='/*
@licstart  The following is the entire license notice for the
JavaScript code in this page.

Copyright (c) 2025 Xe Iaso <xe.iaso@techaro.lol>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.

Includes code from https://github.com/aws/aws-sdk-js-crypto-helpers which is
used under the terms of the Apache 2 license.

@licend  The above is the entire license notice
for the JavaScript code in this page.
*/'

# Copy localization files to static directory
mkdir -p static/locales
cp ../lib/localization/locales/*.json static/locales/

shopt -s nullglob globstar

for file in js/*.ts js/worker/*.ts; do
	out="static/${file}"
	if [[ "$file" == *.ts ]]; then
		out="static/${file%.ts}.mjs"
	fi

	mkdir -p "$(dirname "$out")"

	license_banner="$LICENSE"
	if [ "$file" = js/worker/hashwx.ts ]; then
		license_banner+=$'\n/*! HashWX copyright 2020-2026 tevador <tevador@gmail.com>; LGPL-3.0-or-later. License: ../../hashwx/LICENSE; GPL: ../../hashwx/COPYING. Source: https://github.com/tevador/hashwx/tree/74b567a31276a4c5d7cb232a5b7639467f49f961 ; integration source: https://github.com/TecharoHQ/anubis/tree/main/wasm/hashwx */'
	fi
	esbuild "$file" --sourcemap --bundle --minify --target=chrome66 --outfile="$out" --banner:js="$license_banner"
	gzip -f -k -n "$out"
	zstd -f -k --ultra -22 "$out"
	brotli -fZk "$out"
done
