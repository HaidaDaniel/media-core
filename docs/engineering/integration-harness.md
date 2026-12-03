# Local integration harness

Task 0094 provides an isolated, offline acceptance harness for the unified
media library. It builds no external dependency, contacts no NAS, uses no SSH
and never requires Translator Agent or a real provider.

## Layout

- `tests/integration/harness.go` — fake Narou HTTP server on `127.0.0.1:0`,
  isolated temp state/library/event roots, hit recording and configurable
  request failures.
- `tests/integration/integration_test.go` — real CLI event sync plus positive
  and negative scenarios.
- `tests/contracts/fixtures/integration/` — count-only and out-of-order
  producer fixtures.

Production media-core persists only https syosetu URLs from events, so the
harness never weakens URL validation. Fake source URLs are used only by the
fake server helper and are not injected through the event path.

## Run

```sh
go test ./tests/integration/... -race
go test ./tests/contracts/... -race
```

The default suite is fully offline. Every server and directory is ephemeral and
torn down by `t.Cleanup`.

## Scenarios

Positive: nested Release Watcher event with three new chapters synchronizes
through the real CLI; an identical replay does not create a second job or
event state; the fake server serves canonical chapter bodies.

Negative/abuse: malformed envelope version is rejected; count-only events never
invent chapter numbers; out-of-order removal events are accepted as ignored
without mutating inventory; a symlinked event source creates no job; a
configured fake-server failure returns a non-200 status without any real
provider call.

## Opt-in real smoke

Set `INTEGRATION_REAL_NAROU=1` only for a deliberately operator-run smoke with
real provider access. The default suite never performs this call and the
harness continues to use its isolated fake server regardless of the variable.
No NAS, SSH, deployment or release action is part of this harness.
