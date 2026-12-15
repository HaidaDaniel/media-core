#!/usr/bin/env node
// HTTP helper for the multi-process integration qualification (task 0101).
// It drives the production-exposed browser Library API over the owner session
// flow (POST /api/v1/session -> cookie + per-session X-CSRF-Token), because
// the machine /api/v1/library/* routes are not registered by the production
// route table (recorded qualification finding, task 0101 Notes).
// Every subcommand exits non-zero with a message on failure.
import { request } from "node:http";
import net from "node:net";
import { readFile, writeFile } from "node:fs/promises";

const CSRF_HEADER = "X-CSRF-Token";

function fail(message) {
  console.error(`drive: ${message}`);
  process.exit(1);
}

function parseArgs(argv) {
  const out = {};
  for (let i = 0; i < argv.length; i++) {
    if (argv[i].startsWith("--")) {
      out[argv[i].slice(2)] = argv[i + 1];
      i++;
    }
  }
  return out;
}

function httpRaw(method, url, { headers = {}, body } = {}) {
  return new Promise((resolve, reject) => {
    const target = new URL(url);
    const req = request(
      {
        hostname: target.hostname,
        port: target.port,
        path: target.pathname + target.search,
        method,
        headers: { ...headers },
      },
      (res) => {
        const chunks = [];
        res.on("data", (c) => chunks.push(c));
        res.on("end", () =>
          resolve({
            status: res.statusCode,
            headers: res.headers,
            text: Buffer.concat(chunks).toString("utf8"),
          })
        );
      }
    );
    req.on("error", reject);
    if (body !== undefined) req.write(body);
    req.end();
  });
}

async function waitForServer(url, timeoutMs) {
  const deadline = Date.now() + timeoutMs;
  let lastError;
  while (Date.now() < deadline) {
    try {
      const res = await httpRaw("GET", url);
      // Any HTTP answer (even 401) means the server is up.
      if (res.status > 0) return res.status;
    } catch (error) {
      lastError = error;
    }
    await new Promise((r) => setTimeout(r, 200));
  }
  fail(`server at ${url} never became ready: ${lastError?.message ?? "no response"}`);
}

function expectEnvelope(body) {
  let parsed;
  try {
    parsed = JSON.parse(body);
  } catch {
    fail(`expected a JSON envelope, got: ${body.slice(0, 200)}`);
  }
  if (!parsed || parsed.ok !== true) {
    fail(`envelope is not ok: ${body.slice(0, 400)}`);
  }
  return parsed;
}

async function loadSession(path) {
  try {
    return JSON.parse(await readFile(path, "utf8"));
  } catch {
    fail(`session state ${path} is missing; run login first`);
  }
}

const [command, ...rest] = process.argv.slice(2);
const args = parseArgs(rest);

switch (command) {
  case "free-port": {
    const srv = net.createServer();
    srv.listen(0, "127.0.0.1", () => {
      const { port } = srv.address();
      srv.close(() => {
        console.log(String(port));
      });
    });
    break;
  }
  case "wait-ready": {
    const status = await waitForServer(args.url, Number(args["timeout-ms"] || 15000));
    console.log(`ready (HTTP ${status})`);
    break;
  }
  case "login": {
    const origin = new URL(args.url).origin;
    const res = await httpRaw("POST", `${args.url}/api/v1/session`, {
      headers: { "Content-Type": "application/json", Origin: origin },
      body: JSON.stringify({ owner_secret: args["owner-secret"] }),
    });
    if (res.status !== 200) fail(`login HTTP ${res.status}: ${res.text.slice(0, 300)}`);
    const env = expectEnvelope(res.text);
    const csrf = env.data?.csrf_token;
    const setCookie = res.headers["set-cookie"];
    const cookie = Array.isArray(setCookie) ? setCookie[0]?.split(";")[0] : setCookie?.split(";")[0];
    if (!csrf || !cookie) fail(`login response lacks csrf_token or session cookie: ${res.text.slice(0, 300)}`);
    await writeFile(args.state, JSON.stringify({ cookie, csrf }));
    console.log("session established");
    break;
  }
  case "bind-source": {
    const session = await loadSession(args.state);
    const body = JSON.stringify({
      provider: args.provider,
      source_id: args["source-id"],
      edition_id: args["edition-id"],
      language: args.language,
      title: args.title,
    });
    const res = await httpRaw("POST", `${args.url}/api/v1/library-browser/sources`, {
      headers: {
        "Content-Type": "application/json",
        Origin: new URL(args.url).origin,
        Cookie: session.cookie,
        [CSRF_HEADER]: session.csrf,
      },
      body,
    });
    if (res.status !== 200) fail(`bind-source HTTP ${res.status}: ${res.text.slice(0, 400)}`);
    expectEnvelope(res.text);
    console.log("source bound");
    break;
  }
  case "edition-content": {
    const session = await loadSession(args.state);
    const res = await httpRaw("GET", `${args.url}/api/v1/library-browser/editions/${args["edition-id"]}`, {
      headers: { Cookie: session.cookie },
    });
    if (res.status !== 200) fail(`edition-content HTTP ${res.status}: ${res.text.slice(0, 400)}`);
    const env = expectEnvelope(res.text);
    const data = env.data ?? {};
    const sources = data.sources ?? [];
    if (sources.length !== 1) fail(`expected 1 bound source, got ${sources.length}`);
    const revisions = sources[0]?.revisions ?? [];
    const expectedRevisions = Number(args["expect-revisions"]);
    if (revisions.length !== expectedRevisions) {
      fail(`expected ${expectedRevisions} revision(s), got ${revisions.length}`);
    }
    const expectedChapters = Number(args["expect-chapters"]);
    const chapterCount = revisions[0]?.chapter_count;
    if (chapterCount !== expectedChapters) {
      fail(`revision chapter_count = ${chapterCount}, expected ${expectedChapters}`);
    }
    const inventoryChapters = sources[0]?.current_inventory?.chapters ?? [];
    if (inventoryChapters.length !== expectedChapters) {
      fail(`inventory carries ${inventoryChapters.length} chapters, expected ${expectedChapters}`);
    }
    const translations = data.translations ?? [];
    if (translations.length !== 0) {
      fail(`qualification must not create translation rows, got ${translations.length}`);
    }
    console.log(JSON.stringify({ revision_id: revisions[0]?.revision_id, chapter_count: chapterCount }));
    break;
  }
  default:
    fail(`unknown subcommand ${command ?? "(none)"}`);
}
