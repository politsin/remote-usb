import { execFile } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

await execFileAsync("git", ["config", "core.hooksPath", ".githooks"], {
  cwd: root,
});
console.log("Configured git core.hooksPath to .githooks");
