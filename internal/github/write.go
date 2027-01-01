package github

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rouri404/gh-tui/internal/domain"
)

var mergeFlags = map[string]string{"MERGE": "--merge", "SQUASH": "--squash", "REBASE": "--rebase"}

// writeArgs builds the only writes gh-tui can make. Approve and merge are tied
// to the commit that was on screen.
func writeArgs(action domain.Action, item domain.QueueItem, body string) ([]string, error) {
	if action == domain.Comment {
		return commentArgs(item, body)
	}
	if item.Kind != domain.PullRequest || item.Number <= 0 || item.HeadSHA == "" {
		return nil, errors.New("this item cannot be changed from here")
	}
	owner, name, ok := strings.Cut(item.Repository, "/")
	url := fmt.Sprintf("https://github.com/%s/%d", item.Repository+"/pull", item.Number)
	if !ok || owner == "" || name == "" || item.URL != url {
		return nil, errors.New("this item has no matching pull request address")
	}
	switch action {
	case domain.Approve:
		return []string{"api", "--method", "POST",
			fmt.Sprintf("repos/%s/%s/pulls/%d/reviews", owner, name, item.Number),
			"-f", "event=APPROVE", "-f", "commit_id=" + item.HeadSHA}, nil
	case domain.Merge:
		flag, known := mergeFlags[item.MergeMethod]
		if !known {
			return nil, errors.New("unknown merge method for this repository")
		}
		return []string{"pr", "merge", item.URL, flag, "--match-head-commit", item.HeadSHA}, nil
	}
	return nil, errors.New("unknown action")
}

// commentArgs posts body as a comment. The -f flag sends it as plain text, so a
// leading @ never reads a file.
func commentArgs(item domain.QueueItem, body string) ([]string, error) {
	path := map[domain.ItemKind]string{domain.PullRequest: "pull", domain.Issue: "issues"}[item.Kind]
	owner, name, ok := strings.Cut(item.Repository, "/")
	url := fmt.Sprintf("https://github.com/%s/%s/%d", item.Repository, path, item.Number)
	if path == "" || item.Number <= 0 || !ok || owner == "" || name == "" || item.URL != url {
		return nil, errors.New("this item cannot be commented on from here")
	}
	if strings.TrimSpace(body) == "" {
		return nil, errors.New("the comment is empty")
	}
	return []string{"api", "--method", "POST",
		fmt.Sprintf("repos/%s/%s/issues/%d/comments", owner, name, item.Number),
		"-f", "body=" + body}, nil
}

// Write approves, merges or comments through gh. Only Comment uses body.
func Write(run Runner, action domain.Action, item domain.QueueItem, body string) error {
	args, err := writeArgs(action, item, body)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, err = run(ctx, args...)
	return err
}
