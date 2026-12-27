#!/usr/bin/env bash
# Multi-process integration qualification for the Unified Media Library
# (tasks 0101, 0103). One documented command; truthful pass/fail exit code.
#
# Real processes: the production media-core release binary (built by
# scripts/build-release.sh with the real Vite Web UI embedded; CLI + HTTP
# browser and machine Library APIs), the real Release Watcher binary built
# from its module, and a protocol-compatible Narou downloader candidate.
# The production-machine-api stage is mandatory: it fails hard if the
# release binary, the Web UI shell, or the bearer machine routes are
# missing. The Translator Agent stage runs its production runner against
# its own loopback MockProvider when the candidate is available; its
# absence is recorded `skipped` and is NOT counted as a cross-repository
# PASS in verdicts (see docs/engineering/integration-harness.md).
#
# Isolation: every process state lives under tmp/apk/multi-process-qualification/.
# The only network endpoint anywhere is the loopback fake Narou provider
# (tests/integration/fakenaro); RELEASE_WATCHER_ALLOW_PRIVATE_HOSTS=1 exists
# solely so the watcher may dial that loopback fake.
set -euo pipefail

# Do not inherit any real downloader, text admission or watcher approval.
unset MEDIA_CORE_NAROU_DOWNLOADER MEDIA_CORE_NODE MEDIA_CORE_NAROU_TEXT_GRANTS
unset RELEASE_WATCHER_NARO_API_APPROVED RELEASE_WATCHER_NARO_CATALOG_APPROVED

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SCRATCH="$ROOT/tmp/apk/multi-process-qualification"
WATCHER_REPO="${QUALIFY_WATCHER_REPO:-$ROOT/../release-watcher}"
TRANSLATOR_REPO="${QUALIFY_TRANSLATOR_REPO:-$ROOT/../translator-agent}"
NCODE="n2166fe"
NCODE_UPPER="N2166FE"

rm -rf "$SCRATCH"
mkdir -p "$SCRATCH"/{bin,logs,evidence,watcher,state,mc,translator,fake}
STAGES="$SCRATCH/evidence/stages.log"
: > "$STAGES"

FAKE_PID=""
SERVE_PID=""
cleanup() {
  rm -f "$SCRATCH/mc/fixture-grant" "$SCRATCH/mc/denied-key.json"
  for pid in "$SERVE_PID" "$FAKE_PID"; do
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null || true
      wait "$pid" 2>/dev/null || true
    fi
  done
}
trap cleanup EXIT

record() { # record <stage> <status> <detail>
  printf '%s|%s|%s\n' "$1" "$2" "$3" >> "$STAGES"
}

fail_stage() { # fail_stage <stage> <message>
  record "$1" "fail" "$2"
  echo "QUALIFICATION FAIL: $1: $2" >&2
  exit 1
}

on_error() {
  local code=$?
  echo "QUALIFICATION FAIL at line $1 (exit $code); see $SCRATCH/logs/" >&2
}
trap 'on_error $LINENO' ERR

require() { # require <tool>
  command -v "$1" >/dev/null 2>&1 || fail_stage "prerequisites" "required tool not found: $1"
}

node_assert() { # node_assert <script> <description> [node-args...]
  local script="$1" desc="$2"; shift 2
  if ! node -e "$script" "$@" > "$SCRATCH/logs/assert-$$.log" 2>&1; then
    fail_stage "assert" "$desc: $(cat "$SCRATCH/logs/assert-$$.log")"
  fi
  rm -f "$SCRATCH/logs/assert-$$.log"
}

echo "== multi-process qualification =="
echo "scratch: $SCRATCH"

require go
require node

# --- Stage 1: build the real binaries -------------------------------------
# media-core is the production release binary (scripts/build-release.sh:
# real Vite assets staged into the embed, CGO-disabled cross builds), so
# every later stage — CLI, serve, Web UI — runs the artifact an operator
# would deploy, never a placeholder-asset dev build.
case "$(uname -m)" in
  x86_64) HOST_ARTIFACT="media-core-linux-amd64" ;;
  aarch64) HOST_ARTIFACT="media-core-linux-arm64" ;;
  *) fail_stage "build" "unsupported host architecture $(uname -m) for the production release binary" ;;
