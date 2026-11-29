#!/usr/bin/env sh

set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
GO_VERSION=$(awk '$1 == "go" { print $2; exit }' "$script_dir/../../go.mod")
test -n "$GO_VERSION"
export GO_VERSION

cd "$script_dir"
exec docker buildx bake "$@"
