---
name: judgeknit
description: Audit LLM-as-a-Judge JSONL evaluation logs for position-flip bias, length bias, Cohen's kappa, and QWK calibration drift.
---

# judgeknit — LLM-as-a-Judge Bias & Calibration Auditor

## Workflow
1. Install zero-dependency Go binary: `brew install zhaizhoux/tap/judgeknit`
2. Audit judgment logs with CI threshold gating: `judgeknit audit judgments.jsonl --format markdown --fail-on high`
3. Generate offline SVG calibration dashboard: `judgeknit audit judgments.jsonl --format html --out report.html`
4. Interactive browser playground: https://zhaizhoux.github.io/judgeknit/
