#!/usr/bin/env python3
"""Optional Translator Agent stage of the multi-process qualification (0101).

Runs the translator-agent production OpenAI runner against its own
loopback-only MockProvider fixture (tests/mock_endpoint.py): mock inference
only, no real model or provider is ever contacted. The external repository is
consumed read-only.

Exit codes:
  0  mock inference executed and produced text
  1  the candidate misbehaved (import ok, run failed)
  3  the candidate is unavailable here (missing repo, venv or imports);
     the caller records the absence and keeps the qualification green
"""

from __future__ import annotations

import argparse
import json
import sys
import tempfile
from pathlib import Path


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--translator-dir", required=True, type=Path)
    parser.add_argument("--source-file", required=True, type=Path)
    parser.add_argument("--workspace", required=True, type=Path)
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--max-chars", default=400, type=int)
    args = parser.parse_args()

    translator_dir = args.translator_dir.resolve()
    if not (translator_dir / "src" / "novel_harness").is_dir():
        print(f"translator-agent unavailable: no src/novel_harness under {translator_dir}", file=sys.stderr)
        return 3
    tests_dir = translator_dir / "tests"
    if not (tests_dir / "mock_endpoint.py").is_file():
        print(f"translator-agent unavailable: no tests/mock_endpoint.py under {translator_dir}", file=sys.stderr)
        return 3

    sys.path.insert(0, str(tests_dir))
    try:
        from mock_endpoint import MOCK_MODEL, MockProvider  # noqa: PLC0415
        from openai import OpenAI  # noqa: PLC0415
        from novel_harness.config import RunnerConfig  # noqa: PLC0415
        from novel_harness.runners.base import TranslationJob  # noqa: PLC0415
        from novel_harness.runners.openai import DirectOpenAIRunner  # noqa: PLC0415
    except ImportError as error:  # pragma: no cover - environment dependent
        print(f"translator-agent unavailable: {error}", file=sys.stderr)
        return 3

    source = args.source_file.read_text(encoding="utf-8")[: args.max_chars]
    if not source.strip():
        print("translator-agent stage failed: source chapter text is empty", file=sys.stderr)
        return 1

    args.workspace.mkdir(parents=True, exist_ok=True)
    job = TranslationJob(
        run_id="qualification-0101",
        chapter=1,
        chunk_id="chunk-qualification",
        stage="translation",
        prompt="Translate the following chapter excerpt into Russian. Keep the meaning; this is a mock-inference qualification run.",
        source=source,
        context={},
        glossary={},
        workspace=args.workspace,
    )

    try:
        with MockProvider(mode="success", delay_seconds=0.0) as provider:
            config = RunnerConfig(model="qualification-mock", base_url=provider.base_url)
            client = OpenAI(api_key="EMPTY", base_url=config.base_url, max_retries=0)
            runner = DirectOpenAIRunner(config, "EMPTY", client)
            result = runner.run(job)
            evidence = {
                "stage": "translator-agent-mock-inference",
                "mock_model": MOCK_MODEL,
                "reported_model": result.model,
                "finish_reason": result.finish_reason,
                "requests": len(provider.calls),
                "source_chars": len(source),
                "translated_text": (result.text or "")[:200],
                "inference": "mock (loopback MockProvider); no real model contacted",
            }
    except Exception as error:  # noqa: BLE001 - qualification must report, not crash
        print(f"translator-agent stage failed: {error}", file=sys.stderr)
        return 1

    if not (result.text or "").strip():
        print("translator-agent stage failed: runner returned no text", file=sys.stderr)
        return 1

    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(evidence, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"translator mock inference OK ({evidence['requests']} request(s), model {evidence['reported_model']})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
