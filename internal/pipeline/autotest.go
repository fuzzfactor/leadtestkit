package pipeline

import (
	"regexp"
	"strings"
)

const autotestSummary = "## Summary of the failures. ##"

// autotestEntryRe matches a test in the lists of a summary:
//
//	977: ovn-northd.at:22477 lr_in_admission cr-port guard ...
var autotestEntryRe = regexp.MustCompile(`^\s*(\d+): (\S+)\s+(.*\S)\s*$`)

// autotestTests finds the failed tests in the testsuite.log files of
// Autotest test suites, as printed in a job log when the tests fail.
// A job can run several test suites, so it reads every testsuite.log.
// The log of each test is its part of "Detailed failed tests", which
// ends with the check that failed.
func autotestTests(log string) []failedTest {
	var tests []failedTest
	seen := map[string]bool{}
	for i := 0; ; {
		k := strings.Index(log[i:], autotestSummary)
		if k < 0 {
			return tests
		}
		i = lineEnd(log, i+k)
		end := len(log)
		if k := strings.Index(log[i:], autotestSummary); k >= 0 {
			end = i + k
		}
		for _, t := range autotestFailures(log[i:end]) {
			if !seen[t.Name] {
				seen[t.Name] = true
				tests = append(tests, t)
			}
		}
	}
}

// autotestFailures reads the failed tests and unexpected passes in log,
// which starts after the heading of a summary of the failures:
//
//	Failed tests:
//	ovn 26.09.90 test suite test groups:
//
//	 NUM: FILE-NAME:LINE     TEST-GROUP-NAME
//	      KEYWORDS
//
//	 977: ovn-northd.at:22477 lr_in_admission cr-port guard ...
//	1168: ovn-controller.at:732 features -- parallelization=yes
//	      features
//
//	Skipped tests:
//	...
//
//	## ---------------------- ##
//	## Detailed failed tests. ##
//	## ---------------------- ##
func autotestFailures(log string) []failedTest {
	var tests []failedTest
	var starts, stops []string
	listing := false
	i := 0
	for i < len(log) {
		end := lineEnd(log, i)
		line := cleanLines(log[i:end])
		i = end
		if strings.HasPrefix(line, "## ") && !strings.HasPrefix(line, "## -") {
			break
		}
		switch line {
		case "Failed tests:", "Unexpected passes:":
			listing = true
			continue
		case "Skipped tests:":
			listing = false
			continue
		}
		if m := autotestEntryRe.FindStringSubmatch(line); listing && m != nil {
			tests = append(tests, failedTest{
				Name: m[1] + ": " + m[3] + " (" + m[2] + ")",
				Tail: true,
			})
			starts = append(starts, m[1]+". "+m[2]+": testing ")
			stops = append(stops, m[1]+". "+m[2]+": "+m[1]+". ")
		}
	}
	// A test's details run from its "testing" line to its result line:
	//
	//	977. ovn-northd.at:22477: testing lr_in_admission ...
	//	...
	//	977. ovn-northd.at:22477: 977. lr_in_admission ... FAILED (...)
	details := log[i:]
	for k := range tests {
		start := strings.Index(details, starts[k])
		if start < 0 {
			continue
		}
		stop := strings.Index(details[start:], stops[k])
		if stop < 0 {
			continue
		}
		tests[k].Log = cleanLines(details[lineStart(details, start):lineEnd(details, start+stop)])
	}
	return tests
}
