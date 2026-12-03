package pipeline

import (
	"regexp"
	"strings"
)

var (
	ginkgoSummaryRe = regexp.MustCompile(`^Summarizing \d+ Failures?:$`)
	ansiPrefixRe    = regexp.MustCompile(`^(\x1b\[[0-9;]*m)+`)
)

// ginkgoStates start the lines of the failed specs in a Ginkgo summary.
var ginkgoStates = []string{"[FAIL]", "[PANICKED!]", "[TIMEDOUT]", "[ABORTED]", "[INTERRUPTED]"}

// ginkgoTests finds the failed specs in the summaries that Ginkgo prints
// at the end of a test suite:
//
//	Summarizing 1 Failure:
//	  [FAIL] Network Segmentation UDN Pod [It] should react to ...
//	  /home/runner/.../test/e2e/network_segmentation.go:2388
//
// The log of each spec is the report that Ginkgo printed when it
// failed, with its error.
func ginkgoTests(log string) []failedTest {
	var tests []failedTest
	for i := 0; ; {
		k := strings.Index(log[i:], "Summarizing ")
		if k < 0 {
			return tests
		}
		at := lineStart(log, i+k)
		i = lineEnd(log, i+k)
		if ginkgoSummaryRe.MatchString(strings.TrimSpace(cleanLines(log[at:i]))) {
			tests = append(tests, ginkgoSummary(log, at, i)...)
		}
	}
}

// ginkgoSummary reads the failed specs of the summary at log[at:], whose
// lines start at log[i:].
func ginkgoSummary(log string, at, i int) []failedTest {
	var tests []failedTest
	for i < len(log) {
		end := lineEnd(log, i)
		line := strings.TrimSpace(cleanLines(log[i:end]))
		if line == "" {
			break
		}
		for _, s := range ginkgoStates {
			if !strings.HasPrefix(line, s+" ") {
				continue
			}
			t := failedTest{Name: strings.TrimPrefix(line, s+" ")}
			// The name as in the log, with its color codes.
			raw := strings.TrimRight(log[i:end], "\r\n")
			raw = raw[strings.Index(raw, s)+len(s):]
			raw = strings.TrimPrefix(ansiPrefixRe.ReplaceAllString(raw, ""), " ")
			t.Log = ginkgoReport(log[:at], raw, t.Name)
			if t.Log == "" && end < len(log) {
				t.Log = strings.TrimSpace(cleanLines(log[end:lineEnd(log, end)]))
			}
			tests = append(tests, t)
			break
		}
		i = end
	}
	return tests
}

// ginkgoReport finds in log the report that Ginkgo printed when the spec
// failed, which starts with its state and name, as raw in the summary:
//
//   - [FAILED] [70.239 seconds]
//     Network Segmentation UDN Pod [It] should react to ...
//     /home/runner/.../test/e2e/network_segmentation.go:2277
//
//     [FAILED] Timed out after 5.000s.
//     ...
//     ------------------------------
//
// It returns the report after the name, or "" if there is none.
func ginkgoReport(log, raw, name string) string {
	if raw == "" {
		return ""
	}
	for end := len(log); ; {
		k := strings.LastIndex(log[:end], raw)
		if k < 0 {
			return ""
		}
		end = k
		start, next := lineStart(log, k), lineEnd(log, k)
		if strings.TrimSpace(cleanLines(log[start:next])) != name || start == 0 {
			continue
		}
		prev := strings.TrimSpace(cleanLines(log[lineStart(log, start-1):start]))
		if !strings.HasPrefix(prev, "• [") {
			continue
		}
		stop := strings.Index(log[next:], "------------------------------")
		if stop < 0 {
			stop = len(log) - next
		}
		return strings.TrimRight(cleanLines(log[next:lineStart(log, next+stop)]), "\n")
	}
}
