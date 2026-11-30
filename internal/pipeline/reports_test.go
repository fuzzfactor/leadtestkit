package pipeline

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"leadtestkit/internal/config"
	"leadtestkit/internal/gh"
	"leadtestkit/internal/state"
)

func numbered(prefix string, n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "%s %d\n", prefix, i)
	}
	return b.String()
}

func TestCapLog(t *testing.T) {
	text := "lorem\nipsum\ndolor\nsit\n"
	for _, tc := range []struct {
		maxLines, maxChars int
		want               string
	}{
		{4, 0, "lorem\nipsum\ndolor\nsit"},
		{9, 0, "lorem\nipsum\ndolor\nsit"},
		{2, 0, "lorem\nipsum\n... 2 more lines, see the workflow run."},
		{9, 12, "lorem\nipsum\n... 2 more lines, see the workflow run."},
		{9, 11, "lorem\n... 3 more lines, see the workflow run."},
		{9, 3, "... 4 more lines, see the workflow run."},
	} {
		if got := capLog(text, tc.maxLines, tc.maxChars); got != tc.want {
			t.Errorf("capLog(%d, %d) = %q, want %q", tc.maxLines, tc.maxChars, got, tc.want)
		}
	}
}

// setLogParser makes parse the parser of the logs of workflow.
func setLogParser(t *testing.T, e *env, workflow string,
	parse func(string) []failedTest) {
	logParsers["lorem-format"] = parse
	t.Cleanup(func() { delete(logParsers, "lorem-format") })
	e.cfg.Report.WorkflowLogsFormat = map[string]string{workflow: "lorem-format"}
}

func TestLogParsers(t *testing.T) {
	for _, f := range config.LogFormats {
		if logParsers[f] == nil {
			t.Errorf("no parser for log format %q", f)
		}
	}
	for f := range logParsers {
		if !slices.Contains(config.LogFormats, f) {
			t.Errorf("log format %q is missing from config.LogFormats", f)
		}
	}
}

func TestFailureLogsLimits(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, "")
	e.cfg.Report.MaxTestLines = 3
	e.cfg.Report.MaxTests = 2
	e.cfg.Report.MaxListedTests = 2
	e.cfg.Report.LogLines = 4
	e.gh.jobs[77] = []gh.Job{
		{ID: 100, Name: "tests", Conclusion: "failure"},
		{ID: 101, Name: "build", Conclusion: "failure"},
	}
	run := &state.Run{ID: 77, Workflow: "lorem tests"}
	e.gh.logs[100] = "TESTS\n"
	e.gh.logs[101] = numbered("2026-03-10T12:00:00.1234567Z build", 10)
	setLogParser(t, e, "Lorem Tests", func(log string) []failedTest {
		if log != "TESTS\n" {
			return nil
		}
		return []failedTest{
			{Name: "lorem", Log: numbered("lorem", 5)},
			{Name: "ipsum", Log: numbered("ipsum", 2)},
			{Name: "dolor", Log: numbered("dolor", 2)},
		}
	})
	got, err := e.p.failureLogs(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	want := `Failed jobs:
  tests: failure
  build: failure

Failed tests in "tests":
  lorem
  ipsum
  ... 1 more failed test, see the workflow run.

lorem
lorem 1
lorem 2
lorem 3
... 2 more lines, see the workflow run.
ipsum
ipsum 1
ipsum 2
... 1 more failed test, see the workflow run.

Last 4 log lines of "build":
build 7
build 8
build 9
build 10
`
	if got != want {
		t.Errorf("failureLogs =\n%s\nwant\n%s", got, want)
	}

	e.cfg.Report.MaxLines = 12
	got, err = e.p.failureLogs(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	want = `Failed jobs:
  tests: failure
  build: failure

Failed tests in "tests":
  lorem
  ipsum
  ... 1 more failed test, see the workflow run.

lorem
lorem 1
lorem 2
... 6 more lines, see the workflow run.

The logs of 1 more failed job are not included.
`
	if got != want {
		t.Errorf("failureLogs with max_lines 12 =\n%s\nwant\n%s", got, want)
	}

	e.cfg.Report.MaxLines = 300
	e.cfg.Report.MaxLogJobs = 1
	got, err = e.p.failureLogs(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	want = `Failed jobs:
  tests: failure
  build: failure

Failed tests in "tests":
  lorem
  ipsum
  ... 1 more failed test, see the workflow run.

lorem
lorem 1
lorem 2
lorem 3
... 2 more lines, see the workflow run.
ipsum
ipsum 1
ipsum 2
... 1 more failed test, see the workflow run.

The logs of 1 more failed job are not included.
`
	if got != want {
		t.Errorf("failureLogs with max_log_jobs 1 =\n%s\nwant\n%s", got, want)
	}

	e.cfg.Report.MaxLogJobs = 5
	run.Workflow = "ipsum"
	got, err = e.p.failureLogs(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	want = `Failed jobs:
  tests: failure
  build: failure

Last 4 log lines of "tests":
TESTS

Last 4 log lines of "build":
build 7
build 8
build 9
build 10
`
	if got != want {
		t.Errorf("failureLogs of a workflow without a format =\n%s\nwant\n%s", got, want)
	}
}
