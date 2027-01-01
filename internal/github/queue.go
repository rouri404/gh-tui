// Package github builds the queue from the signed-in user's GitHub data.
// It goes through the GitHub CLI and never touches its token. The only writes
// are in write.go.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode"

	"github.com/rouri404/gh-tui/internal/domain"
)

// Runner runs the gh command and returns its standard output.
type Runner func(ctx context.Context, args ...string) ([]byte, error)

const query = `query {
  reviews: search(query: "is:open is:pr review-requested:@me archived:false sort:updated-desc", type: ISSUE, first: 30) { nodes { ...pr } }
  mine: search(query: "is:open is:pr author:@me archived:false sort:updated-desc", type: ISSUE, first: 30) { nodes { ...pr } }
  assigned: search(query: "is:open is:issue assignee:@me archived:false sort:updated-desc", type: ISSUE, first: 30) { nodes { ...issue } }
}
fragment pr on PullRequest {
  number title bodyText url updatedAt isDraft reviewDecision mergeable additions deletions changedFiles headRefOid
  repository { nameWithOwner viewerDefaultMergeMethod }
  commits(last: 1) { nodes { commit { statusCheckRollup {
    state
    contexts(first: 30) { nodes { __typename ... on CheckRun { name status conclusion } ... on StatusContext { context state } } }
  } } } }
}
fragment issue on Issue { number title bodyText url updatedAt repository { nameWithOwner } }`

type node struct {
	Number         int
	Title          string
	BodyText       string
	URL            string
	UpdatedAt      time.Time
	IsDraft        bool
	ReviewDecision string
	Mergeable      string
	Additions      int
	Deletions      int
	ChangedFiles   int
	HeadRefOid     string
	Repository     struct {
		NameWithOwner            string
		ViewerDefaultMergeMethod string
	}
	Commits struct {
		Nodes []struct {
			Commit struct {
				StatusCheckRollup *struct {
					State    string
					Contexts struct{ Nodes []checkNode }
				}
			}
		}
	}
}

type checkNode struct {
	Typename   string `json:"__typename"`
	Name       string
	Status     string
	Conclusion string
	Context    string
	State      string
}

type response struct {
	Data struct {
		Reviews, Mine, Assigned struct{ Nodes []node }
	}
}

// CLI runs the gh executable found on PATH.
func CLI(ctx context.Context, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, "gh", args...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("GitHub CLI not found: install gh and run `gh auth login`")
		}
		if message := strings.TrimSpace(clean(stderr.String())); message != "" {
			return nil, fmt.Errorf("gh: %s", message)
		}
		return nil, fmt.Errorf("gh: %w", err)
	}
	return stdout.Bytes(), nil
}

// Queue fetches the open work that is waiting for the signed-in user.
func Queue(ctx context.Context, run Runner, now time.Time) ([]domain.QueueItem, error) {
	output, err := run(ctx, "api", "graphql", "-f", "query="+query)
	if err != nil {
		return nil, err
	}
	var result response
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("read GitHub response: %w", err)
	}

	var items []domain.QueueItem
	for _, pr := range result.Data.Reviews.Nodes {
		if pr.Number == 0 {
			continue
		}
		item := pullRequest(pr, now)
		item.Group, item.Reason, item.Action = domain.WaitingForYou, "review requested", "Review"
		items = append(items, item)
	}
	for _, pr := range result.Data.Mine.Nodes {
		if pr.Number == 0 || pr.IsDraft {
			continue
		}
		if item, ok := ownPullRequest(pr, now); ok {
			items = append(items, item)
		}
	}
	for _, issue := range result.Data.Assigned.Nodes {
		if issue.Number == 0 {
			continue
		}
		item := base(issue, now)
		item.ID = fmt.Sprintf("issue:%s:%d", item.Repository, item.Number)
		item.Kind, item.Group = domain.Issue, domain.AssignedToYou
		item.Reason, item.Action = "assigned to you", "Open"
		items = append(items, item)
	}
	return items, nil
}

