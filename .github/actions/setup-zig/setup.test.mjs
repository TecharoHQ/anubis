// cspell:ignore esac
import assert from "node:assert/strict";
import {
  mkdtempSync,
  writeFileSync,
  readFileSync,
  symlinkSync,
  rmSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { spawnSync } from "node:child_process";
import { test } from "node:test";

const script = fileURLToPath(new URL("./setup.sh", import.meta.url));
const verifier = fileURLToPath(new URL("./verify.mjs", import.meta.url));
const hosts = [
  [
    "Linux",
    "x86_64",
    "x86_64-linux",
    "3581863e3cbcfd0fce0efc682ce7e9e93da96668a977791d356a26d2a7e9b17a",
  ],
  [
    "Linux",
    "aarch64",
    "aarch64-linux",
    "a1546d5646eb184437918d6635ca6b762a0e889eac09cef720ee7a1ed3fe7795",
  ],
  [
    "Darwin",
    "x86_64",
    "x86_64-macos",
    "9af07b20319fbd0c92ee46ad23e81d6a782b1aaea2cfb8dcbff35f1d2c7ddbb7",
  ],
  [
    "Darwin",
    "arm64",
    "aarch64-macos",
    "75f1bc7a1e9852f17ec9a0c1895f767c4ec56d46bc8a834920eece1d0359dd8d",
  ],
];

for (const [system, machine, target, checksum] of hosts) {
  test(`${system}/${machine} selects the pinned archive and checksum`, () => {
    const dir = mkdtempSync(join(tmpdir(), "zig installer "));
    const bin = join(dir, "bin");
    assert.equal(spawnSync("/bin/mkdir", [bin]).status, 0);
    const write = (name, text) =>
      writeFileSync(join(bin, name), `#!/bin/bash\nset -eu\n${text}\n`, {
        mode: 0o755,
      });
    try {
      for (const name of ["bash", "mkdir", "chmod"])
        symlinkSync(`/bin/${name}`, join(bin, name));
      const dirname = spawnSync("/bin/bash", ["-c", "command -v dirname"], {
        encoding: "utf8",
      }).stdout.trim();
      symlinkSync(dirname, join(bin, "dirname"));
      write(
        "uname",
        'case "$1" in -s) echo "$TEST_SYSTEM";; -m) echo "$TEST_MACHINE";; *) exit 1;; esac',
      );
      write(
        "curl",
        `url= output=
while [ "$#" -gt 0 ]; do
 case "$1" in https://*) url="$1";; -o) shift; output="$1";; esac
 shift
done
[ "$url" = "$TEST_URL" ]
printf 'archive' > "$output"`,
      );
      write(
        "node",
        `[ "$1" = "$TEST_VERIFIER" ]
[ "$2" = "$RUNNER_TEMP/zig-$TEST_TARGET-0.17.1.tar.xz" ]
[ "$3" = "$TEST_CHECKSUM" ]
[ -s "$2" ]`,
      );
      write(
        "tar",
        `destination= previous=
for arg in "$@"; do
 if [ "$previous" = -C ]; then destination="$arg"; fi
 previous="$arg"
done
printf '#!/bin/sh\\necho 0.17.1\\n' > "$destination/zig"
chmod +x "$destination/zig"`,
      );
      const pathFile = join(dir, "github-path");
      const result = spawnSync("/bin/bash", [script], {
        env: {
          ...process.env,
          PATH: bin,
          RUNNER_TEMP: dir,
          GITHUB_PATH: pathFile,
          TEST_SYSTEM: system,
          TEST_MACHINE: machine,
          TEST_TARGET: target,
          TEST_CHECKSUM: checksum,
          TEST_VERIFIER: verifier,
          TEST_URL: `https://ziglang.org/download/0.17.1/zig-${target}-0.17.1.tar.xz`,
        },
        encoding: "utf8",
      });
      assert.equal(result.status, 0, result.stderr);
      assert.equal(result.stdout.trim(), "0.17.1");
      assert.equal(
        readFileSync(pathFile, "utf8").trim(),
        join(dir, `zig-${target}-0.17.1`),
      );
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });
}

const knownSHA256 =
  "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad";
for (const [name, digest, exists, valid] of [
  ["valid checksum", knownSHA256, true, true],
  ["mismatched checksum", "00".repeat(32), true, false],
  ["malformed checksum", "bad", true, false],
  ["missing archive", knownSHA256, false, false],
]) {
  test(`archive verifier handles ${name}`, () => {
    const dir = mkdtempSync(join(tmpdir(), "zig checksum "));
    try {
      const archive = join(dir, "archive.tar.xz");
      if (exists) writeFileSync(archive, "abc");
      const result = spawnSync(process.execPath, [verifier, archive, digest], {
        encoding: "utf8",
      });
      assert.equal(result.status === 0, valid, result.stderr);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });
}
