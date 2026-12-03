import { createHash } from "node:crypto";
import { createReadStream } from "node:fs";

const [archive, expected] = process.argv.slice(2);
if (!archive || !/^[a-f0-9]{64}$/.test(expected ?? "")) {
  throw new Error("Expected an archive path and SHA256 checksum");
}
const hash = createHash("sha256");
for await (const chunk of createReadStream(archive)) hash.update(chunk);
if (hash.digest("hex") !== expected) {
  throw new Error(`SHA256 checksum mismatch: ${archive}`);
}
