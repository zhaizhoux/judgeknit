package judge

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnalyzeBiasedDatasetTriggersAllSixRules(t *testing.T) {
	rep := Analyze("biased.jsonl", DemoBiasedRecords())
	got := make(map[string]int)
	for _, f := range rep.Findings {
		got[f.RuleID]++
	}
	for _, want := range []string{"JK001", "JK002", "JK003", "JK004", "JK005", "JK006"} {
		if got[want] == 0 {
			t.Errorf("expected rule %s to fire, findings=%+v", want, rep.Findings)
		}
	}
	if rep.Grade != "F" || rep.CalibrationScore != 0 {
		t.Errorf("expected Grade F (0), got %s (%d)", rep.Grade, rep.CalibrationScore)
	}
	if rep.Pairwise.FlipRate <= 0.5 {
		t.Errorf("expected high flip rate, got %.2f", rep.Pairwise.FlipRate)
	}
	if rep.Pairwise.LongerWinRate <= 0.8 {
		t.Errorf("expected strong verbosity win rate, got %.2f", rep.Pairwise.LongerWinRate)
	}

	tbl := FormatTable(rep)
	md := FormatMarkdown(rep)
	htmlOut := FormatHTML(rep)
	js, err := FormatJSON(rep)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tbl, "JK001") || !strings.Contains(md, "POSITION_BIAS") || !strings.Contains(htmlOut, "<svg") || !strings.Contains(string(js), "VERBOSITY_BIAS") {
		t.Errorf("render outputs incomplete")
	}
}

func TestAnalyzeCalibratedDatasetScoresGradeA(t *testing.T) {
	rep := Analyze("calibrated.jsonl", DemoCalibratedRecords())
	if len(rep.Findings) != 0 || rep.CalibrationScore != 100 || rep.Grade != "A" {
		t.Fatalf("expected clean 100/100 Grade A, got score=%d grade=%s findings=%+v",
			rep.CalibrationScore, rep.Grade, rep.Findings)
	}
	if math.Abs(rep.Scalar.QWK-1.0) > 1e-6 || math.Abs(rep.Pairwise.CohensKappa-1.0) > 1e-6 {
		t.Errorf("expected perfect agreement, got QWK=%.4f kappa=%.4f", rep.Scalar.QWK, rep.Pairwise.CohensKappa)
	}
	if !strings.Contains(FormatTable(rep), "PASS") || !strings.Contains(FormatHTML(rep), "PASS") {
		t.Errorf("expected PASS banner in clean output")
	}
}

func TestScalarVerbosityRuleAndLoadJSONL(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "scalar.jsonl")
	content := strings.Join([]string{
		`{"id":"1","response_chars":100,"judge_score":1,"human_score":4}`,
		`{"id":"2","response_chars":300,"judge_score":2,"human_score":3}`,
		`{"id":"3","response_chars":500,"judge_score":3,"human_score":2}`,
		`{"id":"4","response_chars":700,"judge_score":4,"human_score":2}`,
		`{"id":"5","response_chars":900,"judge_score":5,"human_score":1}`,
	}, "\n") + "\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	recs, err := LoadJSONL(p)
	if err != nil {
		t.Fatalf("LoadJSONL: %v", err)
	}
	rep := Analyze(p, recs)
	if rep.Scalar.VerbositySpearman < 0.99 {
		t.Errorf("expected Spearman rho ~1.0, got %.3f", rep.Scalar.VerbositySpearman)
	}
	foundJK002 := false
	for _, f := range rep.Findings {
		if f.RuleID == "JK002" {
			foundJK002 = true
		}
	}
	if !foundJK002 {
		t.Errorf("expected scalar JK002 verbosity bias, got %+v", rep.Findings)
	}

	if _, err := LoadJSONL("/nonexistent/eval.jsonl"); err == nil {
		t.Error("expected missing file error")
	}
	badFile := filepath.Join(dir, "bad.jsonl")
	_ = os.WriteFile(badFile, []byte("{bad json\n"), 0o644)
	if _, err := LoadJSONL(badFile); err == nil {
		t.Error("expected parse error")
	}
	emptyFile := filepath.Join(dir, "empty.jsonl")
	_ = os.WriteFile(emptyFile, []byte("\n\n"), 0o644)
	if _, err := LoadJSONL(emptyFile); err == nil {
		t.Error("expected empty file error")
	}
}

