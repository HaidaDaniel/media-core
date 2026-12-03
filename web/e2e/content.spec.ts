// Task 0096 end-to-end smoke: the content library screen through the real
// Go binary and built UI. It asserts the unconfigured state and that browser
// library routes require a session; no bearer key is used by the UI.
import { test, expect, type Page } from "@playwright/test";
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { createReadStream, existsSync, mkdtempSync, openSync, readFileSync, rmSync } from "node:fs";
import { createServer, request, type IncomingMessage, type Server, type ServerResponse } from "node:http";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.resolve(here, "..");
const repoRoot = path.resolve(webDir, "..");
const apiPort = 18796;
const webPort = 8796;
const webBase = `http://127.0.0.1:${webPort}`;
const apiHost = `127.0.0.1:${apiPort}`;

let workDir: string;
let apiProc: ChildProcess;
let proxy: Server;
let ownerSecret: string;

async function waitForHttp(url: string, timeoutMs: number): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const ok = await new Promise<boolean>((resolve) => {
      const req = request(url, (resp) => { resp.resume(); resolve(resp.statusCode !== undefined); });
      req.on("error", () => resolve(false));
      req.end();
    });
    if (ok) return;
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error(`timed out waiting for ${url}`);
}

function startProxy(distDir: string): Promise<Server> {
  const mime: Record<string, string> = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css" };
  const server = createServer((req: IncomingMessage, res: ServerResponse) => {
    const url = (req.url ?? "/").split("?")[0];
    if (url.startsWith("/api/")) {
      const proxied = request({ host: "127.0.0.1", port: apiPort, path: req.url, method: req.method, headers: { ...req.headers, host: apiHost, origin: `http://${apiHost}` } }, (resp) => {
        res.writeHead(resp.statusCode ?? 502, resp.headers);
        resp.pipe(res);
      });
      proxied.on("error", () => { res.writeHead(502); res.end(); });
      if (req.method !== "GET" && req.method !== "HEAD") req.pipe(proxied); else proxied.end();
      return;
    }
    const candidate = path.join(distDir, url === "/" ? "index.html" : url);
    const file = candidate.startsWith(distDir) && existsSync(candidate) ? candidate : path.join(distDir, "index.html");
    res.writeHead(200, { "content-type": mime[path.extname(file)] ?? "application/octet-stream" });
    createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(webPort, "127.0.0.1", () => resolve(server)));
}

test.beforeAll(async () => {
  test.setTimeout(240_000);
  workDir = mkdtempSync(path.join(tmpdir(), "media-core-content-e2e-"));
  const binary = path.join(workDir, "media-core");
  execFileSync("go", ["build", "-o", binary, "./cmd/media-core"], { cwd: repoRoot, stdio: "pipe" });
  const stateDir = path.join(workDir, "state");
  execFileSync(binary, ["init", "--state-dir", stateDir], { stdio: "pipe" });
  execFileSync(binary, ["owner", "generate", "--state-dir", stateDir], { stdio: "pipe" });
  ownerSecret = readFileSync(path.join(stateDir, "owner-secret")).toString("hex");
  const distDir = path.join(workDir, "dist");
  execFileSync("pnpm", ["exec", "vite", "build", "--outDir", distDir], { cwd: webDir, stdio: "pipe" });
  const log = openSync(path.join(workDir, "api.log"), "w");
  apiProc = spawn(binary, ["serve", "--state-dir", stateDir, "--listen", `127.0.0.1:${apiPort}`], { cwd: workDir, stdio: ["ignore", log, log] });
  await waitForHttp(`http://${apiHost}/api/v1/works`, 30_000);
  proxy = await startProxy(distDir);
  await waitForHttp(`${webBase}/api/v1/works`, 10_000);
});

test.afterAll(async () => {
  if (proxy !== undefined) await new Promise<void>((resolve) => proxy.close(() => resolve()));
  if (apiProc !== undefined && apiProc.exitCode === null) {
    await new Promise<void>((resolve) => {
      const timer = setTimeout(resolve, 5_000);
      timer.unref();
      apiProc.once("exit", () => resolve());
      apiProc.kill("SIGTERM");
    });
  }
  if (workDir !== undefined) rmSync(workDir, { recursive: true, force: true });
});

async function login(page: Page): Promise<void> {
  await page.goto(`${webBase}/login`);
  await page.getByLabel("Owner secret").fill(ownerSecret);
  await page.getByRole("button", { name: /sign in/i }).click();
  await page.waitForURL(`${webBase}/`);
}

test("content library degrades cleanly and browser routes require a session", async ({ page }) => {
  await login(page);
  await page.getByRole("link", { name: "Content", exact: true }).click();
  await expect(page.getByText("Content library not configured")).toBeVisible();
  const anonymous = await page.context().browser()?.newContext();
  const response = await (anonymous ?? page.context()).request.get(`${webBase}/api/v1/library-browser/status`);
  expect(response.status()).toBe(401);
  await anonymous?.close();
});
