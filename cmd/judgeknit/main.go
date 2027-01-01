package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/judgeknit/internal/judge"
)

const version = "0.1.1"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "audit":
		return runAudit(args[1:], stdout, stderr)
	case "demo":
		return runDemo(args[1:], stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "judgeknit v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "judgeknit: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `judgeknit — Zero-dep LLM-as-a-Judge bias & calibration auditor

Usage:
  judgeknit audit <judgments.jsonl> [--format table|json|markdown|html] [--out file] [--fail-on high|medium|low|none]
  judgeknit demo [--html report.html]
  judgeknit version
`)
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) ([]string, []string) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func runAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "table", "output format: table, json, markdown, or html")
	outPath := fs.String("out", "", "optional file path to write report")
	failOn := fs.String("fail-on", "high", "exit non-zero threshold: high, medium, low, or none")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--format": true, "-format": true,
		"--out": true, "-out": true,
		"--fail-on": true, "-fail-on": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(posArgs) == 0 {
		fmt.Fprintln(stderr, "judgeknit audit: missing path to judgments.jsonl")
		return 2
	}

	recs, err := judge.LoadJSONL(posArgs[0])
	if err != nil {
		fmt.Fprintf(stderr, "judgeknit audit: %v\n", err)
		return 2
	}
	rep := judge.Analyze(posArgs[0], recs)

	var rendered string
	switch strings.ToLower(*format) {
	case "table":
		rendered = judge.FormatTable(rep)
	case "markdown", "md":
		rendered = judge.FormatMarkdown(rep)
	case "html":
		rendered = judge.FormatHTML(rep)
	case "json":
		b, err := judge.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "judgeknit audit: marshal json: %v\n", err)
			return 2
		}
		rendered = string(b) + "\n"
	default:
		fmt.Fprintf(stderr, "judgeknit audit: unsupported format %q\n", *format)
		return 2
	}

	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(rendered), 0o644); err != nil {
			fmt.Fprintf(stderr, "judgeknit audit: write %s: %v\n", *outPath, err)
			return 2
		}
		fmt.Fprintf(stdout, "Wrote %s report (%d/100 Grade %s) -> %s\n", *format, rep.CalibrationScore, rep.Grade, *outPath)
	} else {
		fmt.Fprint(stdout, rendered)
	}

	switch strings.ToLower(*failOn) {
	case "none":
		return 0
	case "high":
		if rep.HighCount > 0 {
			return 1
		}
	case "medium":
		if rep.HighCount > 0 || rep.MediumCount > 0 {
			return 1
		}
	case "low":
		if len(rep.Findings) > 0 {
			return 1
		}
	default:
		fmt.Fprintf(stderr, "judgeknit audit: unsupported --fail-on %q\n", *failOn)
		return 2
	}
	return 0
}

func runDemo(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	htmlPath := fs.String("html", "", "optional path to save zero-CDN SVG calibration HTML report")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	biased := judge.Analyze("demo/uncalibrated-gpt4o-judge.jsonl", judge.DemoBiasedRecords())
	fmt.Fprintln(stdout, "=== 1) Auditing Uncalibrated Single-Prompt LLM Judge ===")
	fmt.Fprintln(stdout, judge.FormatTable(biased))

	calibrated := judge.Analyze("demo/calibrated-jury-v2.jsonl", judge.DemoCalibratedRecords())
	fmt.Fprintln(stdout, "=== 2) Auditing Calibrated Swapped Rubric Jury ===")
	fmt.Fprint(stdout, judge.FormatTable(calibrated))

	if *htmlPath != "" {
		if err := os.WriteFile(*htmlPath, []byte(judge.FormatHTML(biased)), 0o644); err != nil {
			fmt.Fprintf(stderr, "judgeknit demo: write html: %v\n", err)
			return 2
		}
		fmt.Fprintf(stdout, "\nSaved zero-CDN SVG dashboard -> %s\n", *htmlPath)
	}
	return 0
}
