import process from "node:process";
import map from "lodash/map.js";
import { spawn } from "node:child_process";

const commands = [
  ["vite", ["build", "--watch"]],
  ["tsc", ["-p", "tsconfig.build.json", "--watch"]],
];
const processes = map(commands, ([command, args]) => spawn(command, args, { stdio: "inherit", shell: process.platform === "win32" }));
let stopping = false;
const stop = (code = 0) => {
  if (stopping) return;
  stopping = true;
  for (const child of processes) child.kill("SIGTERM");
  process.exitCode = code;
};
for (const child of processes) child.on("exit", (code) => { if (!stopping) stop(code ?? 1); });
process.on("SIGINT", () => stop(0));
process.on("SIGTERM", () => stop(0));
