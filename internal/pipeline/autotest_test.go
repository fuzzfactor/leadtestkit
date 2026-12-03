package pipeline

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"leadtestkit/internal/gh"
	"leadtestkit/internal/state"
)

// autotestLog is trimmed from the log of an OVN "Build and Test" job.
var autotestLog = strings.ReplaceAll(`T 977: lr_in_admission guard -- parallelization=yes FAILED (ovn-northd.at:22477)
T + cat tests/testsuite.log
T ## ------------- ##
T ## Test results. ##
T ## ------------- ##
T 
T ERROR: 823 tests were run,
T 2 failed unexpectedly.
T ## ------------------------ ##
T ## Summary of the failures. ##
T ## ------------------------ ##
T Failed tests:
T ovn 26.09.90 test suite test groups:
T 
T  NUM: FILE-NAME:LINE     TEST-GROUP-NAME
T       KEYWORDS
T 
T  977: ovn-northd.at:22477 lr_in_admission guard -- parallelization=yes
T 1168: ovn-controller.at:732 features -- parallelization=yes
T       features
T 
T Skipped tests:
T ovn 26.09.90 test suite test groups:
T 
T  NUM: FILE-NAME:LINE     TEST-GROUP-NAME
T       KEYWORDS
T 
T  610: ovn.at:42444       gratuitous arp max timeout
T       slowtest unstable
T 
T ## ---------------------- ##
T ## Detailed failed tests. ##
T ## ---------------------- ##
T 
T #                             -*- compilation -*-
T 977. ovn-northd.at:22477: testing lr_in_admission guard -- parallelization=yes ...
T ovn-nbctl lr-add lr1
T ./ovn-northd.at:22477: grep lr_in_admission lr1_lflows
T --- -
T +++ /workspace/ovn-tmp/tests/testsuite.dir/at-groups/977/stdout
T -  table=??(lr_in_admission    ), priority=55
T  
T 977. ovn-northd.at:22477: 977. lr_in_admission guard -- parallelization=yes (ovn-northd.at:22477): FAILED (ovn-northd.at:22477)
T 
T ## ------------- ##
T ## ../config.log ##
T ## ------------- ##
T + timeout -k 5m -v 2h make check 'TESTSUITEFLAGS=-j4 -k unstable' RECHECK=yes
T ## ------------------------ ##
T ## Summary of the failures. ##
T ## ------------------------ ##
T Failed tests:
T ovn 26.09.90 test suite test groups:
T 
T  NUM: FILE-NAME:LINE     TEST-GROUP-NAME
T       KEYWORDS
T 
T  977: ovn-northd.at:22477 lr_in_admission guard -- parallelization=yes
T 
T Unexpected passes:
T ovn 26.09.90 test suite test groups:
T 
T  NUM: FILE-NAME:LINE     TEST-GROUP-NAME
T       KEYWORDS
T 
T  722: ovn-performance.at:227 ovn-controller incremental processing
T       unstable
T 
T ## ---------------------- ##
T ## Detailed failed tests. ##
T ## ---------------------- ##
T 
T #                             -*- compilation -*-
T 722. ovn-performance.at:227: testing ovn-controller incremental processing ...
T 722. ovn-performance.at:227: 722. ovn-controller incremental processing (ovn-performance.at:227): UNEXPECTED PASS
`, "T ", "2026-11-25T14:00:01.8555287Z ")

func TestAutotestTests(t *testing.T) {
	want := []failedTest{
		{
			Name: "977: lr_in_admission guard -- parallelization=yes (ovn-northd.at:22477)",
			Log: `977. ovn-northd.at:22477: testing lr_in_admission guard -- parallelization=yes ...
ovn-nbctl lr-add lr1
./ovn-northd.at:22477: grep lr_in_admission lr1_lflows
--- -
+++ /workspace/ovn-tmp/tests/testsuite.dir/at-groups/977/stdout
-  table=??(lr_in_admission    ), priority=55
 
977. ovn-northd.at:22477: 977. lr_in_admission guard -- parallelization=yes (ovn-northd.at:22477): FAILED (ovn-northd.at:22477)`,
			Tail: true,
		},
		{
			Name: "1168: features -- parallelization=yes (ovn-controller.at:732)",
			Tail: true,
		},
		{
			Name: "722: ovn-controller incremental processing (ovn-performance.at:227)",
			Log: `722. ovn-performance.at:227: testing ovn-controller incremental processing ...
722. ovn-performance.at:227: 722. ovn-controller incremental processing (ovn-performance.at:227): UNEXPECTED PASS`,
			Tail: true,
		},
	}
	for _, log := range []string{autotestLog, strings.ReplaceAll(autotestLog, "\n", "\r\n")} {
		if got := autotestTests(log); !reflect.DeepEqual(got, want) {
			t.Errorf("autotestTests =\n%#v\nwant\n%#v", got, want)
		}
	}

	all := strings.Index(autotestLog, "## Summary")
	for _, log := range []string{"", autotestLog[:all]} {
		if got := autotestTests(log); got != nil {
			t.Errorf("autotestTests(%q) = %#v, want none", log, got)
		}
	}
}

func TestCapLogEnd(t *testing.T) {
	text := "lorem\nipsum\ndolor\nsit\n"
	for _, tc := range []struct {
		maxLines int
		want     string
	}{
		{4, "lorem\nipsum\ndolor\nsit"},
		{9, "lorem\nipsum\ndolor\nsit"},
		{2, "... 2 earlier lines, see the workflow run.\ndolor\nsit"},
		{1, "... 3 earlier lines, see the workflow run.\nsit"},
	} {
		if got := capLogEnd(text, tc.maxLines); got != tc.want {
			t.Errorf("capLogEnd(%d) = %q, want %q", tc.maxLines, got, tc.want)
		}
	}
}

func TestFailureLogsAutotest(t *testing.T) {
	e := newEnv(t, "")
	e.cfg.Report.WorkflowLogsFormat = map[string]string{"Build and Test": "autotest"}
	e.cfg.Report.MaxTestLines = 3
	e.cfg.Report.MaxTests = 1
	e.gh.jobs[77] = []gh.Job{{ID: 100, Name: "linux", Conclusion: "failure"}}
	e.gh.logs[100] = autotestLog +
		"2026-11-25T14:01:39.0962814Z ##[error]Process completed with exit code 1.\n"
	got, err := e.p.failureLogs(context.Background(),
		&state.Run{ID: 77, Workflow: "build and test"})
	if err != nil {
		t.Fatal(err)
	}
	want := `Failed jobs:
  linux: failure

Failed tests in "linux":
  977: lr_in_admission guard -- parallelization=yes (ovn-northd.at:22477)
  1168: features -- parallelization=yes (ovn-controller.at:732)
  722: ovn-controller incremental processing (ovn-performance.at:227)

977: lr_in_admission guard -- parallelization=yes (ovn-northd.at:22477)
... 5 earlier lines, see the workflow run.
-  table=??(lr_in_admission    ), priority=55
 
977. ovn-northd.at:22477: 977. lr_in_admission guard -- parallelization=yes (ovn-northd.at:22477): FAILED (ovn-northd.at:22477)
... 1 more failed test, see the workflow run.
`
	if got != want {
		t.Errorf("failureLogs =\n%s\nwant\n%s", got, want)
	}
}