esac
(
  cd "$ROOT"
  bash scripts/build-release.sh > "$SCRATCH/logs/build-release.log" 2>&1
) || fail_stage "build" "production release build failed (see logs/build-release.log)"
[ -f "$ROOT/release/$HOST_ARTIFACT" ] || fail_stage "build" "release artifact $HOST_ARTIFACT missing after build-release.sh"
cp "$ROOT/release/$HOST_ARTIFACT" "$SCRATCH/bin/media-core"
(
  cd "$ROOT"
  go build -o "$SCRATCH/bin/fakenaro" ./tests/integration/fakenaro
) || fail_stage "build" "fakenaro build failed"
[ -f "$WATCHER_REPO/go.mod" ] || fail_stage "build" "Release Watcher module not found at $WATCHER_REPO (set QUALIFY_WATCHER_REPO); a real Release Watcher binary is required, it is never silently skipped"
(
  cd "$WATCHER_REPO"
  go build -o "$SCRATCH/bin/release-watcher" ./cmd/release-watcher
) || fail_stage "build" "release-watcher build failed"
record "build" "pass" "production media-core release binary (real Vite assets), fakenaro, release-watcher built from source"

# --- Stage 2: start the loopback fake Narou provider ----------------------
printf '{"count": 5, "title": "Квалификационное произведение"}' > "$SCRATCH/fake/state.json"
"$SCRATCH/bin/fakenaro" --addr 127.0.0.1:0 --state "$SCRATCH/fake/state.json" --ncode "$NCODE_UPPER" \
  > "$SCRATCH/logs/fakenaro.log" 2>&1 &
FAKE_PID=$!
FAKE_URL=""
for _ in $(seq 1 50); do
  FAKE_URL="$(sed -n 's/^LISTENING //p' "$SCRATCH/logs/fakenaro.log" | head -1)"
  [ -n "$FAKE_URL" ] && break
  sleep 0.1
done
[ -n "$FAKE_URL" ] || fail_stage "fake-provider" "fakenaro did not report a listening address"
FAKE_URL="http://$FAKE_URL"
record "fake-provider" "pass" "loopback fake Narou provider at $FAKE_URL"

# --- Stage 3: real Release Watcher emits a release.added event ------------
export RELEASE_WATCHER_DB="$SCRATCH/watcher/release-watcher.db"
export RELEASE_WATCHER_ALLOW_PRIVATE_HOSTS=1
export RELEASE_WATCHER_NARO_API_BASE="$FAKE_URL/novelapi/api/"
export RELEASE_WATCHER_NARO_CATALOG_BASE="$FAKE_URL/"

"$SCRATCH/bin/release-watcher" add "https://ncode.syosetu.com/$NCODE/" --json \
  > "$SCRATCH/logs/watcher-add.json" 2> "$SCRATCH/logs/watcher-add.err" \
  || fail_stage "watcher-add" "release-watcher add failed: $(tail -3 "$SCRATCH/logs/watcher-add.err")"
node_assert '
  const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  if (!d.ok) { console.error("add envelope not ok: " + process.argv[1]); process.exit(1); }
  if (!(d.data && d.data.baseline_releases === 5)) { console.error("expected 5 baseline releases, got: " + JSON.stringify(d.data)); process.exit(1); }
' "release-watcher add stored a 5-chapter baseline" "$SCRATCH/logs/watcher-add.json"
record "watcher-add" "pass" "baseline of 5 chapters stored from the fake catalog"

printf '{"count": 8, "title": "Квалификационное произведение"}' > "$SCRATCH/fake/state.json"
"$SCRATCH/bin/release-watcher" scan --all --json \
  > "$SCRATCH/logs/watcher-scan.json" 2> "$SCRATCH/logs/watcher-scan.err" \
  || fail_stage "watcher-scan" "release-watcher scan failed: $(tail -3 "$SCRATCH/logs/watcher-scan.err")"