// ownPullRequest keeps only the user's pull requests that need a next step.
func ownPullRequest(pr node, now time.Time) (domain.QueueItem, bool) {
	item := pullRequest(pr, now)
	state := rollupState(pr)
	var failed string
	for _, check := range item.Checks {
		if check.Status == domain.CheckFailed {
			failed = check.Name
			break
		}
	}
	switch {
	case state == "FAILURE" || state == "ERROR":
		item.Group, item.Reason, item.Action = domain.YourPRsBlocked, "CI failed", "Fix checks"
		if failed != "" {
			item.Reason = "CI failed: " + failed
		}
	case pr.Mergeable == "CONFLICTING":
		item.Group, item.Reason, item.Action = domain.YourPRsBlocked, "merge conflict", "Resolve conflicts"
	case pr.ReviewDecision == "CHANGES_REQUESTED":
		item.Group, item.Reason, item.Action = domain.YourPRsBlocked, "changes requested", "Address review"
	case pr.Mergeable == "MERGEABLE" && pr.ReviewDecision != "REVIEW_REQUIRED" && (state == "" || state == "SUCCESS"):
		item.Group, item.Action = domain.ReadyToMerge, "Merge"
		item.Reason = "no conflict"
		if state == "SUCCESS" {
			item.Reason = "checks ok, no conflict"
		}
		if pr.ReviewDecision == "APPROVED" {
			item.Reason = "approved, " + item.Reason
		}
	default:
		return domain.QueueItem{}, false
	}
	return item, true
}

func base(n node, now time.Time) domain.QueueItem {
	return domain.QueueItem{
		Repository: clean(n.Repository.NameWithOwner),
		Number:     n.Number,
		Title:      clean(n.Title),
		Age:        max(0, now.Sub(n.UpdatedAt)),
		Details:    excerpt(n.BodyText),
		URL:        clean(n.URL),
	}
}

func pullRequest(n node, now time.Time) domain.QueueItem {
	item := base(n, now)
	item.ID = fmt.Sprintf("pr:%s:%d", item.Repository, item.Number)
	item.Kind = domain.PullRequest
	item.HeadSHA, item.MergeMethod = n.HeadRefOid, n.Repository.ViewerDefaultMergeMethod
	item.Changes = domain.Changes{Additions: n.Additions, Deletions: n.Deletions, Files: n.ChangedFiles}
	if len(n.Commits.Nodes) > 0 {
		if rollup := n.Commits.Nodes[0].Commit.StatusCheckRollup; rollup != nil {
			for _, check := range rollup.Contexts.Nodes {
				item.Checks = append(item.Checks, convert(check))
			}
		}
	}
	return item
}

func rollupState(n node) string {
	if len(n.Commits.Nodes) == 0 || n.Commits.Nodes[0].Commit.StatusCheckRollup == nil {
		return ""
	}
	return n.Commits.Nodes[0].Commit.StatusCheckRollup.State
}

func convert(check checkNode) domain.Check {
	name, result := check.Name, check.Conclusion
	if check.Typename == "StatusContext" {
		name, result = check.Context, check.State
	} else if check.Status != "COMPLETED" {
		result = "PENDING"
	}
	status := domain.CheckPassed
	switch result {
	case "FAILURE", "ERROR", "TIMED_OUT", "STARTUP_FAILURE", "ACTION_REQUIRED", "CANCELLED":
		status = domain.CheckFailed
	case "PENDING", "EXPECTED", "":
		status = domain.CheckRunning
	}
	return domain.Check{Name: clean(name), Status: status}
}

// clean drops control and format characters, so remote text cannot drive the terminal.
func clean(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
}

func excerpt(body string) string {
	text := []rune(strings.Join(strings.Fields(clean(body)), " "))
	if len(text) > 240 {
		return string(text[:239]) + "…"
	}
	return string(text)
}
