package demo

import "github.com/rouri404/gh-tui/internal/domain"

func Queue() []domain.QueueItem {
	return []domain.QueueItem{
		{
			ID: "pr:sample/api:42", Kind: domain.PullRequest, Group: "WAITING FOR YOU",
			Repository: "sample/api", Number: 42, Title: "Limit login attempts",
			Reason: "review requested 2d ago", Action: "Review",
			Details: "Blocks repeated login attempts after a short burst.",
			Meta:    "+184 -32   6 files   checks ok 12/12",
		},
		{
			ID: "pr:sample/web:17", Kind: domain.PullRequest, Group: "WAITING FOR YOU",
			Repository: "sample/web", Number: 17, Title: "Fix menu focus",
			Reason: "team review requested 5h ago", Action: "Review",
			Details: "Restores keyboard focus when the navigation menu closes.",
			Meta:    "+28 -11   2 files   checks running 4/5",
		},
		{
			ID: "pr:demo/site:3", Kind: domain.PullRequest, Group: "READY TO MERGE",
			Repository: "demo/site", Number: 3, Title: "Switch blog font",
			Reason: "approved, checks ok, no conflict", Action: "Merge",
			Details: "Changes the article font to improve reading on small screens.",
			Meta:    "+9 -4   1 file   checks ok 8/8",
		},
		{
			ID: "pr:sample/api:39", Kind: domain.PullRequest, Group: "YOUR PRS BLOCKED",
			Repository: "sample/api", Number: 39, Title: "Cache account lookups",
			Reason: "CI failed: integration-check", Action: "View failure",
			Details: "A sample integration check fails intermittently.",
			Meta:    "+102 -18   4 files   checks failed 1/9",
		},
		{
			ID: "issue:sample/docs:8", Kind: domain.Issue, Group: "ASSIGNED TO YOU",
			Repository: "sample/docs", Number: 8, Title: "Document API timeouts",
			Reason: "assigned to you, inactive for 9d", Action: "Open",
			Details: "Document retry behavior and default client timeouts.",
			Meta:    "issue   updated 9 days ago",
		},
		{
			ID: "cron:demo/backup:nightly", Kind: domain.Workflow, Group: "QUIETLY STALLED",
			Repository: "demo/backup", Title: "nightly.yml",
			Reason: "scheduled run missing for 3d", Action: "View workflow",
			Details: "Expected schedule: 02:00 UTC daily. Last scheduled run: 3 days ago.",
			Meta:    "schedule   main   last run 3d ago",
		},
	}
}
