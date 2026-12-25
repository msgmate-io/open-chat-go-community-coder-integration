package coder

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestLinkedIssueNumbers(t *testing.T) {
	body := strings.Join([]string{
		"## Summary",
		"",
		"This PR fixes the flush ordering. It mentions ci#1 in prose but that is not a closing link.",
		"",
		"Closes msgmate-io/open-chat-go-ci#794",
		"Fixes ci#794",
		"Resolves: open-chat-go-ci#795",
		"closes MSGMATE-IO/OPEN-CHAT-GO-CI#796",
		"Closes ci#0",
		// Trailing horizontal whitespace is tolerated: the PR CI grep and this
		// parser must agree, and a body assembled from a template can easily
		// carry a stray space or tab.
		"Closes ci#797   ",
		"\tFixes ci#798\t",
	}, "\n")

	got := LinkedIssueNumbers(body)
	want := []int{794, 795, 796, 797, 798}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LinkedIssueNumbers() = %v, want %v", got, want)
	}
}

func TestLinkedIssueNumbersRequiresStandaloneLine(t *testing.T) {
	for _, body := range []string{
		"This closes ci#123.",
		"- Closes ci#123",
		"Closes #123",
		"Closes msgmate-io/open-chat-go#123",
		// Prose that merely starts with a closing keyword must not become a
		// closing link. The PR CI grep used to accept these (its pattern was
		// not anchored at the end of the line) while this parser rejected them,
		// so the gate and the post-merge auto-closer disagreed: e.g. merged PRs
		// #943 ("Closes msgmate-io/open-chat-go-ci#739.") and #836
		// ("Closes ci#740 (after a green re-run ...)") drifted this way.
		"Closes ci#824 and also ci#999",
		"Closes msgmate-io/open-chat-go-ci#739.",
		"Closes ci#740 (after a green re-run confirms the provider cause).",
		"Fix ci#824: crash on empty config",
		"",
	} {
		if got := LinkedIssueNumbers(body); len(got) != 0 {
			t.Errorf("LinkedIssueNumbers(%q) = %v, want none", body, got)
		}
	}
}

// ci#824/ci#1034: the closing-line rules used to be inlined in the host
// workflow (`.github/workflows/...`), so this file pinned both copies. That gate
// moved into `msgmate-io/open-chat-go-ci`
// (`development/ci/scripts/ci-flows/linked_ci_issues.sh`) and is pinned there by
// `scripts/ci-flows/tests/test_merge_gate_verdict.sh`; the public tree no longer
// carries a workflow copy to compare against. The Go parser itself stays pinned
// by TestLinkedIssueNumbers* below.

// The workflow extracts the number with `sed -E 's/.*#([0-9]+).*/\1/'` after the
// grep, so a match must end at the number for the two stages to agree.
func TestWorkflowLinkedIssueSedExtractsNumber(t *testing.T) {
	line := "Closes msgmate-io/open-chat-go-ci#813"
	match := regexp.MustCompile(`(?i)^[ \t]*(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?):?[ \t]+(?:msgmate-io/open-chat-go-ci#|open-chat-go-ci#|ci#)([0-9]+)[ \t]*$`).FindStringSubmatch(line)
	if match == nil {
		t.Fatalf("pattern did not match %q", line)
	}
	trimmed := regexp.MustCompile(`.*#([0-9]+).*`).ReplaceAllString(match[0], "$1")
	if trimmed != "813" {
		t.Fatalf("sed-equivalent extraction = %q, want %q", trimmed, "813")
	}
}

func TestLinkedIssueLine(t *testing.T) {
	if got, want := LinkedIssueLine(813), "Closes msgmate-io/open-chat-go-ci#813"; got != want {
		t.Fatalf("LinkedIssueLine() = %q, want %q", got, want)
	}
}

func TestMergeLinkedIssues(t *testing.T) {
	got := mergeLinkedIssues(
		[]int{2, 1},
		[]PullRequest{{LinkedIssues: []int{3, 1}}, {LinkedIssues: []int{2}}},
	)
	want := []int{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mergeLinkedIssues() = %v, want %v", got, want)
	}
}