func TestStatisticalPrimitives(t *testing.T) {
	ranks := averageRanks([]float64{10, 20, 20, 30})
	if ranks[0] != 1 || ranks[1] != 2.5 || ranks[2] != 2.5 || ranks[3] != 4 {
		t.Errorf("unexpected tie ranks: %+v", ranks)
	}
	if k := cohensKappa([]string{"A", "B", "TIE"}, []string{"A", "B", "TIE"}); math.Abs(k-1.0) > 1e-6 {
		t.Errorf("expected kappa=1.0, got %.4f", k)
	}
	if q := quadraticWeightedKappa([]float64{1, 2, 3, 4, 5}, []float64{1, 2, 3, 4, 5}); math.Abs(q-1.0) > 1e-6 {
		t.Errorf("expected QWK=1.0, got %.4f", q)
	}
	// 0-1 小数刻度完全反向评分应返回 -1.0，而非被四舍五入折叠为 1.0。
	a := []float64{0.9, 0.9, 0.9, 0.6, 0.6, 0.6}
	b := []float64{0.6, 0.6, 0.6, 0.9, 0.9, 0.9}
	if q := quadraticWeightedKappa(a, b); math.Abs(q-(-1.0)) > 1e-9 {
		t.Errorf("expected QWK=-1.0 for inverted 0-1 scores, got %.6f", q)
	}
	// 整数刻度应与经典二次加权混淆矩阵结果一致，且与等比例缩放无关。
	intA := []float64{1, 2, 3, 4, 5, 2, 4, 5}
	intB := []float64{1, 3, 2, 5, 4, 1, 4, 3}
	scaledA := []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.2, 0.4, 0.5}
	scaledB := []float64{0.1, 0.3, 0.2, 0.5, 0.4, 0.1, 0.4, 0.3}
	qInt := quadraticWeightedKappa(intA, intB)
	qScaled := quadraticWeightedKappa(scaledA, scaledB)
	if math.Abs(qInt-5.0/7.0) > 1e-12 {
		t.Errorf("expected exact matrix-equivalent QWK=5/7, got %.12f", qInt)
	}
	if math.Abs(qInt-qScaled) > 1e-9 {
		t.Errorf("expected scale-invariant QWK, int=%.9f scaled=%.9f", qInt, qScaled)
	}
	// 常数分歧（全 0.9 vs 全 0.6）期望与观测误差相等，QWK 应为 0。
	if q := quadraticWeightedKappa([]float64{0.9, 0.9, 0.9}, []float64{0.6, 0.6, 0.6}); math.Abs(q) > 1e-9 {
		t.Errorf("expected QWK=0.0 for constant disagreeing scores, got %.6f", q)
	}
	// 常数完全一致（全 0.7 vs 全 0.7）QWK 应为 1.0。
	if q := quadraticWeightedKappa([]float64{0.7, 0.7, 0.7}, []float64{0.7, 0.7, 0.7}); math.Abs(q-1.0) > 1e-9 {
		t.Errorf("expected QWK=1.0 for constant identical scores, got %.6f", q)
	}
}

func TestAnalyzeInvertedFractionalScoresTriggersJK003(t *testing.T) {
	recs := []Record{
		{ID: "s0", JudgeScore: fp(0.9), HumanScore: fp(0.6)},
		{ID: "s1", JudgeScore: fp(0.9), HumanScore: fp(0.6)},
		{ID: "s2", JudgeScore: fp(0.9), HumanScore: fp(0.6)},
		{ID: "s3", JudgeScore: fp(0.6), HumanScore: fp(0.9)},
		{ID: "s4", JudgeScore: fp(0.6), HumanScore: fp(0.9)},
		{ID: "s5", JudgeScore: fp(0.6), HumanScore: fp(0.9)},
	}
	rep := Analyze("inverted_01.jsonl", recs)
	if math.Abs(rep.Scalar.QWK-(-1.0)) > 1e-6 {
		t.Errorf("expected QWK=-1.0, got %.4f", rep.Scalar.QWK)
	}
	if math.Abs(rep.Scalar.SpearmanRho-(-1.0)) > 1e-6 {
		t.Errorf("expected Spearman=-1.0, got %.4f", rep.Scalar.SpearmanRho)
	}
	if math.Abs(rep.Scalar.MAE-0.30) > 1e-6 {
		t.Errorf("expected MAE=0.30, got %.4f", rep.Scalar.MAE)
	}
	foundJK003 := false
	for _, f := range rep.Findings {
		if f.RuleID == "JK003" {
			foundJK003 = true
		}
	}
	if !foundJK003 {
		t.Errorf("expected JK003 to fire for inverted 0-1 scores, findings=%+v", rep.Findings)
	}
	if rep.HighCount == 0 || rep.Grade == "A" {
		t.Errorf("expected failing audit grade, got high=%d score=%d grade=%s", rep.HighCount, rep.CalibrationScore, rep.Grade)
	}
}
