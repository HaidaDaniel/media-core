import { expect } from "@playwright/test";
import { spawn, spawnSync, type ChildProcess } from "node:child_process";
import { createHash, randomBytes } from "node:crypto";
import { once } from "node:events";
import { accessSync, closeSync, constants, mkdirSync, mkdtempSync, openSync, readFileSync,
  rmSync, statSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import path from "node:path";
import { DatabaseSync } from "node:sqlite";

const session = process.env.W1_SESSION!;
export const proof = path.join(session, "evidence");
export const withNarou = !!process.env.W1_ARCHIVE_SHA;
export const title = withNarou ? "Offline fixture · Narou fe03821" : "Offline fixture · No live source permission";
export const sha = (value: string | Buffer) => createHash("sha256").update(value).digest("hex");

function required(name: string, file: string, executable = true) {
  if (process.env[name] !== file) throw Error("Invalid " + name + " candidate");
  accessSync(file, executable ? constants.X_OK : constants.R_OK);
  return file;
}

const core = required("W1_CORE", path.join(session, "bin/media-core"));
const watcher = required("W1_WATCHER", path.join(session, "bin/release-watcher"));
const provider = required("W1_PROVIDER", path.join(session, "bin/fakenaro"));
const bundle = path.join(session, "transfer/narou-text-downloader-fe03821");
const downloader = required("W1_DOWNLOADER", withNarou ? path.join(session, "transfer/loopback-narou.mjs")
  : path.resolve("../tests/integration/qualification/protocol-candidate.mjs"), false);
const runtime = withNarou ? path.join(bundle, "bin/node") : process.execPath;

async function address() {
  const listener = createServer();
  listener.listen(0, "127.0.0.1");
  await once(listener, "listening");
  const bound = listener.address();
  if (!bound || typeof bound === "string") throw Error("No temporary loopback address");
  await new Promise<void>(resolve => listener.close(() => resolve()));
  return "127.0.0.1:" + bound.port;
}

async function stop(child?: ChildProcess) {
  if (!child || child.exitCode !== null || child.signalCode !== null) return;
  const closed = once(child, "close");
  const timeout = setTimeout(() => child.kill("SIGKILL"), 6_000);
  child.kill("SIGTERM");
  try { await closed; } finally { clearTimeout(timeout); }
}

export class WatchProcesses {
  private readonly dir = mkdtempSync(path.join(session, "isolated-"));
  private readonly state = path.join(this.dir, "core");
  private readonly library = path.join(this.dir, "books");
  private storage: NodeJS.ProcessEnv = {};
  private readonly catalog = path.join(this.dir, "catalog.json");
  private readonly providerLog = path.join(this.dir, "fixture.log");
  private readonly grant = path.join(this.dir, "grant");
  private readonly tokenFile = path.join(this.dir, "watcher-key");
  private readonly token = randomBytes(32).toString("hex");
  private readonly base = { PATH: process.env.PATH, HOME: this.dir, TMPDIR: this.dir, TZ: "UTC" };
  private mcp = "";
  private http = "";
  private fake = "";
  private rw?: ChildProcess;
  private mc?: ChildProcess;
  private source?: ChildProcess;

  get origin() { return "http://" + this.http; }
  get owner() { return readFileSync(path.join(this.state, "owner-secret")).toString("hex"); }

  private get coreEnv() {
    return { ...this.base, ...this.storage, MEDIA_CORE_LIBRARY_ROOT: this.library, MEDIA_CORE_WATCHER_ENDPOINT: "http://" + this.mcp + "/mcp",
      MEDIA_CORE_WATCHER_TOKEN_FILE: this.tokenFile };
  }

  private watcherEnv(write: boolean) {
    return { ...this.base, RELEASE_WATCHER_STATE_DIR: path.join(this.dir, "watcher"),
      RELEASE_WATCHER_DB: path.join(this.dir, "watcher", "fixture.db"),
      RELEASE_WATCHER_ALLOW_PRIVATE_HOSTS: "1", RELEASE_WATCHER_NARO_API_BASE: this.fake + "/novelapi/api/",
      RELEASE_WATCHER_NARO_CATALOG_BASE: this.fake + "/", RELEASE_WATCHER_MCP_TOKEN: this.token,
      RELEASE_WATCHER_MCP_LISTEN: this.mcp, RELEASE_WATCHER_MCP_WRITE_ENABLED: String(write) };
  }

  private command(exe: string, args: string[], env: NodeJS.ProcessEnv, expected = 0) {
    const result = spawnSync(exe, args, { cwd: this.dir, env, timeout: 45_000, encoding: "utf8" });
    if (result.error || result.status !== expected) {
      throw Error(path.basename(exe) + " " + args[0] + " exited " + result.status + " (expected " + expected + ")");
    }
    return result.stdout;
  }

  private async ready(child: ChildProcess, url: string, status: number) {
    await expect.poll(async () => {
      if (child.exitCode !== null || child.signalCode !== null) throw Error("Fixture process exited before readiness");
      try {
        const response = await fetch(url, { redirect: "error", signal: AbortSignal.timeout(1_500) });
        await response.body?.cancel();
        return response.status;
      } catch { return 0; }
    }, { timeout: 15_000 }).toBe(status);
  }

  async start() {
    if (withNarou) {
      mkdirSync(this.library, { mode: 0o700 });
      const marker = randomBytes(32).toString("hex");
      writeFileSync(path.join(this.library, ".media-core-root"), marker + "\n", { mode: 0o400 });
      const info = statSync(this.library, { bigint: true });
      this.storage = { MEDIA_CORE_LIBRARY_EXPECTED_ROOT: this.library,
        MEDIA_CORE_LIBRARY_IDENTITY: [info.dev, info.ino, marker].join(":") };
    }
    mkdirSync(path.join(this.dir, "watcher"));
    writeFileSync(this.tokenFile, this.token, { mode: 0o600 });
    writeFileSync(this.grant, "narou text n1234a\n", { mode: 0o600 });
    writeFileSync(this.catalog, JSON.stringify({ count: 5, title }));
    const endpoint = await address();
    this.fake = "http://" + endpoint;
    const log = openSync(this.providerLog, "w");
    try {
      this.source = spawn(provider, ["--addr", endpoint, "--state", this.catalog, "--ncode", "N1234A"],
        { env: this.base, cwd: this.dir, stdio: ["ignore", log, log] });
    } finally { closeSync(log); }
    await this.ready(this.source, this.fake + "/novelapi/api/", 200);
    this.command(core, ["init", "--state-dir", this.state], this.base);
    this.command(core, ["owner", "generate", "--state-dir", this.state], this.base);
    this.mcp = await address();
    await this.restartWatcher(true);
    this.http = await address();
    await this.restartCore();
  }

  async restartWatcher(write: boolean) {
    await stop(this.rw);
    this.rw = spawn(watcher, ["mcp", "serve"], { env: this.watcherEnv(write), cwd: this.dir, stdio: "ignore" });
    await this.ready(this.rw, "http://" + this.mcp + "/mcp", 401);
  }

  async restartCore() {
    await stop(this.mc);
    this.mc = spawn(core, ["serve", "--state-dir", this.state, "--listen", this.http],
      { env: this.coreEnv, cwd: this.dir, stdio: "ignore" });
    await this.ready(this.mc, this.origin + "/api/v1/library-browser/status", 401);
  }

  advance() {
    writeFileSync(this.catalog, JSON.stringify({ count: 8, title }));
    const result = JSON.parse(this.command(watcher, ["scan", "--all", "--json"], this.watcherEnv(true)));
    expect(result.ok).toBe(true);
    expect(result.data.events_created).toBeGreaterThan(0);
  }

  tick(interrupt = false) {
    const stdout = this.command(core, ["acquire", "tick", "--state-dir", this.state, "--library-root", this.library,
      "--downloader", downloader, "--node", runtime, "--limit", "1"],
    { ...this.coreEnv, MEDIA_CORE_ACQUIRE_SYNC_MCP: "1", MEDIA_CORE_ACQUIRE_TICK_INTERVAL: "15m",
      MEDIA_CORE_NAROU_TEXT_GRANTS: this.grant, QUALIFY_FAKE_BASE: this.fake }, interrupt ? 1 : 0);
    const result = JSON.parse(stdout);
    if (interrupt) expect(result.error.message).toBe("watch replay interrupted");
    else expect(result.ok).toBe(true);
  }

  // The database path always belongs to the directory created by this
  // instance. No option accepts an external database or SQL statement.
  inspect(action?: "interrupt" | "recover" | "lose-cursor") {
    const db = new DatabaseSync(path.join(this.state, "media-core.db"));
    try {
      db.exec("PRAGMA busy_timeout=5000");
      if (action === "interrupt") db.exec("CREATE TRIGGER w1_stop BEFORE INSERT ON acquisition_event_state BEGIN SELECT RAISE(ABORT,'fixture'); END");
      if (action === "recover") db.exec("DROP TRIGGER w1_stop");
      if (action === "lose-cursor") db.exec("UPDATE watch_links SET event_cursor='evt_lost'");
      return { ...db.prepare(`SELECT (SELECT count(*) FROM import_events) AS metadata,
        (SELECT count(*) FROM watch_inbox WHERE metadata_done=1 AND acquisition_done=0) AS pending,
        (SELECT count(*) FROM watch_inbox) AS inbox,
        (SELECT count(*) FROM watch_replay WHERE ready=1) AS ready,
        (SELECT count(*) FROM acquisition_event_state WHERE status='inventory_confirmed') AS receipts,
        (SELECT count(*) FROM download_jobs) AS jobs, (SELECT count(*) FROM acquisition_runs) AS runs,
        (SELECT count(*) FROM content_revisions) AS revisions`).get() };
    } finally { db.close(); }
  }

  cursor() {
    const db = new DatabaseSync(path.join(this.state, "media-core.db"), { readOnly: true });
    try {
      const rows = db.prepare("SELECT event_cursor FROM watch_links").all();
      expect(rows).toHaveLength(1);
      return rows[0].event_cursor;
    } finally { db.close(); }
  }

  episodes() {
    return Array.from(readFileSync(this.providerLog, "utf8").matchAll(/GET \/n1234a\/(\d+)\//g), m => Number(m[1]));
  }

  async stop() {
    try { await Promise.all([stop(this.mc), stop(this.rw), stop(this.source)]); }
    finally { rmSync(this.dir, { force: true, recursive: true }); }
  }
}

export function artifacts() {
  return { core: process.env.W1_CORE_SHA, watcher: process.env.W1_WATCHER_SHA,
    binaries: { core: sha(readFileSync(core)), watcher: sha(readFileSync(watcher)),
      provider: sha(readFileSync(provider)), downloader: sha(readFileSync(withNarou ? path.join(bundle, "dist/index.js") : downloader)),
      ...(withNarou && { archive: process.env.W1_ARCHIVE_SHA, node: sha(readFileSync(runtime)), transport: sha(readFileSync(downloader)) }) } };
}
