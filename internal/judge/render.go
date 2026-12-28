package judge

import (
	"encoding/json"
	"fmt"
	"html"
	"sort"
	"strings"
)

// FormatTable renders a crisp terminal calibration audit report.
func FormatTable(r *Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "judgeknit — LLM-as-a-Judge Bias & Calibration Auditor\n")
	fmt.Fprintf(&b, "============================================================\n")
	fmt.Fprintf(&b, "Dataset           : %s (%d records)\n", r.Source, r.Records)
	fmt.Fprintf(&b, "Calibration Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.CalibrationScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if r.Pairwise.TotalPairs > 0 {
		b.WriteString("\nPairwise Metrics\n------------------------------------------------------------\n")
		fmt.Fprintf(&b, "  Position Flip Rate  : %.1f%% (%d/%d swaps; primacy=%d recency=%d)\n",
			r.Pairwise.FlipRate*100, r.Pairwise.FlipCount, r.Pairwise.SwapPairs,
			r.Pairwise.PrimacyBiasCount, r.Pairwise.RecencyBiasCount)
		fmt.Fprintf(&b, "  Longer-Answer Wins  : %.1f%% (human baseline: %.1f%%)\n",
			r.Pairwise.LongerWinRate*100, r.Pairwise.HumanLongerWinRate*100)
		if r.Pairwise.SelfMatches > 0 {
			fmt.Fprintf(&b, "  Self-Preference     : %.1f%% (%d matches; human: %.1f%%)\n",
				r.Pairwise.SelfWinRate*100, r.Pairwise.SelfMatches, r.Pairwise.HumanSelfWinRate*100)
		}
		if r.Pairwise.HumanLabeled > 0 {
			fmt.Fprintf(&b, "  Human Agreement     : accuracy=%.1f%% | Cohen's kappa=%.2f (n=%d)\n",
				r.Pairwise.HumanAccuracy*100, r.Pairwise.CohensKappa, r.Pairwise.HumanLabeled)
		}
	}

	if r.Scalar.Count > 0 {
		b.WriteString("\nScalar Rubric Metrics\n------------------------------------------------------------\n")
		fmt.Fprintf(&b, "  Judge Mean / Collapse : mean=%.2f | top bucket [%s]=%.1f%%\n",
			r.Scalar.JudgeMean, r.Scalar.MaxBucketLabel, r.Scalar.MaxBucketShare*100)
		if r.Scalar.HumanLabeled > 0 {
			fmt.Fprintf(&b, "  Human Calibration     : QWK=%.2f | Spearman=%.2f | MAE=%.2f | bias=%+.2f\n",
				r.Scalar.QWK, r.Scalar.SpearmanRho, r.Scalar.MAE, r.Scalar.MeanBias)
		}
		fmt.Fprintf(&b, "  Verbosity Correlation : Spearman rho=%.2f | Pearson r=%.2f\n",
			r.Scalar.VerbositySpearman, r.Scalar.VerbosityPearson)
	}

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — judge is well-calibrated with no significant bias detected.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n------------------------------------------------------------\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%-6s] %-5s %-20s (%s)\n", f.Severity, f.RuleID, f.Kind, f.Metric)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a PR-ready markdown summary table.
func FormatMarkdown(r *Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### judgeknit Audit — `%s` (%d/100, Grade `%s`)\n\n", r.Source, r.CalibrationScore, r.Grade)
	if len(r.Findings) == 0 {
		b.WriteString("No judge bias or calibration defects found.\n")
		return b.String()
	}
	b.WriteString("| Severity | Rule | Bias / Defect | Metric | Detail |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | %s |\n",
			f.Severity, f.RuleID, f.Kind, f.Metric, strings.ReplaceAll(f.Detail, "|", "\\|"))
	}
	return b.String()
}