node_assert '
  const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  if (!d.ok) { console.error("scan envelope not ok"); process.exit(1); }
  if (!(d.data.events_created >= 1)) { console.error("scan created no events: " + JSON.stringify(d.data)); process.exit(1); }
' "release-watcher scan detected the new chapters" "$SCRATCH/logs/watcher-scan.json"

"$SCRATCH/bin/release-watcher" events --json \
  > "$SCRATCH/events.json" 2> "$SCRATCH/logs/watcher-events.err" \
  || fail_stage "watcher-events" "release-watcher events failed: $(tail -3 "$SCRATCH/logs/watcher-events.err")"
node_assert '
  const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  const events = (d.data && d.data.events) || [];
  const added = events.filter((e) => e.event_type === "release.added");
  if (added.length !== 1) { console.error("expected exactly one release.added event, got " + added.length); process.exit(1); }
  const ev = added[0];
  if (ev.external_work_reference !== "ncode:N2166FE") { console.error("unexpected external_work_reference: " + ev.external_work_reference); process.exit(1); }
  const numbers = (ev.releases || []).map((r) => r.number).sort((a, b) => a - b);
  if (numbers.join(",") !== "6,7,8") { console.error("expected chapters 6,7,8, got " + numbers.join(",")); process.exit(1); }
' "events envelope carries release.added for chapters 6-8" "$SCRATCH/events.json"
record "watcher-emit" "pass" "release.added event for chapters 6-8 exported to $SCRATCH/events.json"

# --- Stage 4: MediaCore ingests the event and queues a job ----------------
MC="$SCRATCH/bin/media-core"
MC_STATE="$SCRATCH/mc/state"
MC_LIBRARY="$SCRATCH/mc/library"
mkdir -p "$MC_LIBRARY"

"$MC" init --state-dir "$MC_STATE" > "$SCRATCH/logs/mc-init.log" 2>&1 || fail_stage "mediacore-init" "media-core init failed"
"$MC" add --title "Квалификационное произведение" --title-kind original --kind web_novel --state-dir "$MC_STATE" \
  > "$SCRATCH/logs/mc-add.json" 2> "$SCRATCH/logs/mc-add.err" || fail_stage "mediacore-add" "media-core add failed: $(tail -3 "$SCRATCH/logs/mc-add.err")"
EDITION_ID="$(node -e '
  const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  const id = d.edition_id || (d.data && d.data.edition_id);
  if (!id) { console.error("no edition_id in add output"); process.exit(1); }
  console.log(id);
' "$SCRATCH/logs/mc-add.json")" || fail_stage "mediacore-add" "could not read edition_id"
WORK_ID="$(node -e '
  const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  const id = d.work_id || (d.data && d.data.work_id);
  if (!id) { console.error("no work_id in add output"); process.exit(1); }
  console.log(id);
' "$SCRATCH/logs/mc-add.json")" || fail_stage "mediacore-add" "could not read work_id"

OWNER_SECRET="$("$MC" owner generate --state-dir "$MC_STATE" | tr -d '[:space:]')" \
  || fail_stage "mediacore-owner" "owner generate failed"
[ -n "$OWNER_SECRET" ] || fail_stage "mediacore-owner" "owner secret is empty"

API_PORT="$(node "$ROOT/tests/integration/qualification/drive.mjs" free-port)" || fail_stage "mediacore-serve" "could not select a free port"
API_URL="http://127.0.0.1:$API_PORT"
# The Library routes need a canonical library root; the env var is the
# documented serve-side source. This production binary serves the browser
# Library API (owner session) and, per the task 0103 route-table fix, the
# machine /api/v1/library/* bearer namespace on the same listener; the
# mandatory production-machine-api stage below verifies both boundaries.
# A marker-only program catches accidental dispatch by the HTTP runtime.
printf '%s\n' 'require("fs").appendFileSync("called", "unexpected\\n")' > "$SCRATCH/mc/denied.cjs"
MEDIA_CORE_NAROU_DOWNLOADER="$SCRATCH/mc/denied.cjs" \
MEDIA_CORE_LIBRARY_ROOT="$MC_LIBRARY" \
"$MC" serve --state-dir "$MC_STATE" --listen "127.0.0.1:$API_PORT" \
  > "$SCRATCH/logs/mc-serve.log" 2>&1 &
