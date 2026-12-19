import process from "node:process";
import { readFile, readdir } from "node:fs/promises";
import { extname, join, relative, resolve } from "node:path";

const root = resolve(process.cwd());
const projectRoot = join(root, "projects");
const libraryRoot = join(root, "libs");
const failures = [];
const sourceExtensions = new Set([".ts", ".tsx", ".js", ".jsx"]);

const collect = async (directory) => {
  const entries = await readdir(directory, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) {
      if (["node_modules", "dist", ".storybook-static"].includes(entry.name)) continue;
      files.push(...await collect(path));
    } else if (sourceExtensions.has(extname(entry.name))) files.push(path);
  }
  return files;
};

const checkImports = async (directory, kind) => {
  for (const file of await collect(directory)) {
    const source = await readFile(file, "utf8");
    const importPaths = [...source.matchAll(/(?:from\s*|import\s*\()\s*["']([^"']+)["']/gu)].map((match) => match[1] ?? "");
    for (const path of importPaths) {
      if (kind === "library" && /(?:^|\/)projects\/(?:school|internal-tool)(?:\/|$)/u.test(path)) failures.push(`${relative(root, file)} imports a project: ${path}`);
      if (kind === "project" && path.startsWith("@groovehub/school")) failures.push(`${relative(root, file)} references School project package internally: ${path}`);
      if (kind === "school" && path.includes("projects/internal-tool")) failures.push(`${relative(root, file)} imports Internal Tool project: ${path}`);
      if (kind === "internal-tool" && path.includes("projects/school")) failures.push(`${relative(root, file)} imports School project: ${path}`);
      if (kind === "project" && path.startsWith("../../libs/")) failures.push(`${relative(root, file)} reaches library source instead of its package export: ${path}`);
    }
  }
};

await checkImports(libraryRoot, "library");
for (const project of ["school", "internal-tool"]) await checkImports(join(projectRoot, project), project);
const packageJson = JSON.parse(await readFile(join(libraryRoot, "package.json"), "utf8"));
for (const path of Object.keys(packageJson.exports ?? {})) {
  if (path.includes("*") || path.endsWith("/")) failures.push(`Library export is not explicit: ${path}`);
}
if (packageJson.dependencies?.react || packageJson.dependencies?.["react-dom"]) failures.push("React must stay a peer dependency of the shared library");
if (failures.length) {
  process.stderr.write(`${failures.join("\n")}\n`);
  process.exitCode = 1;
} else process.stdout.write("Frontend dependency boundaries and explicit exports passed.\n");
