package github

import (
	"errors"
	"os/exec"
	"strings"

	"github.com/rouri404/gh-tui/internal/domain"
)

// OpenCommand returns the gh command that shows an item in the web browser.
// It only accepts github.com pull request and issue addresses.
func OpenCommand(item domain.QueueItem) (*exec.Cmd, error) {
	if !strings.HasPrefix(item.URL, "https://github.com/") {
		return nil, errors.New("this item has no GitHub address")
	}
	kind := "pr"
	if item.Kind == domain.Issue {
		kind = "issue"
	}
	// Output stays unset (discarded), so a newly started browser cannot keep gh waiting.
	return exec.Command("gh", kind, "view", item.URL, "--web"), nil
}

// Open shows the item in the web browser.
func Open(item domain.QueueItem) error {
	command, err := OpenCommand(item)
	if err != nil {
		return err
	}
	return command.Run()
}