SERVE_PID=$!
node "$ROOT/tests/integration/qualification/drive.mjs" wait-ready --url "$API_URL/api/v1/works" \
  || fail_stage "mediacore-serve" "Library API never became ready (see mc-serve.log)"
record "mediacore-serve" "pass" "production media-core release binary serving at $API_URL"

node "$ROOT/tests/integration/qualification/drive.mjs" login \
  --url "$API_URL" --owner-secret "$OWNER_SECRET" --state "$SCRATCH/mc/session.json" \
  || fail_stage "mediacore-session" "owner session login failed"
node "$ROOT/tests/integration/qualification/drive.mjs" bind-source \
  --url "$API_URL" --state "$SCRATCH/mc/session.json" --provider narou --source-id "$NCODE" \
  --edition-id "$EDITION_ID" --language ru --title "Квалификационное произведение" \
  || fail_stage "mediacore-bind" "source bind via the Library API failed"

"$MC" acquire policy "narou/$NCODE" --mode automatic --state-dir "$MC_STATE" --library-root "$MC_LIBRARY" \
  > "$SCRATCH/logs/mc-policy.log" 2>&1 || fail_stage "mediacore-policy" "acquire policy failed"
"$MC" acquire sync --state-dir "$MC_STATE" --library-root "$MC_LIBRARY" --from "$SCRATCH/events.json" \
  > "$SCRATCH/logs/mc-sync.json" 2> "$SCRATCH/logs/mc-sync.err" || fail_stage "mediacore-sync" "acquire sync failed: $(tail -3 "$SCRATCH/logs/mc-sync.err")"
node_assert '
  const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  if (!d.ok) { console.error("sync envelope not ok"); process.exit(1); }
  if (d.data.queued !== 1) { console.error("expected exactly 1 queued job, got: " + JSON.stringify(d.data)); process.exit(1); }
  if (d.data.unbound !== 0) { console.error("event was unbound: " + JSON.stringify(d.data)); process.exit(1); }
' "sync queued exactly one acquisition job for the bound source" "$SCRATCH/logs/mc-sync.json"
record "mediacore-sync" "pass" "event ingested, source bound, one job queued"

# --- Stage 5: protocol-compatible candidate downloads, revision publishes --
# First prove that a scoped caller cannot turn a configured executable
# into permission. The job must still succeed on its very first attempt.
(umask 077; "$MC" api-key create --name denied --scope downloader:write --state-dir "$MC_STATE" \
  > "$SCRATCH/mc/denied-key.json" 2> "$SCRATCH/logs/denied-key.err") || fail_stage "permission" "test key unavailable"
node_assert '
  const fs = require("fs");
  const read = p => JSON.parse(fs.readFileSync(p, "utf8")).data;
  const key = read(process.argv[1]).key;
  const id = read(process.argv[2]).events.find(e => e.job_id)?.job_id;
  if (!id || !key) process.exit(1);
  fetch(process.argv[3] + "/api/v1/library/download-jobs/" + id + "/run", {
    method: "POST", headers: {Authorization: "Bearer " + key}, signal: AbortSignal.timeout(5000)
  }).then(async res => {
    const body = await res.json();
    if (res.status !== 409 || body.error?.code !== "not_ready" ||
      !body.error?.message.includes("text permission") || fs.existsSync(process.argv[4])) process.exit(1);
  }).catch(() => process.exit(1));
' "HTTP runtime did not deny an unapproved download" "$SCRATCH/mc/denied-key.json" "$SCRATCH/logs/mc-sync.json" "$API_URL" "$SCRATCH/mc/called"
record "permission" "pass" "configured HTTP adapter without a grant returned not_ready and did not execute"

