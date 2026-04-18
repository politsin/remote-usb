import { readdir, readFile, stat } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const maxLines = 500;
const sourceRoots = ["server", "src", "scripts"];
const ignoredDirs = new Set([
  ".git",
  ".angular",
  "node_modules",
  "dist",
  "coverage",
  "webcam-ui",
]);
const textExtensions = new Set([
  ".ts",
  ".tsx",
  ".html",
  ".css",
  ".scss",
  ".md",
]);

async function walk(dir: string): Promise<string[]> {
  const entries = await readdir(dir, { withFileTypes: true });
  const results: string[] = [];

  for (const entry of entries) {
    if (ignoredDirs.has(entry.name)) {
      continue;
    }

    const target = path.join(dir, entry.name);

    if (entry.isDirectory()) {
      results.push(...(await walk(target)));
    } else {
      results.push(target);
    }
  }

  return results;
}

function isProjectSource(filePath: string): boolean {
  return sourceRoots.some((segment: string) =>
    filePath.startsWith(path.join(root, segment)),
  );
}

const files = await walk(root);
const problems: string[] = [];

for (const filePath of files) {
  const extension = path.extname(filePath);

  if (
    (extension === ".js" ||
      extension === ".jsx" ||
      extension === ".mjs" ||
      extension === ".cjs") &&
    isProjectSource(filePath)
  ) {
    problems.push(
      `Manual JS source is forbidden: ${path.relative(root, filePath)}`,
    );
  }

  if (!textExtensions.has(extension)) {
    continue;
  }

  const content = await readFile(filePath, "utf8");
  const lineCount = content.split("\n").length;

  if (lineCount > maxLines) {
    problems.push(
      `File is longer than ${maxLines} lines: ${path.relative(root, filePath)} (${lineCount})`,
    );
  }
}

const frontendSourceRoot = path.join(root, "src");
const frontendFiles = files.filter(
  (filePath: string) =>
    filePath.startsWith(frontendSourceRoot) && filePath.endsWith(".ts"),
);
const frontendOutputRoot = path.join(root, "dist", "webcam");

if (frontendFiles.length === 0) {
  problems.push("Missing TypeScript frontend sources in src");
} else {
  try {
    const outputStat = await stat(frontendOutputRoot);

    for (const sourceFile of frontendFiles) {
      const sourceStat = await stat(sourceFile);

      if (sourceStat.mtimeMs > outputStat.mtimeMs) {
        problems.push(
          `Frontend build is stale for ${path.relative(root, sourceFile)}`,
        );
      }
    }
  } catch {
    problems.push("Missing frontend build output in dist/webcam");
  }
}

if (problems.length > 0) {
  console.error(problems.join("\n"));
  process.exit(1);
}
