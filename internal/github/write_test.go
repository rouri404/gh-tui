package github

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/rouri404/gh-tui/internal/domain"
)

func TestWriteIsPinnedToTheCommitOnScreen(t *testing.T) {
	item := domain.QueueItem{Kind: domain.PullRequest, Repository: "o/r", Number: 7,
		URL: "https://github.com/o/r/pull/7", HeadSHA: "abc", MergeMethod: "SQUASH"}
	var got []string
	run := func(_ context.Context, args ...string) ([]byte, error) { got = args; return nil, nil }

	if err := Write(run, domain.Approve, item, ""); err != nil {
		t.Fatal(err)
	}
	if want := "api --method POST repos/o/r/pulls/7/reviews -f event=APPROVE -f commit_id=abc"; strings.Join(got, " ") != want {
		t.Errorf("approve = %q", got)
	}
	if err := Write(run, domain.Merge, item, ""); err != nil {
		t.Fatal(err)
	}
	if want := []string{"pr", "merge", item.URL, "--squash", "--match-head-commit", "abc"}; !slices.Equal(got, want) {
		t.Errorf("merge = %q", got)
	}

	got = nil
	noSHA, otherURL, issue := item, item, item
	noSHA.HeadSHA, otherURL.URL, issue.Kind = "", "https://github.com/o/other/pull/7", domain.Issue
	for _, bad := range []domain.QueueItem{noSHA, otherURL, issue} {
		if err := Write(run, domain.Merge, bad, ""); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if got != nil {
		t.Errorf("gh ran for a rejected item: %q", got)
	}
}

func TestCommentSendsPlainText(t *testing.T) {
	item := domain.QueueItem{Kind: domain.Issue, Repository: "o/r", Number: 6, URL: "https://github.com/o/r/issues/6"}
	var got []string
	run := func(_ context.Context, args ...string) ([]byte, error) { got = args; return nil, nil }
	if err := Write(run, domain.Comment, item, "@/etc/passwd"); err != nil {
		t.Fatal(err)
	}
	want := []string{"api", "--method", "POST", "repos/o/r/issues/6/comments", "-f", "body=@/etc/passwd"}
	if !slices.Equal(got, want) {
		t.Errorf("comment = %q", got)
	}
	got = nil
	if err := Write(run, domain.Comment, item, "   "); err == nil || got != nil {
		t.Error("an empty comment must not be sent")
	}
}