[[ "$FAKE_URL" =~ ^http://127\.0\.0\.1:[0-9]+$ ]] || fail_stage "permission" "fixture must be on loopback"
(umask 077; printf 'narou text %s\n' "$NCODE" > "$SCRATCH/mc/fixture-grant")
MEDIA_CORE_NAROU_TEXT_GRANTS="$SCRATCH/mc/fixture-grant" \
QUALIFY_FAKE_BASE="$FAKE_URL" \
"$MC" acquire run --state-dir "$MC_STATE" --library-root "$MC_LIBRARY" \
  --downloader "$ROOT/tests/integration/qualification/protocol-candidate.mjs" --node node \
  > "$SCRATCH/logs/mc-run.json" 2> "$SCRATCH/logs/mc-run.err" \
  || fail_stage "mediacore-run" "acquire run failed: $(tail -5 "$SCRATCH/logs/mc-run.err")"
node_assert '
  const d = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
  if (!d.ok) { console.error("run envelope not ok"); process.exit(1); }
  const runs = d.data.runs || [];
  if (runs.length !== 1) { console.error("expected 1 run, got " + runs.length); process.exit(1); }
  const run = runs[0];
  if (run.job.attempts !== 1) { console.error("permission denial spent a job attempt"); process.exit(1); }
  if (run.job.status !== "completed") { console.error("job status: " + run.job.status + " detail: " + JSON.stringify(run.job.last_error || "")); process.exit(1); }
  if (!run.published_revision) { console.error("no published revision"); process.exit(1); }
  if ((run.chapters || []).length !== 3) { console.error("expected 3 downloaded chapters, got " + (run.chapters || []).length); process.exit(1); }
  require("fs").writeFileSync(process.argv[2], JSON.stringify({
    revision_id: run.published_revision,
    chapters: (run.chapters || []).map((c) => ({ number: c.number, filename: c.filename, sha256: c.sha256 })),
  }));
' "job completed and a revision published" "$SCRATCH/logs/mc-run.json" "$SCRATCH/evidence/run-result.json"

# The published revision is verified through the production Library API and
# the durable export: same revision id, three chapter rows with the exact
# candidate SHA-256 values, and the chapter text on disk under the library.
REVISION_JSON="$(node "$ROOT/tests/integration/qualification/drive.mjs" edition-content \
  --url "$API_URL" --state "$SCRATCH/mc/session.json" --edition-id "$EDITION_ID" \
  --expect-revisions 1 --expect-chapters 3)" \
  || fail_stage "mediacore-revision" "published revision not visible via the Library API"
node_assert '
  const fs = require("fs");
  const view = JSON.parse(process.argv[1]);
  const run = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
  if (view.revision_id !== run.revision_id) { console.error(`revision mismatch: api ${view.revision_id} vs run ${run.revision_id}`); process.exit(1); }
' "Library API revision matches the run output" "$REVISION_JSON" "$SCRATCH/evidence/run-result.json"

"$MC" export --state-dir "$MC_STATE" --dest "$SCRATCH/evidence/export.json" \
  > "$SCRATCH/logs/mc-export.log" 2>&1 || fail_stage "mediacore-export" "export failed: $(tail -3 "$SCRATCH/logs/mc-export.log")"
node_assert '
  const fs = require("fs");
  const doc = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  const payload = doc.data && doc.data.document ? doc.data.document : (doc.document || doc);
  const tables = payload.tables || [];
  const find = (name) => tables.find((t) => t.name === name);
  const revisions = (find("content_revisions") || { rows: [] }).rows;
  const chapters = (find("content_chapters") || { rows: [] }).rows;
  const run = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
  if (revisions.length !== 1) { console.error("expected 1 content revision, got " + revisions.length); process.exit(1); }
  if (Number(revisions[0].chapter_count) !== 3) { console.error("revision chapter_count = " + revisions[0].chapter_count); process.exit(1); }
  if (chapters.length !== 3) { console.error("expected 3 chapter rows, got " + chapters.length); process.exit(1); }
  const byNumber = new Map(chapters.map((c) => [Number(c.number), c]));
  for (const chapter of run.chapters) {
    const row = byNumber.get(chapter.number);
    if (!row) { console.error("chapter row missing for " + chapter.number); process.exit(1); }
    if (row.source_sha256 !== chapter.sha256) { console.error(`chapter ${chapter.number} sha mismatch`); process.exit(1); }
    if (row.filename !== chapter.filename) { console.error(`chapter ${chapter.number} filename mismatch`); process.exit(1); }
  }
' "export pins the published revision and chapter hashes" "$SCRATCH/evidence/export.json" "$SCRATCH/evidence/run-result.json"

grep -rq "Квалификационная глава 6" "$MC_LIBRARY" \
  || fail_stage "mediacore-chapter" "chapter 6 text not found under the library root"
record "download-publish" "pass" "candidate downloaded chapters 6-8; revision published, verified via the Library API, export and on-disk chapter text"

# --- Stage 5b: production acceptance — Web UI + machine Library API --------
# Mandatory (task 0103): the release-built binary must serve the real Vite
# shell at / and answer the machine /api/v1/library/* namespace with a
# scoped bearer key on the same listener. A 404 here, a placeholder shell,
# or a missing key is a hard failure — never a skip.
"$MC" api-key create --name qualification --scope library:read,library:write --state-dir "$MC_STATE" \
  > "$SCRATCH/logs/mc-apikey.json" 2> "$SCRATCH/logs/mc-apikey.err" \
  || fail_stage "production-machine-api" "api-key create failed: $(tail -3 "$SCRATCH/logs/mc-apikey.err")"
node -e '
  const fs = require("fs");
  const d = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
  const key = d.data && d.data.key;
  if (!key) { console.error("no api key in create output"); process.exit(1); }
  fs.writeFileSync(process.argv[2], key + "\n", { mode: 0o600 });
' "$SCRATCH/logs/mc-apikey.json" "$SCRATCH/mc/machine-key.txt" \
  || fail_stage "production-machine-api" "could not read the created machine api key"
node "$ROOT/tests/integration/qualification/drive.mjs" machine-verify \
  --url "$API_URL" --state "$SCRATCH/mc/session.json" --key-file "$SCRATCH/mc/machine-key.txt" \
  --work-id "$WORK_ID" --provider narou --source-id "$NCODE" \
  --chapter-number 6 --expect-chapter-text "Квалификационная глава 6" \
  > "$SCRATCH/logs/machine-verify.log" 2>&1 \
  || fail_stage "production-machine-api" "production Web UI / machine Library API acceptance failed: $(tail -2 "$SCRATCH/logs/machine-verify.log")"
node_assert '
  const fs = require("fs");
  const api = JSON.parse(fs.readFileSync(process.argv[1], "utf8").trim().split("\n").pop());
  const run = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
  if (api.revision_id !== run.revision_id) { console.error("machine API revision mismatch"); process.exit(1); }
' "machine API revision matches the run output" "$SCRATCH/logs/machine-verify.log" "$SCRATCH/evidence/run-result.json"
record "production-machine-api" "pass" "release binary serves the production Web UI shell and the bearer machine Library API (work/source/revisions/chapter) with browser/machine separation enforced"

# --- Stage 6: Translator Agent candidate, mock inference only (optional) ---
CHAPTER_FILE="$(grep -rl "Квалификационная глава 6" "$MC_LIBRARY" | head -1)"
[ -n "$CHAPTER_FILE" ] || fail_stage "translator-mock" "published chapter text not found for the translator stage"
if [ -d "$TRANSLATOR_REPO/src/novel_harness" ] && [ -x "$TRANSLATOR_REPO/.venv/bin/python" ]; then
  set +e
  "$TRANSLATOR_REPO/.venv/bin/python" "$ROOT/tests/integration/qualification/translator_mock.py" \
    --translator-dir "$TRANSLATOR_REPO" \
    --source-file "$CHAPTER_FILE" \
    --workspace "$SCRATCH/translator" \
    --out "$SCRATCH/evidence/translator-mock.json" \
    > "$SCRATCH/logs/translator.log" 2>&1
  TRC=$?
  set -e
  case "$TRC" in
    0) record "translator-mock" "pass" "production runner executed against the loopback MockProvider; evidence $SCRATCH/evidence/translator-mock.json" ;;
    3) record "translator-mock" "skipped" "candidate unavailable: $(tail -1 "$SCRATCH/logs/translator.log")" ;;
    *) fail_stage "translator-mock" "candidate misbehaved: $(tail -3 "$SCRATCH/logs/translator.log")" ;;
  esac
