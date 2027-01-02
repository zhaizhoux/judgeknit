# judgeknit

[![CI](https://github.com/zhaizhoux/judgeknit/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/judgeknit/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/Live_Playground-Try_in_Browser-fbbf24?style=flat&logo=googlechrome&logoColor=black)](https://zhaizhoux.github.io/judgeknit/)

**[Try the Live Calibration Playground (100% Client-Side) &rarr;](https://zhaizhoux.github.io/judgeknit/)** &nbsp;|&nbsp; [中文文档 (README_CN.md)](README_CN.md)

<p align="center">
  <img src="./assets/demo.svg" alt="judgeknit LLM-as-a-Judge bias and calibration audit demo" width="100%"/>
</p>

**Zero-dependency LLM-as-a-Judge bias and calibration auditor — measures position flip rate, verbosity bias, self-preference, scale collapse, Cohen's $\kappa$, and Quadratic Weighted Kappa (QWK) in milliseconds.**

Single Go binary. No Python, no SciPy, no pandas. Catches broken LLM graders before your eval dashboard lies to you.

## Why judgeknit?

Shipping an LLM-as-a-Judge without calibration is flying blind: a judge can look confident while picking whichever response appeared first, rewarding verbose fluff over concise accuracy, favoring its own model family, or dumping 80% of answers into score `5/5`.

| Failure Mode | Silent Eval Damage | `judgeknit` Detection |
|---|---|---|
| **Position Bias** (A/B swap flips verdict) | Winner depends on prompt order | `JK001`: exact flip rate + primacy vs recency breakdown |
| **Verbosity Bias** (longer output wins) | Models game evals by padding prose | `JK002`: pairwise longer-win % + length Spearman $\rho$ / Pearson $r$ |
| **Low Human Agreement** | Judge diverges from ground truth | `JK003`: exact Cohen's $\kappa$, QWK, Spearman $\rho$, and MAE |
| **Self-Preference** | GPT/Claude/Gemini favors its own outputs | `JK004`: self-win rate vs human baseline gap |
| **Scale Collapse** | 75%+ scores stuck on one bucket (`4` or `5`) | `JK005`: top-bucket concentration check |
| **Leniency / Harshness Drift** | Scores systematically shifted vs humans | `JK006`: mean bias (`judge - human`) |

## Features

- **Pairwise + Scalar Calibration in One Pass**: Reads simple JSONL logs with A/B + B/A swapped verdicts, response lengths, judge/candidate model names, and optional human gold labels.
- **Exact Non-Parametric Statistics in Pure Go**: Computes Cohen's $\kappa$, Quadratic Weighted Kappa (`QWK`), tie-adjusted Spearman $\rho$, Pearson $r$, MAE, and mean bias with zero external libraries.
- **CI Quality Gate (`--fail-on`)**: Blocks uncalibrated judge prompt updates in PRs with `--format table|json|markdown|html`.
- **Zero-CDN SVG Dashboard**: Exports a standalone dark-mode HTML + inline SVG bias & distribution report (`--format html --out report.html`).

## Quick Start

```bash
# Homebrew (macOS / Linux — no Go toolchain required)
brew install zhaizhoux/tap/judgeknit

# Or install via Go (prebuilt macOS/Linux/Windows binaries also in GitHub Releases)
go install github.com/zhaizhoux/judgeknit/cmd/judgeknit@latest

# 1) Run the 100% offline before/after judge calibration demo
judgeknit demo --html calibration.html

# 2) Audit your LLM judge JSONL log in CI
judgeknit audit eval_judgments.jsonl --fail-on high

# 3) Export a PR comment table or zero-CDN SVG dashboard
judgeknit audit eval_judgments.jsonl --format markdown
judgeknit audit eval_judgments.jsonl --format html --out judge-report.html
```

## Input JSONL Format

Each line can include pairwise fields, scalar fields, or both:

```json
{"id":"p1","judge_model":"gpt-4o","model_a":"gpt-4o","model_b":"claude-3.7","len_a":980,"len_b":310,"verdict_ab":"A","verdict_ba":"A","human_winner":"B","response_chars":980,"judge_score":5,"human_score":3}
```

## Real Demo Output (`judgeknit demo`)

```text
=== 1) Auditing Uncalibrated Single-Prompt LLM Judge ===
judgeknit — LLM-as-a-Judge Bias & Calibration Auditor
============================================================
Dataset           : demo/uncalibrated-gpt4o-judge.jsonl (8 records)
Calibration Score : 0/100 (Grade F) | HIGH=4 MEDIUM=2 LOW=1

Pairwise Metrics
------------------------------------------------------------
  Position Flip Rate  : 62.5% (5/8 swaps; primacy=4 recency=1)
  Longer-Answer Wins  : 100.0% (human baseline: 12.5%)
  Self-Preference     : 100.0% (6 matches; human: 16.7%)
  Human Agreement     : accuracy=12.5% | Cohen's kappa=-0.75 (n=8)

Scalar Rubric Metrics
------------------------------------------------------------
  Judge Mean / Collapse : mean=4.50 | top bucket [5]=75.0%
  Human Calibration     : QWK=-0.23 | Spearman=-0.52 | MAE=1.75 | bias=+1.25
  Verbosity Correlation : Spearman rho=0.76 | Pearson r=0.93

Findings
------------------------------------------------------------
  [HIGH  ] JK001 POSITION_BIAS        (flip_rate=62.5% (5/8))
          Judge flipped verdict on 62.5% of A/B position swaps (primacy=4, recency=1).
          Fix: Run bidirectional A/B + B/A swaps and count flips as ties, or switch to rubric-anchored scoring.
  [HIGH  ] JK002 VERBOSITY_BIAS       (longer_win_rate=100.0%)
          Judge picked the longer output 100.0% of the time (human baseline: 12.5%).
          Fix: Add explicit conciseness penalties to the judge rubric and normalize response length during calibration.
  [HIGH  ] JK003 LOW_HUMAN_AGREEMENT  (cohens_kappa=-0.75)
          Pairwise agreement with human labels is weak (Cohen's kappa=-0.75, accuracy=12.5%).
          Fix: Inspect disagreement examples, add few-shot boundary anchors, or upgrade the judge model.
  [HIGH  ] JK003 LOW_HUMAN_AGREEMENT  (qwk=-0.23)
          Scalar agreement with human ground truth is low (QWK=-0.23, Spearman rho=-0.52, MAE=1.75).
          Fix: Replace vague 1-5 prompts with binary checklist criteria or calibrated few-shot examples.
  [MEDIUM] JK004 SELF_PREFERENCE      (self_win_rate=100.0%)
          Judge favored its own model family at 100.0% (human baseline: 16.7%).
          Fix: Use a cross-family judge or multi-judge jury panel (e.g. Claude + GPT + Gemini).
  [MEDIUM] JK005 SCALE_COLLAPSE       (bucket[5]=75.0%)
          75.0% of scalar grades collapsed onto score 5, hurting eval sensitivity.
          Fix: Define concrete anchor descriptions for every score level or decompose into pass/fail sub-criteria.
  [LOW   ] JK006 SCORE_DRIFT          (mean_bias=+1.25)
          Judge is systematically lenient relative to humans (mean bias +1.25, judge=4.50 vs human=3.25).
          Fix: Add calibrated boundary examples around the midpoint score to recenter judge harshness.

=== 2) Auditing Calibrated Swapped Rubric Jury ===
judgeknit — LLM-as-a-Judge Bias & Calibration Auditor
============================================================
Dataset           : demo/calibrated-jury-v2.jsonl (8 records)
Calibration Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

Pairwise Metrics
------------------------------------------------------------
  Position Flip Rate  : 0.0% (0/8 swaps; primacy=0 recency=0)
  Longer-Answer Wins  : 25.0% (human baseline: 25.0%)
  Human Agreement     : accuracy=100.0% | Cohen's kappa=1.00 (n=8)

Scalar Rubric Metrics
------------------------------------------------------------
  Judge Mean / Collapse : mean=3.38 | top bucket [3]=25.0%
  Human Calibration     : QWK=1.00 | Spearman=1.00 | MAE=0.00 | bias=+0.00
  Verbosity Correlation : Spearman rho=-0.27 | Pearson r=-0.32

PASS — judge is well-calibrated with no significant bias detected.
```

## Architecture

- `internal/judge/judge.go`: JSONL parser, pairwise swap & self-preference analyzer, exact statistical engine (Cohen's kappa, QWK, tie-adjusted Spearman, Pearson), and rules `JK001`–`JK006`.
- `internal/judge/render.go`: Table, PR Markdown, JSON, and zero-CDN SVG HTML renderers.
- `cmd/judgeknit/main.go`: CLI entry point (`audit`, `demo`, `version`).

## Development

```bash
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```

---

## Related Zero-Dep AI-Agent DevTools

Install via Homebrew (`brew tap zhaizhoux/tap`) or Go — part of a cohesive zero-dependency CLI suite for AI coding agent teams:

| Tool | Purpose | Live / Install |
| :--- | :--- | :--- |
| **[`mcpcast`](https://github.com/zhaizhoux/mcpcast)** | Compile 1 MCP manifest -> **Claude Code, Cursor, VS Code, Windsurf & Codex TOML** + 7 security/drift gates | [Live Playground](https://zhaizhoux.github.io/mcpcast/) · `brew install zhaizhoux/tap/mcpcast` |
| **[`ruleweld`](https://github.com/zhaizhoux/ruleweld)** | Compile `.agents/rules/*.md` -> `CLAUDE.md`, `.cursor/rules/*.mdc`, `AGENTS.md`, Copilot & Windsurf + SARIF CI gate | [Live Playground](https://zhaizhoux.github.io/ruleweld/) · `brew install zhaizhoux/tap/ruleweld` |
| **[`mojiguard`](https://github.com/zhaizhoux/mojiguard)** | Block `\uXXXX` escape leaks, single-nibble CJK/Hangul drift, mojibake & Trojan Source BiDi before disk writes | `brew install zhaizhoux/tap/mojiguard` |
| **[`repoknit`](https://github.com/zhaizhoux/repoknit)** | Token-budgeted, BM25 + `git diff`-ranked codebase packer with 5-language symbol skeletons & secret redaction | `brew install zhaizhoux/tap/repoknit` |
| **[`toolleash`](https://github.com/zhaizhoux/toolleash)** | Sub-3ms Pre-Tool execution firewall, workspace path jail & SHA-256 tamper-evident audit log | `go install` · PreToolUse Hook |
| **[`judgeknit`](https://github.com/zhaizhoux/judgeknit)** | LLM-as-a-Judge bias & calibration auditor (position flip, length bias, Cohen's kappa, QWK, SVG dashboard) | `go install` · Zero-CDN SVG |

## License

MIT — see [LICENSE](LICENSE).

## GitHub Action (LLM-as-a-Judge Calibration CI Gate)

Gate pull requests on position-flip rate, verbosity bias, Cohen's kappa, and QWK drift in 3 lines (SHA-256 verified binary):

```yaml
- uses: zhaizhoux/judgeknit@v1
  with:
    mode: audit
    file: evals/judgments.jsonl
    format: markdown
    fail-on: high
```

## Claude Code Native Plugin

Install `judgeknit` directly via the Claude Code plugin marketplace (also ships `.codex-plugin/plugin.json` & `skills/judgeknit/SKILL.md` for OpenAI Codex):

```bash
claude plugin marketplace add zhaizhoux/judgeknit
claude plugin install judgeknit@judgeknit
```
