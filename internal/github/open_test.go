package github

import (
	"slices"
	"testing"

	"github.com/rouri404/gh-tui/internal/domain"
)

func TestOpenCommandOnlyViewsGitHubAddresses(t *testing.T) {
	url := "https://github.com/o/r/issues/6"
	command, err := OpenCommand(domain.QueueItem{Kind: domain.Issue, URL: url})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"gh", "issue", "view", url, "--web"}; !slices.Equal(command.Args, want) {
		t.Errorf("args = %q, want %q", command.Args, want)
	}
	for _, bad := range []string{"", "--help", "file:///etc/passwd", "https://github.com.example.org/o/r/pull/1"} {
		if _, err := OpenCommand(domain.QueueItem{Kind: domain.PullRequest, URL: bad}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
