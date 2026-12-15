#!/usr/bin/env node
// Protocol-compatible Narou downloader candidate for the multi-process
// integration qualification (task 0101).
//
// It implements the downloader protocol v1 exactly as the maintained
// narou-text-downloader package does on the media-core side: it is invoked as
// `node <script> episode` with NOVEL_HARNESS_NAROU_PROTOCOL=1 and the
// NOVEL_HARNESS_NAROU_REQUEST / NOVEL_HARNESS_NAROU_COMPLETION file paths, it
// fetches episode pages over HTTP, writes flat UTF-8 chapter files named
// %04d.txt into the request output_dir, and writes an atomic completion
// manifest carrying the request hash, per-chapter SHA-256 values and the
// canonical source identity.
//
// The maintained package always fetches the real ncode.syosetu.com and offers
// no URL override, so it cannot participate in an offline qualification. This
// candidate keeps the protocol wire contract identical but rewrites the
// episode host to QUALIFY_FAKE_BASE (the loopback fake provider), which is
// the only behavioral difference. It has no dependencies beyond Node 18+.
import { createHash } from "node:crypto";
import { readFile, writeFile, rename, mkdir } from "node:fs/promises";
import path from "node:path";

const PROTOCOL = "narou-episode-download";

function fail(request, completionPath, message) {
  const manifest = {
    version: 1,
    request_sha256: typeof request?.request_sha256 === "string" ? request.request_sha256 : "",
    status: "error",
    source: request?.source ?? { provider: "", id: "", url: "" },
    output_dir: typeof request?.output_dir === "string" ? request.output_dir : "",
    expected_chapters: Array.isArray(request?.expected_chapters) ? request.expected_chapters : [],
    chapters: [],
    diagnostics: [message],
  };
  return writeManifest(completionPath, manifest).then(() => {
    console.error(`protocol-candidate: ${message}`);
    process.exitCode = 1;
  });
}

async function writeManifest(completionPath, manifest) {
  const tmp = `${completionPath}.tmp`;
  await writeFile(tmp, `${JSON.stringify(manifest, null, 2)}\n`, { mode: 0o600 });
  await rename(tmp, completionPath);
}

function canonicalFileName(number) {
  return `${String(number).padStart(4, "0")}.txt`;
}

function extractParagraphs(html, number) {
  const body = html.match(/<div class="p-novel__text">([\s\S]*?)<\/div>/);
  if (!body) return [];
  const paragraphs = [];
  for (const match of body[1].matchAll(/<p>([\s\S]*?)<\/p>/g)) {
    const text = match[1].replace(/<[^>]+>/g, "").replace(/\s+/g, " ").trim();
    if (text) paragraphs.push(text);
  }
  if (paragraphs.length === 0) {
    throw new Error(`episode ${number} carried no parsable paragraphs`);
  }
  return paragraphs;
}

async function main() {
  const [command] = process.argv.slice(2);
  if (command !== "episode") {
    console.error("protocol-candidate: usage: protocol-candidate.mjs episode");
    process.exitCode = 2;
    return;
  }
  if (process.env.NOVEL_HARNESS_NAROU_PROTOCOL !== "1") {
    console.error("protocol-candidate: NOVEL_HARNESS_NAROU_PROTOCOL=1 is required");
    process.exitCode = 2;
    return;
  }
  const requestPath = process.env.NOVEL_HARNESS_NAROU_REQUEST;
  const completionPath = process.env.NOVEL_HARNESS_NAROU_COMPLETION;
  const fakeBase = (process.env.QUALIFY_FAKE_BASE || "").replace(/\/+$/, "");
  if (!requestPath || !completionPath) {
    console.error("protocol-candidate: request/completion paths are required");
    process.exitCode = 2;
    return;
  }
  if (!fakeBase) {
    console.error("protocol-candidate: QUALIFY_FAKE_BASE is required");
    process.exitCode = 2;
    return;
  }

  const request = JSON.parse(await readFile(requestPath, "utf8"));
  if (
    request.version !== 1 ||
    request.operation !== PROTOCOL ||
    request.output_format !== "flat-utf8-txt-v1" ||
    request.source?.provider !== "narou" ||
    !Array.isArray(request.expected_chapters) ||
    request.expected_chapters.length === 0 ||
    typeof request.output_dir !== "string" ||
    !path.isAbsolute(request.output_dir)
  ) {
    await fail(request, completionPath, "request does not match the downloader protocol v1");
    return;
  }

  const url = new URL(request.source.url);
  const ncode = url.pathname.split("/").filter(Boolean)[0];
  if (!ncode) {
    await fail(request, completionPath, "source url carries no work identity");
    return;
  }

  await mkdir(request.output_dir, { recursive: true });
  const chapters = [];
  for (const number of request.expected_chapters) {
    // The candidate is offline-only: the episode host is rewritten to the
    // loopback fake provider. Protocol fields stay byte-identical.
    const episodeUrl = `${fakeBase}/${ncode.toLowerCase()}/${number}/`;
    const response = await fetch(episodeUrl);
    if (!response.ok) {
      await fail(request, completionPath, `episode ${number} fetch failed: HTTP ${response.status}`);
      return;
    }
    const paragraphs = extractParagraphs(await response.text(), number);
    const title = (request.title || "").trim() || `${request.source.id}`;
    const text = `${title} — глава ${number}\n\n${paragraphs.join("\n\n")}\n`;
    const filename = canonicalFileName(number);
    await writeFile(path.join(request.output_dir, filename), text, { mode: 0o600 });
    chapters.push({
      number,
      filename,
      sha256: createHash("sha256").update(text, "utf8").digest("hex"),
    });
  }
  chapters.sort((a, b) => a.number - b.number);

  await writeManifest(completionPath, {
    version: 1,
    request_sha256: request.request_sha256,
    status: "complete",
    source: request.source,
    output_dir: request.output_dir,
    expected_chapters: request.expected_chapters,
    chapters,
    diagnostics: [`protocol-compatible candidate; episode host rewritten to ${fakeBase}`],
  });
}

main().catch((error) => {
  console.error(`protocol-candidate: ${error instanceof Error ? error.message : String(error)}`);
  process.exitCode = 1;
});