else
  record "translator-mock" "skipped" "candidate absent at $TRANSLATOR_REPO (no src/novel_harness or .venv); recorded, qualification stays green"
fi

# --- Evidence summary ------------------------------------------------------
node -e '
  const fs = require("fs");
  const lines = fs.readFileSync(process.argv[1], "utf8").trim().split("\n").filter(Boolean);
  const stages = lines.map((l) => { const [stage, status, detail] = l.split("|"); return { stage, status, detail }; });
  const failed = stages.filter((s) => s.status === "fail");
  const skipped_stages = stages.filter((s) => s.status === "skipped").map((s) => s.stage);
  // Per-stage transport classification (task 0103): which evidence is
  // real inter-process binary/HTTP behavior and which is fixture/mock.
  // A skipped optional stage is recorded, never counted as a pass of the
  // underlying integration in external verdicts.
  const stage_kinds = {
    "build": "local build (production release artifacts)",
    "fake-provider": "loopback fixture HTTP server (real process)",
    "watcher-add": "real Release Watcher binary + real HTTP to loopback fixture",
    "watcher-scan": "real Release Watcher binary + real HTTP to loopback fixture",
    "watcher-emit": "real Release Watcher binary (event export)",
    "mediacore-init": "production media-core CLI subprocess",
    "mediacore-add": "production media-core CLI subprocess",
    "mediacore-owner": "production media-core CLI subprocess",
    "mediacore-serve": "production media-core HTTP server process",
    "mediacore-session": "real HTTP browser-session login",
    "mediacore-bind": "real HTTP browser Library API (session+CSRF)",
    "mediacore-policy": "production media-core CLI subprocess",
    "mediacore-sync": "production media-core CLI subprocess (event ingest)",
    "permission": "production HTTP runtime, private synthetic marker adapter",
    "mediacore-run": "acquisition engine + downloader protocol-candidate subprocess (fixture downloader, real protocol files)",
    "mediacore-revision": "real HTTP browser Library API read",
    "mediacore-export": "production media-core CLI subprocess",
    "mediacore-chapter": "on-disk library root (filesystem evidence)",
    "download-publish": "protocol-candidate download + HTTP/export/filesystem verification",
    "production-machine-api": "real HTTP Web UI shell + machine bearer Library API (mandatory)",
    "translator-mock": "real Translator runner process with mock inference (fixture model), optional stage",
  };
  const summary = {
    generated_at: new Date().toISOString(),
    command: "bash tests/integration/run-qualification.sh",
    scratch: process.argv[2],
    watcher_repo: process.argv[3],
    translator_repo: process.argv[4],
    stages,
    stage_kinds,
    skipped_stages,
    result: failed.length ? "fail" : "pass",
  };
  fs.writeFileSync(process.argv[5], JSON.stringify(summary, null, 2) + "\n");
' "$STAGES" "$SCRATCH" "$WATCHER_REPO" "$TRANSLATOR_REPO" "$SCRATCH/evidence/summary.json"

echo
echo "stages:"
sed 's/^/  /' "$STAGES"
echo
echo "evidence: $SCRATCH/evidence/summary.json"
echo "QUALIFICATION PASS"
