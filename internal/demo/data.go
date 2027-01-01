package demo

import (
	"time"

	"github.com/rouri404/gh-tui/internal/domain"
)

func Queue() []domain.QueueItem {
	return []domain.QueueItem{
		{
			ID: "pr:sample/api:42", Kind: domain.PullRequest, Group: domain.WaitingForYou,
			Repository: "sample/api", Number: 42, Title: "Limit login attempts",
			Reason: "review requested", Action: "Review", Age: 48 * time.Hour,
			Changes: domain.Changes{Additions: 184, Deletions: 32, Files: 6},
			Checks: []domain.Check{
				{Name: "lint", Status: domain.CheckPassed},
				{Name: "unit", Status: domain.CheckPassed},
				{Name: "integration", Status: domain.CheckPassed},
				{Name: "build", Status: domain.CheckPassed},
			},
			Details: "Blocks repeated login attempts after a short burst.",
		},
		{
			ID: "pr:sample/web:17", Kind: domain.PullRequest, Group: domain.WaitingForYou,
			Repository: "sample/web", Number: 17, Title: "Fix menu focus",
			Reason: "team review requested", Action: "Review", Age: 5 * time.Hour,
			Changes: domain.Changes{Additions: 28, Deletions: 11, Files: 2},
			Checks: []domain.Check{
				{Name: "lint", Status: domain.CheckPassed},
				{Name: "unit", Status: domain.CheckPassed},
				{Name: "integration", Status: domain.CheckPassed},
				{Name: "browser", Status: domain.CheckRunning},
			},
			Details: "Restores keyboard focus when the navigation menu closes.",
		},
		{
			ID: "pr:demo/site:3", Kind: domain.PullRequest, Group: domain.ReadyToMerge,
			Repository: "demo/site", Number: 3, Title: "Switch blog font",
			Reason: "approved, checks ok, no conflict", Action: "Merge", Age: 24 * time.Hour,
			Changes: domain.Changes{Additions: 9, Deletions: 4, Files: 1},
			Checks: []domain.Check{
				{Name: "lint", Status: domain.CheckPassed},
				{Name: "unit", Status: domain.CheckPassed},
				{Name: "integration", Status: domain.CheckPassed},
				{Name: "build", Status: domain.CheckPassed},
			},
			Details: "Changes the article font to improve reading on small screens.",
		},
		{
			ID: "pr:sample/api:39", Kind: domain.PullRequest, Group: domain.YourPRsBlocked,
			Repository: "sample/api", Number: 39, Title: "Cache account lookups",
			Reason: "CI failed: integration-check", Action: "View failure", Age: 72 * time.Hour,
			ReasonParts: &domain.ReasonParts{Emphasis: "CI failed", Suffix: ": integration-check"},
			Changes:     domain.Changes{Additions: 102, Deletions: 18, Files: 4},
			Checks: []domain.Check{
				{Name: "lint", Status: domain.CheckPassed},
				{Name: "unit", Status: domain.CheckPassed},
				{Name: "integration-check", Status: domain.CheckFailed},
				{Name: "build", Status: domain.CheckPassed},
			},
			Details: "A sample integration check fails intermittently.",
		},
		{
			ID: "issue:sample/docs:8", Kind: domain.Issue, Group: domain.AssignedToYou,
			Repository: "sample/docs", Number: 8, Title: "Document API timeouts",
			Reason: "assigned to you", Action: "Open", Age: 9 * 24 * time.Hour,
			Details: "Document retry behavior and default client timeouts.",
		},
		{
			ID: "cron:demo/backup:nightly", Kind: domain.Workflow, Group: domain.QuietlyStalled,
			Repository: "demo/backup", Title: "nightly.yml",
			Reason: "scheduled run missing", Action: "View workflow", Age: 72 * time.Hour,
			ReasonParts: &domain.ReasonParts{Prefix: "scheduled ", Emphasis: "run missing"},
			Schedule: &domain.Schedule{
				Expected: "02:00 UTC daily", Interval: 24 * time.Hour, HistoryDays: 6, Branch: "main",
			},
			Details: "The nightly backup has not started on its expected schedule.",
		},
	}
}