// FormatHTML renders a zero-CDN self-contained SVG calibration dashboard.
func FormatHTML(r *Report) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>judgeknit Calibration Report</title><style>`)
	b.WriteString(`body{font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#e2e8f0;margin:0;padding:28px;line-height:1.5}`)
	b.WriteString(`.wrap{max-width:920px;margin:0 auto}.card{background:#1e293b;border:1px solid #334155;border-radius:12px;padding:18px;margin-bottom:16px}`)
	b.WriteString(`.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:12px;margin-bottom:16px}`)
	b.WriteString(`.kpi{background:#0f172a;border:1px solid #334155;border-radius:10px;padding:12px}.kpi b{font-size:22px;display:block;color:#38bdf8}`)
	b.WriteString(`.badge{display:inline-block;padding:2px 8px;border-radius:999px;font-size:12px;font-weight:700}.HIGH{background:#7f1d1d;color:#fecaca}.MEDIUM{background:#78350f;color:#fde68a}.LOW{background:#1e3a8a;color:#bfdbfe}`)
	b.WriteString(`table{width:100%;border-collapse:collapse}th,td{text-align:left;padding:8px;border-bottom:1px solid #334155;font-size:13px}`)
	b.WriteString(`</style></head><body><div class="wrap">`)
	fmt.Fprintf(&b, `<h1>judgeknit Calibration Dashboard</h1><p>Dataset: <code>%s</code> (%d records)</p>`, html.EscapeString(r.Source), r.Records)

	b.WriteString(`<div class="grid">`)
	fmt.Fprintf(&b, `<div class="kpi">Calibration Score<b>%d/100 (Grade %s)</b></div>`, r.CalibrationScore, html.EscapeString(r.Grade))
	fmt.Fprintf(&b, `<div class="kpi">Position Flip Rate<b>%.1f%%</b></div>`, r.Pairwise.FlipRate*100)
	fmt.Fprintf(&b, `<div class="kpi">Longer-Answer Win<b>%.1f%%</b></div>`, r.Pairwise.LongerWinRate*100)
	fmt.Fprintf(&b, `<div class="kpi">Human QWK / Kappa<b>%.2f / %.2f</b></div>`, r.Scalar.QWK, r.Pairwise.CohensKappa)
	b.WriteString(`</div>`)

	// Zero-CDN inline SVG horizontal bar chart of key risk metrics
	bars := []struct {
		label string
		val   float64
		color string
	}{
		{"Position Flip Rate", r.Pairwise.FlipRate * 100, "#f87171"},
		{"Longer-Answer Win Rate", r.Pairwise.LongerWinRate * 100, "#fbbf24"},
		{"Top Score Bucket Share", r.Scalar.MaxBucketShare * 100, "#a78bfa"},
		{"Calibration Health Score", float64(r.CalibrationScore), "#34d399"},
	}
	b.WriteString(`<div class="card"><h3>Bias & Calibration Gauges</h3><svg viewBox="0 0 640 165" width="100%" height="165" xmlns="http://www.w3.org/2000/svg">`)
	for i, bar := range bars {
		y := 12 + i*38
		w := bar.val * 3.6
		if w < 2 {
			w = 2
		}
		if w > 360 {
			w = 360
		}
		fmt.Fprintf(&b, `<text x="6" y="%d" fill="#cbd5e1" font-size="13">%s</text>`, y+16, html.EscapeString(bar.label))
		fmt.Fprintf(&b, `<rect x="200" y="%d" width="360" height="22" rx="5" fill="#0f172a"/>`, y)
		fmt.Fprintf(&b, `<rect x="200" y="%d" width="%.1f" height="22" rx="5" fill="%s"/>`, y, w, bar.color)
		fmt.Fprintf(&b, `<text x="572" y="%d" fill="#f8fafc" font-size="13">%.1f%%</text>`, y+16, bar.val)
	}
	b.WriteString(`</svg></div>`)

	if len(r.Scalar.Distribution) > 0 {
		var keys []string
		for k := range r.Scalar.Distribution {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString(`<div class="card"><h3>Scalar Score Distribution</h3><table><tr><th>Score</th><th>Count</th><th>Share</th></tr>`)
		for _, k := range keys {
			c := r.Scalar.Distribution[k]
			fmt.Fprintf(&b, `<tr><td>%s</td><td>%d</td><td>%.1f%%</td></tr>`, html.EscapeString(k), c, float64(c)*100/float64(r.Scalar.Count))
		}
		b.WriteString(`</table></div>`)
	}

	b.WriteString(`<div class="card"><h3>Findings</h3>`)
	if len(r.Findings) == 0 {
		b.WriteString(`<p>PASS — No calibration or bias defects detected.</p>`)
	} else {
		b.WriteString(`<table><tr><th>Severity</th><th>Rule</th><th>Kind</th><th>Metric</th><th>Detail</th></tr>`)
		for _, f := range r.Findings {
			fmt.Fprintf(&b, `<tr><td><span class="badge %s">%s</span></td><td><code>%s</code></td><td>%s</td><td><code>%s</code></td><td>%s</td></tr>`,
				html.EscapeString(f.Severity), html.EscapeString(f.Severity), html.EscapeString(f.RuleID),
				html.EscapeString(f.Kind), html.EscapeString(f.Metric), html.EscapeString(f.Detail))
		}
		b.WriteString(`</table>`)
	}
	b.WriteString(`</div></div></body></html>`)
	return b.String()
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
