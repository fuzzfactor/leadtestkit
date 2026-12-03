package pipeline

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"leadtestkit/internal/gh"
	"leadtestkit/internal/state"
)

// ginkgoLog is trimmed from the log of an ovn-kubernetes e2e job, with
// a second failed spec added.
var ginkgoLog = strings.ReplaceAll(strings.ReplaceAll(`T Running Suite: E2e Suite
T ^[[0mNetwork Segmentation ^[[38;5;243mUDN Pod ^[[38;5;9m^[[1m[It] should react to annotations changes^[[0m ^[[38;5;204m[Feature:NetworkSegmentation]^[[0m
T ^[[38;5;243m/src/test/e2e/network_segmentation.go:2277^[[0m
T   ^[[1mSTEP:^[[0m Creating a kubernetes client ^[[38;5;243m@ 11/30/26 09:42:30.961^[[0m
T   ^[[38;5;9m[FAILED]^[[0m in [It] - /src/test/e2e/network_segmentation.go:2388 ^[[38;5;243m@ 11/30/26 09:43:40.249^[[0m
T ^[[38;5;9m• [FAILED] [70.239 seconds]^[[0m
T ^[[0mNetwork Segmentation ^[[38;5;243mUDN Pod ^[[38;5;9m^[[1m[It] should react to annotations changes^[[0m ^[[38;5;204m[Feature:NetworkSegmentation]^[[0m
T ^[[38;5;243m/src/test/e2e/network_segmentation.go:2277^[[0m
T 
T   ^[[38;5;9m[FAILED] Timed out after 5.000s.
T   Expected
T       <bool>: false
T   to be true^[[0m
T   ^[[38;5;9mIn ^[[1m[It]^[[0m^[[38;5;9m at: ^[[1m/src/test/e2e/network_segmentation.go:2388^[[0m ^[[38;5;243m@ 11/30/26 09:43:40.249^[[0m
T 
T ^[[38;5;243m------------------------------^[[0m
T ^[[38;5;10m•^[[0m
T 
T ^[[38;5;9m^[[1mSummarizing 2 Failures:^[[0m
T   ^[[38;5;9m[FAIL]^[[0m ^[[0mNetwork Segmentation ^[[38;5;243mUDN Pod ^[[38;5;9m^[[1m[It] should react to annotations changes^[[0m ^[[38;5;204m[Feature:NetworkSegmentation]^[[0m
T   ^[[38;5;243m/src/test/e2e/network_segmentation.go:2388^[[0m
T   ^[[38;5;208m[TIMEDOUT]^[[0m ^[[0mLoad Balancer ^[[38;5;208m^[[1m[It] should work^[[0m
T   ^[[38;5;243m/src/test/e2e/service.go:42^[[0m
T 
T ^[[38;5;9m^[[1mRan 166 of 1120 Specs in 4377.014 seconds^[[0m
T ^[[38;5;9m^[[1mFAIL!^[[0m -- ^[[38;5;10m^[[1m164 Passed^[[0m | ^[[38;5;9m^[[1m2 Failed^[[0m
`, "T ", "2026-11-30T10:18:37.2717875Z "), "^[", "\x1b")

func TestFailureLogsGinkgo(t *testing.T) {
	e := newEnv(t, "")
	e.cfg.Report.WorkflowLogsFormat = map[string]string{"ovn-kubernetes": "ginkgo"}
	e.cfg.Report.MaxTestLines = 4
	e.gh.jobs[77] = []gh.Job{{ID: 100, Name: "e2e", Conclusion: "failure"}}
	e.gh.logs[100] = ginkgoLog +
		"2026-11-30T10:18:37.2717875Z ##[error]Process completed with exit code 2.\n"
	got, err := e.p.failureLogs(context.Background(),
		&state.Run{ID: 77, Workflow: "ovn-kubernetes"})
	if err != nil {
		t.Fatal(err)
	}
	want := `Failed jobs:
  e2e: failure

Failed tests in "e2e":
  Network Segmentation UDN Pod [It] should react to annotations changes [Feature:NetworkSegmentation]
  Load Balancer [It] should work

Network Segmentation UDN Pod [It] should react to annotations changes [Feature:NetworkSegmentation]
/src/test/e2e/network_segmentation.go:2277

  [FAILED] Timed out after 5.000s.
  Expected
... 3 more lines, see the workflow run.
Load Balancer [It] should work
/src/test/e2e/service.go:42
`
	if got != want {
		t.Errorf("failureLogs =\n%s\nwant\n%s", got, want)
	}
}

func TestGinkgoTests(t *testing.T) {
	want := []failedTest{
		{
			Name: "Network Segmentation UDN Pod [It] should react to annotations changes [Feature:NetworkSegmentation]",
			Log: `/src/test/e2e/network_segmentation.go:2277

  [FAILED] Timed out after 5.000s.
  Expected
      <bool>: false
  to be true
  In [It] at: /src/test/e2e/network_segmentation.go:2388 @ 11/30/26 09:43:40.249`,
		},
		{
			Name: "Load Balancer [It] should work",
			Log:  "/src/test/e2e/service.go:42",
		},
	}
	for _, log := range []string{ginkgoLog, strings.ReplaceAll(ginkgoLog, "\n", "\r\n")} {
		if got := ginkgoTests(log); !reflect.DeepEqual(got, want) {
			t.Errorf("ginkgoTests =\n%#v\nwant\n%#v", got, want)
		}
	}

	plain := ansiRe.ReplaceAllString(ginkgoLog, "")
	if got := ginkgoTests(plain); !reflect.DeepEqual(got, want) {
		t.Errorf("ginkgoTests without colors =\n%#v\nwant\n%#v", got, want)
	}

	if got := ginkgoTests(ginkgoLog + ginkgoLog); len(got) != 4 {
		t.Errorf("ginkgoTests of two suites found %d failed specs, want 4", len(got))
	}

	for _, log := range []string{
		"",
		"Summarizing the results\n  [FAIL] lorem\n",
		strings.ReplaceAll(ginkgoLog, "Summarizing", "Summary of"),
	} {
		if got := ginkgoTests(log); got != nil {
			t.Errorf("ginkgoTests(%q) = %#v, want none", log, got)
		}
	}
}
