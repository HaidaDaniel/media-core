// Explicit entry point only. The normal single-repository suite never
// reports this two-repository scenario as passing or as a silent skip.
import { defineConfig } from "@playwright/test";
import path from "node:path";
import { fileURLToPath } from "node:url";

const session = process.env.W1_SESSION;
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../../tmp/apk");
if (!session || path.dirname(session) !== root || !/^watch-qualification\.[a-zA-Z0-9]+$/.test(path.basename(session))) {
  throw new Error("Use tests/integration/run-watch-qualification.sh with explicit candidates");
}
export default defineConfig({
  testDir: ".",
  testMatch: "**/watchQualification.ts",
  workers: 1,
  retries: 0,
  reporter: "list",
  outputDir: path.join(session, "playwright"),
  timeout: 150_000,
  use: { headless: true, viewport: { width: 940, height: 900 }, timezoneId: "UTC" },
});
