package wasm

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashWXBuildRecovery(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"build_hashwx.sh", "lib.sh"} {
		data, err := os.ReadFile(filepath.Join("scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		write("wasm/scripts/"+name, string(data))
	}
	write("wasm/hashwx/vendor/LICENSE", "license")
	write("wasm/hashwx/vendor/COPYING", "gpl")
	write("bin/zig", `#!/usr/bin/env bash
set -eu
if [ "${FAIL_ZIG:-}" = 1 ];then exit 9;fi
previous=
for arg in "$@";do
 if [ "$previous" = -o ];then echo wasm > "$arg";fi
 previous="$arg"
done
`)
	for _, tool := range []string{"wasm-opt", "wasm2js"} {
		write("bin/"+tool, `#!/usr/bin/env bash
set -eu
if [ "${FAIL_BINARYEN:-}" = 1 ];then exit 8;fi
input= previous=
for arg in "$@";do
 if [ "$previous" = -o ];then cp "$input" "$arg";fi
 if [[ "$arg" == *.wasm ]] && [ -z "$input" ];then input="$arg";fi
 previous="$arg"
done
`)
	}
	run := func(failZig, failBinaryen bool) (string, error) {
		t.Helper()
		cmd := exec.Command("bash", "wasm/scripts/build_hashwx.sh")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "PATH="+filepath.Join(root, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
		if failZig {
			cmd.Env = append(cmd.Env, "FAIL_ZIG=1")
		}
		if failBinaryen {
			cmd.Env = append(cmd.Env, "FAIL_BINARYEN=1")
		}
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run(false, true); err == nil {
		t.Fatalf("failed build succeeded: %s", out)
	}
	if out, err := run(false, false); err != nil {
		t.Fatalf("recovery: %v %s", err, out)
	}
	// Prebuilt artifacts must be usable without invoking Zig on target hosts.
	if out, err := run(true, true); err != nil || !strings.Contains(out, "up to date") {
		t.Fatalf("cache: %v %s", err, out)
	}
	if err := os.Remove(filepath.Join(root, "web/js/gen/wasm2js/hashwx.wasm.js")); err != nil {
		t.Fatal(err)
	}
	if out, err := run(true, false); err == nil || strings.Contains(out, "up to date") {
		t.Fatalf("partial artifacts cached: %v %s", err, out)
	}
	if out, err := run(false, false); err != nil {
		t.Fatalf("partial recovery: %v %s", err, out)
	}
}
