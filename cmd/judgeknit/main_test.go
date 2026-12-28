package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhaizhoux/judgeknit/internal/judge"
)

func writeJSONL(t *testing.T, path string, recs []judge.Record) {
	t.Helper()
	var buf bytes.Buffer
	for _, r := range recs {
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCLIDemoVersionHelp(t *testing.T) {
	dir := t.TempDir()
	htmlOut := filepath.Join(dir, "dash.html")

	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "judgeknit v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "judgeknit audit") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo", "--html", htmlOut}, &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"JK001", "JK002", "JK003", "100/100 (Grade A)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}
	b, err := os.ReadFile(htmlOut)
	if err != nil || !strings.Contains(string(b), "<svg") {
		t.Errorf("expected SVG html dashboard, err=%v", err)
	}
}

func TestCLIAuditFormatsAndExitCodes(t *testing.T) {
	dir := t.TempDir()
	badFile := filepath.Join(dir, "biased.jsonl")
	goodFile := filepath.Join(dir, "good.jsonl")
	writeJSONL(t, badFile, judge.DemoBiasedRecords())
	writeJSONL(t, goodFile, judge.DemoCalibratedRecords())

	var out, errBuf bytes.Buffer
	// Positional arg before flags
	if code := run([]string{"audit", badFile, "--format", "json", "--fail-on", "high"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on biased high findings, got %d", code)
	}
	if !strings.Contains(out.String(), `"POSITION_BIAS"`) {
		t.Errorf("expected POSITION_BIAS in json:\n%s", out.String())
	}

	out.Reset()
	if code := run([]string{"audit", badFile, "--format", "markdown", "--fail-on", "none"}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 with --fail-on none, got %d", code)
	}

	htmlPath := filepath.Join(dir, "report.html")
	out.Reset()
	if code := run([]string{"audit", goodFile, "--format", "html", "--out", htmlPath, "--fail-on", "low"}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 on calibrated dataset, got %d err=%q", code, errBuf.String())
	}
	if b, err := os.ReadFile(htmlPath); err != nil || !strings.Contains(string(b), "100/100") {
		t.Errorf("expected calibrated HTML report, err=%v", err)
	}

	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on empty args, got %d", code)
	}
	if code := run([]string{"audit"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing file, got %d", code)
	}
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown subcommand, got %d", code)
	}
}
