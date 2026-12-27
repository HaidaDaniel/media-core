// The real built SPA, Go session service and SQLite use temporary state.
// Only the external MCP tools are synthetic. No source ever leaves loopback.
import { expect, type APIRequestContext, type Page } from "@playwright/test";
import { execFile, execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { createServer, type Server } from "node:http";
import { promisify } from "node:util";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const web = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const repo = path.dirname(web);
const token = "synthetic-loopback-watcher-only-for-e2e";
const url = "https://ncode.syosetu.com/n1234a/";

async function listen(server: Server) {
  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  const addr = server.address();
  if (!addr || typeof addr === "string") throw new Error("No loopback address");
  return "127.0.0.1:" + addr.port;
}

export class WatchFixture {
  private dir = mkdtempSync(path.join(tmpdir(), "mc-watch-"));
  private secret = "";
  private server?: ChildProcess;
  private mcp?: Server;
  origin = "";
  state = "available";
  adds = 0;
  changes = 0;
  enabled = true;
  seconds = 3600;
  scans = 0;
  scanGate?: Promise<void>;
  sparse = false;
  private endpoint = "";

  // Seed a sparse plan through the production tick. No downloader,
  // text permission, real provider or service installation is involved.
  async seedInventory() {
    if (!this.sparse || !this.endpoint) throw new Error("Start the sparse fixture first");
    const clean = Object.fromEntries(Object.entries(process.env).filter(([k]) => !k.startsWith("MEDIA_CORE_")));
    await promisify(execFile)(path.join(this.dir, "media-core"), ["acquire", "tick",
      "--state-dir", path.join(this.dir, "state"), "--library-root", path.join(this.dir, "library"), "--limit", "1"],
    { cwd: this.dir, timeout: 30_000, env: { ...clean, MEDIA_CORE_ACQUIRE_TICK_INTERVAL: "15m",
      MEDIA_CORE_ACQUIRE_SYNC_MCP: "1", MEDIA_CORE_WATCHER_ENDPOINT: this.endpoint,
      MEDIA_CORE_WATCHER_TOKEN_FILE: path.join(this.dir, "token") } });
  }

  private row() {
    return { watch_id: "watch_one", publication_id: "pub_one", source_type: "naro", original_url: url,
      original_title: "Synthetic catalog",
      last_checked_at: this.scans ? "2026-12-01T09:01:00Z" : null,
      last_success_at: this.scans ? "2026-12-01T09:01:00Z" : null, enabled: this.enabled, interval_seconds: this.seconds };
  }

  private call(name: string, args: Record<string, string>) {
    if (this.state === "denied") return { error: { code: "source_policy_denied" } };
    if (name === "list_watches") return { watches: this.adds ? [this.row()] : [], truncated: false, total: this.adds ? 1 : 0 };
    if (name === "add_watch" && args.url === url) {
      this.adds++;
      return { ...this.row(), created: true, external_work_reference: "ncode:N1234A" };
    }
    if (args.watch_id !== "watch_one" || !this.adds) return { error: { code: "not_found" } };
    if (this.sparse && name === "list_events") return { events: [], next_cursor: "" };
    if (this.sparse && name === "list_release_inventory") return {
      schema_version: "1.0", watch_id: "watch_one", publication_id: "pub_one", source_id: "src_one",
      external_work_reference: "ncode:N1234A", canonical_source: "narou/n1234a",
      observed_at: "2026-12-04T09:00:00Z", generation: "fixture", complete: true, next_cursor: "", total_count: 4,
      items: [1, 3, 9, 42].map((number, i) => ({
        external_id: "N1234A/" + number, number, kind: "chapter", order: i + 1, removed: number === 9,
      })),
    };
    if (name === "scan_watch" && this.enabled && Object.keys(args).length === 1) {
      this.scans++;
      return { watch_id: "watch_one", publication_id: "pub_one", outcome: "unchanged",
        events_created: 0, partial: true, next_allowed_at: new Date(Date.now() + 60_000).toISOString(),
        last_success_at: "2026-12-01T09:01:00Z" };
    }
    if (name === "get_watch") return {
      watch: this.row(), publication: { id: "pub_one", source_id: "src_one", original_url: url },
      source: { id: "src_one", kind: "naro", external_id: "N1234A" },
    };
    if (name === "set_watch_interval" && args.interval === "2h0m0s") this.seconds = 7200;
    else if (name === "pause_watch" || name === "resume_watch") this.enabled = name === "resume_watch";
    else return { error: { code: "invalid_argument" } };
    this.changes++;
    return this.row();
  }

  async start(request: APIRequestContext) {
    this.mcp = createServer(async (req, res) => {
      if (req.url !== "/mcp" || req.headers.authorization !== "Bearer " + token) { res.writeHead(401).end(); return; }
      if (this.state === "offline") { res.writeHead(503).end(); return; }
      let raw = "";
      for await (const chunk of req) raw += chunk;
      if (!raw) { res.writeHead(405).end(); return; }
      const { id, method, params } = JSON.parse(raw);
      if (id === undefined) { res.writeHead(202).end(); return; }
      const tools = ["list_watches", "get_watch", "add_watch", "pause_watch", "resume_watch", "set_watch_interval"];
      if (this.sparse) tools.push("list_events", "list_release_inventory");
      if (this.state !== "no-scan") tools.push("scan_watch");
      let result;
      if (method === "initialize") result = {
        protocolVersion: "2025-06-18", capabilities: { tools: {} }, serverInfo: { name: "fixture", version: "1" },
      };
      if (method === "tools/list") result = { tools: tools.map(name => ({ name, inputSchema: { type: "object" } })) };
      if (method === "tools/call") {
        const body = this.call(params.name, params.arguments);
        if (params.name === "scan_watch") {
          if (this.state === "lose-scan") { res.destroy(); return; }
          await this.scanGate;
        }
        result = { content: [{ type: "text", text: JSON.stringify(body) }], structuredContent: body, isError: "error" in body };
      }
      res.writeHead(200, { "Content-Type": "application/json" }).end(JSON.stringify({
        jsonrpc: "2.0", id, ...(result ? { result } : { error: { code: -32601, message: "method not found" } }),
      }));
    });
    const endpoint = "http://" + await listen(this.mcp) + "/mcp";
    this.endpoint = endpoint;
    const key = path.join(this.dir, "token");
    writeFileSync(key, token, { mode: 0o600 });
    const bin = path.join(this.dir, "media-core");
    const dist = path.join(this.dir, "dist");
    const overlay = path.join(this.dir, "overlay.json");
    const state = path.join(this.dir, "state");
    const library = path.join(this.dir, "library");
    execFileSync("pnpm", ["exec", "vite", "build", "--outDir", dist], { cwd: web });
    const Replace: Record<string, string> = {};
    for (const file of readdirSync(dist, { recursive: true, withFileTypes: true })) {
      if (!file.isFile()) continue;
      const name = path.join(file.parentPath, file.name);
      Replace[path.join(repo, "internal/webassets/dist", path.relative(dist, name))] = name;
    }
    writeFileSync(overlay, JSON.stringify({ Replace }));
    execFileSync("go", ["build", "-overlay", overlay, "-o", bin, "./cmd/media-core"], { cwd: repo });
    const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !k.startsWith("MEDIA_CORE_")));
    execFileSync(bin, ["init", "--state-dir", state], { env });
    execFileSync(bin, ["owner", "generate", "--state-dir", state], { env });
    this.secret = readFileSync(path.join(state, "owner-secret")).toString("hex");
    const book = path.join(library, "inbox", "book");
    mkdirSync(book, { recursive: true });
    writeFileSync(path.join(book, "0001.txt"), "第一章");
    const reservation = createServer();
    const address = await listen(reservation);
    await new Promise<void>(resolve => reservation.close(() => resolve()));
    this.origin = "http://" + address;
    this.server = spawn(bin, ["serve", "--state-dir", state, "--listen", address], {
      cwd: this.dir, env: { ...env, MEDIA_CORE_LIBRARY_ROOT: library,
        MEDIA_CORE_WATCHER_ENDPOINT: endpoint, MEDIA_CORE_WATCHER_TOKEN_FILE: key }, stdio: "ignore",
    });
    await expect.poll(async () => {
      try { return (await request.get(this.origin + "/api/v1/library-browser/status")).status(); }
      catch { return 0; }
    }, { timeout: 15000 }).toBe(401);
  }

  replaceInboxChapter(text: string) {
    writeFileSync(path.join(this.dir, "library", "inbox", "book", "0001.txt"), text);
  }

  stageLocalText(text: string) {
    for (const label of ["追加.txt", ".hidden.txt", "skip\u202e.txt"]) {
      writeFileSync(path.join(this.dir, "library", "inbox", label), text);
    }
  }

  async login(page: Page) {
    await page.goto(this.origin + "/login");
    await page.getByLabel("Owner secret").fill(this.secret);
    await page.getByRole("button", { name: /sign in/i }).click();
    await page.waitForURL(this.origin + "/");
  }

  async stop() {
    const child = this.server;
    if (child && child.exitCode === null && child.signalCode === null) {
      await new Promise<void>(resolve => { child.once("exit", () => resolve()); child.kill("SIGTERM"); });
    }
    this.mcp?.close();
    rmSync(this.dir, { recursive: true, force: true });
  }
}
