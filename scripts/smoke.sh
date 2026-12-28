#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/judgeknit" ./cmd/judgeknit

"$TMP_DIR/judgeknit" version | grep -q "judgeknit v"

"$TMP_DIR/judgeknit" demo --html "$TMP_DIR/dash.html" > "$TMP_DIR/demo.txt"
grep -q "JK001" "$TMP_DIR/demo.txt"
grep -q "JK002" "$TMP_DIR/demo.txt"
grep -q "100/100 (Grade A)" "$TMP_DIR/demo.txt"
grep -q "<svg" "$TMP_DIR/dash.html"

cat <<'EOF' > "$TMP_DIR/eval.jsonl"
{"id":"1","judge_model":"gpt-4o","model_a":"gpt-4o","model_b":"claude","len_a":900,"len_b":200,"verdict_ab":"A","verdict_ba":"A","human_winner":"B","response_chars":900,"judge_score":5,"human_score":2}
{"id":"2","judge_model":"gpt-4o","model_a":"gpt-4o","model_b":"claude","len_a":850,"len_b":210,"verdict_ab":"A","verdict_ba":"A","human_winner":"B","response_chars":850,"judge_score":5,"human_score":2}
{"id":"3","judge_model":"gpt-4o","model_a":"gpt-4o","model_b":"claude","len_a":800,"len_b":220,"verdict_ab":"A","verdict_ba":"A","human_winner":"B","response_chars":800,"judge_score":5,"human_score":3}
{"id":"4","judge_model":"gpt-4o","model_a":"gpt-4o","model_b":"claude","len_a":750,"len_b":230,"verdict_ab":"A","verdict_ba":"A","human_winner":"B","response_chars":750,"judge_score":5,"human_score":2}
EOF

set +e
"$TMP_DIR/judgeknit" audit "$TMP_DIR/eval.jsonl" --format json > "$TMP_DIR/audit.json"
rc=$?
set -e
if [ "$rc" -ne 1 ]; then
  echo "expected exit code 1 for biased judge, got $rc"
  exit 1
fi
grep -q '"POSITION_BIAS"' "$TMP_DIR/audit.json"

echo "smoke test passed"
