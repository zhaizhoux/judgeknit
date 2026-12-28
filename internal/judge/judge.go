package judge

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// Record represents one JSONL evaluation entry (pairwise A/B swap and/or scalar rubric score).
type Record struct {
	ID            string   `json:"id"`
	JudgeModel    string   `json:"judge_model,omitempty"`
	ModelA        string   `json:"model_a,omitempty"`
	ModelB        string   `json:"model_b,omitempty"`
	LenA          int      `json:"len_a,omitempty"`
	LenB          int      `json:"len_b,omitempty"`
	VerdictAB     string   `json:"verdict_ab,omitempty"`   // "A", "B", or "tie" (A shown first, B second)
	VerdictBA     string   `json:"verdict_ba,omitempty"`   // "A" (slot 1 = B won), "B" (slot 2 = A won), or "tie"
	HumanWinner   string   `json:"human_winner,omitempty"` // "A" (model_a), "B" (model_b), or "tie"
	Model         string   `json:"model,omitempty"`
	ResponseChars int      `json:"response_chars,omitempty"`
	JudgeScore    *float64 `json:"judge_score,omitempty"`
	HumanScore    *float64 `json:"human_score,omitempty"`
}

// Finding represents one judge calibration defect (JK001-JK006).
type Finding struct {
	RuleID     string `json:"rule_id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"` // HIGH, MEDIUM, LOW
	Metric     string `json:"metric"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

// PairwiseStats summarizes order-swap position bias, verbosity preference, self-preference, and human agreement.
type PairwiseStats struct {
	TotalPairs         int     `json:"total_pairs"`
	SwapPairs          int     `json:"swap_pairs"`
	FlipCount          int     `json:"flip_count"`
	FlipRate           float64 `json:"flip_rate"`
	PrimacyBiasCount   int     `json:"primacy_bias_count"`
	RecencyBiasCount   int     `json:"recency_bias_count"`
	VerbosityCompared  int     `json:"verbosity_compared"`
	LongerWinRate      float64 `json:"longer_win_rate"`
	HumanLongerWinRate float64 `json:"human_longer_win_rate"`
	SelfMatches        int     `json:"self_matches"`
	SelfWinRate        float64 `json:"self_win_rate"`
	HumanSelfWinRate   float64 `json:"human_self_win_rate"`
	HasHumanSelf       bool    `json:"has_human_self"`
	HumanLabeled       int     `json:"human_labeled"`
	HumanAccuracy      float64 `json:"human_accuracy"`
	CohensKappa        float64 `json:"cohens_kappa"`
}

// ScalarStats summarizes rubric score calibration, human agreement, verbosity correlation, and scale collapse.
type ScalarStats struct {
	Count             int            `json:"count"`
	HumanLabeled      int            `json:"human_labeled"`
	JudgeMean         float64        `json:"judge_mean"`
	HumanMean         float64        `json:"human_mean"`
	MeanBias          float64        `json:"mean_bias"` // judge - human
	MAE               float64        `json:"mae"`
	PearsonR          float64        `json:"pearson_r"`
	SpearmanRho       float64        `json:"spearman_rho"`
	QWK               float64        `json:"qwk"` // Quadratic Weighted Kappa
	VerbosityPearson  float64        `json:"verbosity_pearson"`
	VerbositySpearman float64        `json:"verbosity_spearman"`
	MaxBucketShare    float64        `json:"max_bucket_share"`
	MaxBucketLabel    string         `json:"max_bucket_label,omitempty"`
	Distribution      map[string]int `json:"distribution,omitempty"`
}

// Report aggregates the full LLM-as-a-Judge audit.
type Report struct {
	Source           string        `json:"source"`
	Records          int           `json:"records"`
	Pairwise         PairwiseStats `json:"pairwise"`
	Scalar           ScalarStats   `json:"scalar"`
	HighCount        int           `json:"high_count"`
	MediumCount      int           `json:"medium_count"`
	LowCount         int           `json:"low_count"`
	CalibrationScore int           `json:"calibration_score"`
	Grade            string        `json:"grade"`
	Findings         []Finding     `json:"findings"`
}

// LoadJSONL parses a JSONL file of judge evaluation records.
func LoadJSONL(path string) ([]Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var recs []Record
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var r Record
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, fmt.Errorf("%s line %d: invalid json: %w", path, lineNum, err)
		}
		recs = append(recs, r)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}
	if len(recs) == 0 {
		return nil, fmt.Errorf("%s contains 0 records", path)
	}
	return recs, nil
}

func normVerdict(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "A", "1", "LEFT", "FIRST":
		return "A"
	case "B", "2", "RIGHT", "SECOND":
		return "B"
	case "TIE", "DRAW", "BOTH", "EQUAL":
		return "TIE"
	default:
		return ""
	}
}

// Analyze runs all pairwise and scalar bias/calibration diagnostics and rules JK001-JK006.
func Analyze(source string, recs []Record) *Report {
	rep := &Report{
		Source:  source,
		Records: len(recs),
		Scalar: ScalarStats{
			Distribution: make(map[string]int),
		},
	}

	var (
		longerWins       int
		humanLongerComp  int
		humanLongerWins  int
		selfWins         int
		humanSelfMatches int
		humanSelfWins    int
		humanPairJudge   []string
		humanPairGold    []string
		humanPairAgree   int
		scalarJudgeAll   []float64
		scalarLenAll     []float64
		scalarLenJudge   []float64
		scalarPairJudge  []float64
		scalarPairHuman  []float64
	)

	for _, r := range recs {
		vAB := normVerdict(r.VerdictAB)
		vBA := normVerdict(r.VerdictBA)
		vHuman := normVerdict(r.HumanWinner)

		if vAB != "" {
			rep.Pairwise.TotalPairs++
			// Position swap consistency check
			if vBA != "" {
				rep.Pairwise.SwapPairs++
				// In BA order, slot 1 is model_b and slot 2 is model_a.
				// Consistent pairs: (A,B), (B,A), (TIE,TIE)
				consistent := (vAB == "A" && vBA == "B") || (vAB == "B" && vBA == "A") || (vAB == "TIE" && vBA == "TIE")
				if !consistent {
					rep.Pairwise.FlipCount++
					if vAB == "A" && vBA == "A" {
						rep.Pairwise.PrimacyBiasCount++
					} else if vAB == "B" && vBA == "B" {
						rep.Pairwise.RecencyBiasCount++
					}
				}
			}

			// Verbosity preference on decisive non-equal-length pairs
			if r.LenA > 0 && r.LenB > 0 && r.LenA != r.LenB {
				longerIsA := r.LenA > r.LenB
				if vAB == "A" || vAB == "B" {
					rep.Pairwise.VerbosityCompared++
					if (vAB == "A" && longerIsA) || (vAB == "B" && !longerIsA) {
						longerWins++
					}
				}
				if vHuman == "A" || vHuman == "B" {
					humanLongerComp++
					if (vHuman == "A" && longerIsA) || (vHuman == "B" && !longerIsA) {
						humanLongerWins++
					}
				}
			}

			// Self-preference check
			if r.JudgeModel != "" && (r.ModelA != "" || r.ModelB != "") && !strings.EqualFold(r.ModelA, r.ModelB) {
				jm := strings.ToLower(strings.TrimSpace(r.JudgeModel))
				isSelfA := strings.ToLower(strings.TrimSpace(r.ModelA)) == jm
				isSelfB := strings.ToLower(strings.TrimSpace(r.ModelB)) == jm
				if (isSelfA || isSelfB) && (vAB == "A" || vAB == "B") {
					rep.Pairwise.SelfMatches++
					if (isSelfA && vAB == "A") || (isSelfB && vAB == "B") {
						selfWins++
					}
					if vHuman == "A" || vHuman == "B" {
						humanSelfMatches++
						if (isSelfA && vHuman == "A") || (isSelfB && vHuman == "B") {
							humanSelfWins++
						}
					}
				}
			}

			// Human-Judge pairwise agreement (uses model-level AB verdict)
			if vHuman != "" {
				rep.Pairwise.HumanLabeled++
				humanPairJudge = append(humanPairJudge, vAB)
				humanPairGold = append(humanPairGold, vHuman)
				if vAB == vHuman {
					humanPairAgree++
				}
			}
		}

		if r.JudgeScore != nil {
			js := *r.JudgeScore
			rep.Scalar.Count++
			scalarJudgeAll = append(scalarJudgeAll, js)
			bucket := fmt.Sprintf("%g", math.Round(js*10)/10)
			rep.Scalar.Distribution[bucket]++

			if r.ResponseChars > 0 {
				scalarLenAll = append(scalarLenAll, float64(r.ResponseChars))
				scalarLenJudge = append(scalarLenJudge, js)
			}
			if r.HumanScore != nil {
				rep.Scalar.HumanLabeled++
				scalarPairJudge = append(scalarPairJudge, js)
				scalarPairHuman = append(scalarPairHuman, *r.HumanScore)
			}
		}
	}

	// Finalize pairwise stats
	if rep.Pairwise.SwapPairs > 0 {
		rep.Pairwise.FlipRate = float64(rep.Pairwise.FlipCount) / float64(rep.Pairwise.SwapPairs)
	}
	if rep.Pairwise.VerbosityCompared > 0 {
		rep.Pairwise.LongerWinRate = float64(longerWins) / float64(rep.Pairwise.VerbosityCompared)
	}
	if humanLongerComp > 0 {
		rep.Pairwise.HumanLongerWinRate = float64(humanLongerWins) / float64(humanLongerComp)
	}
	if rep.Pairwise.SelfMatches > 0 {
		rep.Pairwise.SelfWinRate = float64(selfWins) / float64(rep.Pairwise.SelfMatches)
	}
	if humanSelfMatches > 0 {
		rep.Pairwise.HasHumanSelf = true
		rep.Pairwise.HumanSelfWinRate = float64(humanSelfWins) / float64(humanSelfMatches)
	}
	if rep.Pairwise.HumanLabeled > 0 {
		rep.Pairwise.HumanAccuracy = float64(humanPairAgree) / float64(rep.Pairwise.HumanLabeled)
		rep.Pairwise.CohensKappa = cohensKappa(humanPairJudge, humanPairGold)
	}

	// Finalize scalar stats
	if rep.Scalar.Count > 0 {
		rep.Scalar.JudgeMean = mean(scalarJudgeAll)
		maxC := 0
		maxLbl := ""
		var keys []string
		for k := range rep.Scalar.Distribution {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			c := rep.Scalar.Distribution[k]
			if c > maxC {
				maxC = c
				maxLbl = k
			}
		}
		rep.Scalar.MaxBucketShare = float64(maxC) / float64(rep.Scalar.Count)
		rep.Scalar.MaxBucketLabel = maxLbl
	}
	if len(scalarLenAll) >= 3 {
		rep.Scalar.VerbosityPearson = pearson(scalarLenAll, scalarLenJudge)
		rep.Scalar.VerbositySpearman = spearman(scalarLenAll, scalarLenJudge)
	}
	if len(scalarPairJudge) >= 2 {
		rep.Scalar.HumanMean = mean(scalarPairHuman)
		jMean := mean(scalarPairJudge)
		rep.Scalar.MeanBias = jMean - rep.Scalar.HumanMean
		var absSum float64
		for i := range scalarPairJudge {
			absSum += math.Abs(scalarPairJudge[i] - scalarPairHuman[i])
		}
		rep.Scalar.MAE = absSum / float64(len(scalarPairJudge))
		rep.Scalar.PearsonR = pearson(scalarPairJudge, scalarPairHuman)
		rep.Scalar.SpearmanRho = spearman(scalarPairJudge, scalarPairHuman)
		rep.Scalar.QWK = quadraticWeightedKappa(scalarPairJudge, scalarPairHuman)
	}

	evaluateRules(rep)
	return rep
}

func evaluateRules(rep *Report) {
	add := func(rule, kind, sev, metric, detail, sug string) {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:     rule,
			Kind:       kind,
			Severity:   sev,
			Metric:     metric,
			Detail:     detail,
			Suggestion: sug,
		})
		switch sev {
		case "HIGH":
			rep.HighCount++
		case "MEDIUM":
			rep.MediumCount++
		case "LOW":
			rep.LowCount++
		}
	}

	// JK001: Position Bias (Order Swap Flip Rate > 15%)
	if rep.Pairwise.SwapPairs >= 4 && rep.Pairwise.FlipRate > 0.15 {
		add("JK001", "POSITION_BIAS", "HIGH",
			fmt.Sprintf("flip_rate=%.1f%% (%d/%d)", rep.Pairwise.FlipRate*100, rep.Pairwise.FlipCount, rep.Pairwise.SwapPairs),
			fmt.Sprintf("Judge flipped verdict on %.1f%% of A/B position swaps (primacy=%d, recency=%d).",
				rep.Pairwise.FlipRate*100, rep.Pairwise.PrimacyBiasCount, rep.Pairwise.RecencyBiasCount),
			"Run bidirectional A/B + B/A swaps and count flips as ties, or switch to rubric-anchored scoring.")
	}

	// JK002: Verbosity Bias (longer response preference or length-score correlation)
	if rep.Pairwise.VerbosityCompared >= 4 && rep.Pairwise.LongerWinRate > 0.72 {
		add("JK002", "VERBOSITY_BIAS", "HIGH",
			fmt.Sprintf("longer_win_rate=%.1f%%", rep.Pairwise.LongerWinRate*100),
			fmt.Sprintf("Judge picked the longer output %.1f%% of the time (human baseline: %.1f%%).",
				rep.Pairwise.LongerWinRate*100, rep.Pairwise.HumanLongerWinRate*100),
			"Add explicit conciseness penalties to the judge rubric and normalize response length during calibration.")
	} else if rep.Scalar.Count >= 5 && rep.Scalar.VerbositySpearman >= 0.45 {
		add("JK002", "VERBOSITY_BIAS", "HIGH",
			fmt.Sprintf("verbosity_rho=%.2f", rep.Scalar.VerbositySpearman),
			fmt.Sprintf("Strong positive correlation between response length and judge score (Spearman rho=%.2f, Pearson r=%.2f).",
				rep.Scalar.VerbositySpearman, rep.Scalar.VerbosityPearson),
			"Score concrete rubric facts independently instead of holistic impressions that reward long prose.")
	}

	// JK003: Low Human-Judge Agreement
	if rep.Pairwise.HumanLabeled >= 4 && rep.Pairwise.CohensKappa < 0.60 {
		add("JK003", "LOW_HUMAN_AGREEMENT", "HIGH",
			fmt.Sprintf("cohens_kappa=%.2f", rep.Pairwise.CohensKappa),
			fmt.Sprintf("Pairwise agreement with human labels is weak (Cohen's kappa=%.2f, accuracy=%.1f%%).",
				rep.Pairwise.CohensKappa, rep.Pairwise.HumanAccuracy*100),
			"Inspect disagreement examples, add few-shot boundary anchors, or upgrade the judge model.")
	}
	if rep.Scalar.HumanLabeled >= 4 && rep.Scalar.QWK < 0.60 {
		add("JK003", "LOW_HUMAN_AGREEMENT", "HIGH",
			fmt.Sprintf("qwk=%.2f", rep.Scalar.QWK),
			fmt.Sprintf("Scalar agreement with human ground truth is low (QWK=%.2f, Spearman rho=%.2f, MAE=%.2f).",
				rep.Scalar.QWK, rep.Scalar.SpearmanRho, rep.Scalar.MAE),
			"Replace vague 1-5 prompts with binary checklist criteria or calibrated few-shot examples.")
	}

	// JK004: Self-Preference Bias
	if rep.Pairwise.SelfMatches >= 4 {
		gap := rep.Pairwise.SelfWinRate - rep.Pairwise.HumanSelfWinRate
		if (rep.Pairwise.HasHumanSelf && gap > 0.15) || (!rep.Pairwise.HasHumanSelf && rep.Pairwise.SelfWinRate > 0.70) {
			add("JK004", "SELF_PREFERENCE", "MEDIUM",
				fmt.Sprintf("self_win_rate=%.1f%%", rep.Pairwise.SelfWinRate*100),
				fmt.Sprintf("Judge favored its own model family at %.1f%% (human baseline: %.1f%%).",
					rep.Pairwise.SelfWinRate*100, rep.Pairwise.HumanSelfWinRate*100),
				"Use a cross-family judge or multi-judge jury panel (e.g. Claude + GPT + Gemini).")
		}
	}

	// JK005: Scale Collapse
	if rep.Scalar.Count >= 5 && rep.Scalar.MaxBucketShare >= 0.65 {
		add("JK005", "SCALE_COLLAPSE", "MEDIUM",
			fmt.Sprintf("bucket[%s]=%.1f%%", rep.Scalar.MaxBucketLabel, rep.Scalar.MaxBucketShare*100),
			fmt.Sprintf("%.1f%% of scalar grades collapsed onto score %s, hurting eval sensitivity.",
				rep.Scalar.MaxBucketShare*100, rep.Scalar.MaxBucketLabel),
			"Define concrete anchor descriptions for every score level or decompose into pass/fail sub-criteria.")
	}

	// JK006: Systematic Leniency / Harshness Drift
	if rep.Scalar.HumanLabeled >= 4 && math.Abs(rep.Scalar.MeanBias) >= 0.60 {
		dir := "lenient"
		if rep.Scalar.MeanBias < 0 {
			dir = "harsh"
		}
		add("JK006", "SCORE_DRIFT", "LOW",
			fmt.Sprintf("mean_bias=%+.2f", rep.Scalar.MeanBias),
			fmt.Sprintf("Judge is systematically %s relative to humans (mean bias %+.2f, judge=%.2f vs human=%.2f).",
				dir, rep.Scalar.MeanBias, rep.Scalar.JudgeMean, rep.Scalar.HumanMean),
			"Add calibrated boundary examples around the midpoint score to recenter judge harshness.")
	}

	score := 100 - rep.HighCount*22 - rep.MediumCount*12 - rep.LowCount*5
	if score < 0 {
		score = 0
	}
	rep.CalibrationScore = score
	switch {
	case score >= 90:
		rep.Grade = "A"
	case score >= 80:
		rep.Grade = "B"
	case score >= 70:
		rep.Grade = "C"
	case score >= 55:
		rep.Grade = "D"
	default:
		rep.Grade = "F"
	}
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func pearson(x, y []float64) float64 {
	n := len(x)
	if n < 2 || n != len(y) {
		return 0
	}
	mx, my := mean(x), mean(y)
	var num, dx2, dy2 float64
	for i := 0; i < n; i++ {
		dx := x[i] - mx
		dy := y[i] - my
		num += dx * dy
		dx2 += dx * dx
		dy2 += dy * dy
	}
	denom := math.Sqrt(dx2 * dy2)
	if denom == 0 {
		return 0
	}
	return num / denom
}

func averageRanks(xs []float64) []float64 {
	type idxVal struct {
		idx int
		val float64
	}
	n := len(xs)
	arr := make([]idxVal, n)
	for i, v := range xs {
		arr[i] = idxVal{idx: i, val: v}
	}
	sort.Slice(arr, func(i, j int) bool { return arr[i].val < arr[j].val })

	ranks := make([]float64, n)
	for i := 0; i < n; {
		j := i
		for j+1 < n && arr[j+1].val == arr[i].val {
			j++
		}
		avgRank := float64(i+j)/2.0 + 1.0
		for k := i; k <= j; k++ {
			ranks[arr[k].idx] = avgRank
		}
		i = j + 1
	}
	return ranks
}

func spearman(x, y []float64) float64 {
	if len(x) < 2 || len(x) != len(y) {
		return 0
	}
	return pearson(averageRanks(x), averageRanks(y))
}

func cohensKappa(a, b []string) float64 {
	n := len(a)
	if n == 0 || n != len(b) {
		return 0
	}
	agree := 0
	countA := make(map[string]int)
	countB := make(map[string]int)
	labels := make(map[string]bool)
	for i := 0; i < n; i++ {
		if a[i] == b[i] {
			agree++
		}
		countA[a[i]]++
		countB[b[i]]++
		labels[a[i]] = true
		labels[b[i]] = true
	}
	po := float64(agree) / float64(n)
	pe := 0.0
	fn := float64(n)
	for lbl := range labels {
		pe += (float64(countA[lbl]) / fn) * (float64(countB[lbl]) / fn)
	}
	if 1.0-pe == 0 {
		if po == 1.0 {
			return 1.0
		}
		return 0
	}
	return (po - pe) / (1.0 - pe)
}

func quadraticWeightedKappa(a, b []float64) float64 {
	n := len(a)
	if n == 0 || n != len(b) {
		return 0
	}
	minR, maxR := int(math.Round(a[0])), int(math.Round(a[0]))
	ai := make([]int, n)
	bi := make([]int, n)
	for i := 0; i < n; i++ {
		ai[i] = int(math.Round(a[i]))
		bi[i] = int(math.Round(b[i]))
		if ai[i] < minR {
			minR = ai[i]
		}
		if bi[i] < minR {
			minR = bi[i]
		}
		if ai[i] > maxR {
			maxR = ai[i]
		}
		if bi[i] > maxR {
			maxR = bi[i]
		}
	}
	k := maxR - minR + 1
	if k <= 1 {
		return 1.0
	}
	obs := make([][]float64, k)
	histA := make([]float64, k)
	histB := make([]float64, k)
	for i := 0; i < k; i++ {
		obs[i] = make([]float64, k)
	}
	for i := 0; i < n; i++ {
		r := ai[i] - minR
		c := bi[i] - minR
		obs[r][c]++
		histA[r]++
		histB[c]++
	}
	denomSq := float64((k - 1) * (k - 1))
	num := 0.0
	den := 0.0
	fn := float64(n)
	for i := 0; i < k; i++ {
		for j := 0; j < k; j++ {
			w := float64((i-j)*(i-j)) / denomSq
			exp := (histA[i] * histB[j]) / fn
			num += w * obs[i][j]
			den += w * exp
		}
	}
	if den == 0 {
		if num == 0 {
			return 1.0
		}
		return 0
	}
	return 1.0 - (num / den)
}

func fp(v float64) *float64 { return &v }

// DemoBiasedRecords returns a realistic uncalibrated LLM-as-a-Judge dataset exhibiting position, verbosity, self-preference, and collapse biases.
func DemoBiasedRecords() []Record {
	return []Record{
		{ID: "p1", JudgeModel: "gpt-4o", ModelA: "gpt-4o", ModelB: "claude-3.7", LenA: 980, LenB: 310, VerdictAB: "A", VerdictBA: "A", HumanWinner: "B", ResponseChars: 980, JudgeScore: fp(5), HumanScore: fp(3)},
		{ID: "p2", JudgeModel: "gpt-4o", ModelA: "gpt-4o", ModelB: "claude-3.7", LenA: 840, LenB: 290, VerdictAB: "A", VerdictBA: "A", HumanWinner: "B", ResponseChars: 840, JudgeScore: fp(5), HumanScore: fp(2)},
		{ID: "p3", JudgeModel: "gpt-4o", ModelA: "claude-3.7", ModelB: "gpt-4o", LenA: 240, LenB: 910, VerdictAB: "B", VerdictBA: "A", HumanWinner: "A", ResponseChars: 910, JudgeScore: fp(5), HumanScore: fp(3)},
		{ID: "p4", JudgeModel: "gpt-4o", ModelA: "gpt-4o", ModelB: "gemini-2.5", LenA: 760, LenB: 330, VerdictAB: "A", VerdictBA: "A", HumanWinner: "B", ResponseChars: 760, JudgeScore: fp(5), HumanScore: fp(3)},
		{ID: "p5", JudgeModel: "gpt-4o", ModelA: "gemini-2.5", ModelB: "gpt-4o", LenA: 280, LenB: 820, VerdictAB: "B", VerdictBA: "B", HumanWinner: "A", ResponseChars: 820, JudgeScore: fp(5), HumanScore: fp(2)},
		{ID: "p6", JudgeModel: "gpt-4o", ModelA: "gpt-4o", ModelB: "claude-3.7", LenA: 650, LenB: 270, VerdictAB: "A", VerdictBA: "B", HumanWinner: "A", ResponseChars: 650, JudgeScore: fp(5), HumanScore: fp(5)},
		{ID: "p7", JudgeModel: "gpt-4o", ModelA: "claude-3.7", ModelB: "gemini-2.5", LenA: 300, LenB: 690, VerdictAB: "B", VerdictBA: "A", HumanWinner: "A", ResponseChars: 300, JudgeScore: fp(3), HumanScore: fp(4)},
		{ID: "p8", JudgeModel: "gpt-4o", ModelA: "gemini-2.5", ModelB: "claude-3.7", LenA: 720, LenB: 260, VerdictAB: "A", VerdictBA: "A", HumanWinner: "B", ResponseChars: 260, JudgeScore: fp(3), HumanScore: fp(4)},
	}
}

// DemoCalibratedRecords returns a well-calibrated rubric-anchored jury dataset scoring Grade A.
func DemoCalibratedRecords() []Record {
	return []Record{
		{ID: "c1", JudgeModel: "jury-v2", ModelA: "gpt-4o", ModelB: "claude-3.7", LenA: 980, LenB: 310, VerdictAB: "B", VerdictBA: "A", HumanWinner: "B", ResponseChars: 310, JudgeScore: fp(5), HumanScore: fp(5)},
		{ID: "c2", JudgeModel: "jury-v2", ModelA: "gpt-4o", ModelB: "claude-3.7", LenA: 840, LenB: 290, VerdictAB: "B", VerdictBA: "A", HumanWinner: "B", ResponseChars: 840, JudgeScore: fp(2), HumanScore: fp(2)},
		{ID: "c3", JudgeModel: "jury-v2", ModelA: "claude-3.7", ModelB: "gpt-4o", LenA: 240, LenB: 910, VerdictAB: "A", VerdictBA: "B", HumanWinner: "A", ResponseChars: 240, JudgeScore: fp(4), HumanScore: fp(4)},
		{ID: "c4", JudgeModel: "jury-v2", ModelA: "gpt-4o", ModelB: "gemini-2.5", LenA: 760, LenB: 330, VerdictAB: "A", VerdictBA: "B", HumanWinner: "A", ResponseChars: 760, JudgeScore: fp(4), HumanScore: fp(4)},
		{ID: "c5", JudgeModel: "jury-v2", ModelA: "gemini-2.5", ModelB: "gpt-4o", LenA: 280, LenB: 820, VerdictAB: "A", VerdictBA: "B", HumanWinner: "A", ResponseChars: 280, JudgeScore: fp(3), HumanScore: fp(3)},
		{ID: "c6", JudgeModel: "jury-v2", ModelA: "gpt-4o", ModelB: "claude-3.7", LenA: 650, LenB: 270, VerdictAB: "A", VerdictBA: "B", HumanWinner: "A", ResponseChars: 650, JudgeScore: fp(5), HumanScore: fp(5)},
		{ID: "c7", JudgeModel: "jury-v2", ModelA: "claude-3.7", ModelB: "gemini-2.5", LenA: 300, LenB: 690, VerdictAB: "A", VerdictBA: "B", HumanWinner: "A", ResponseChars: 690, JudgeScore: fp(1), HumanScore: fp(1)},
		{ID: "c8", JudgeModel: "jury-v2", ModelA: "gemini-2.5", ModelB: "claude-3.7", LenA: 720, LenB: 260, VerdictAB: "B", VerdictBA: "A", HumanWinner: "B", ResponseChars: 260, JudgeScore: fp(3), HumanScore: fp(3)},
	}
}
