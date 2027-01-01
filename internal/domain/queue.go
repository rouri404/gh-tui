package domain

import "time"

type ItemKind string

const (
	PullRequest ItemKind = "pull_request"
	Issue       ItemKind = "issue"
	Workflow    ItemKind = "workflow"
)

type QueueGroup string

const (
	WaitingForYou  QueueGroup = "WAITING FOR YOU"
	ReadyToMerge   QueueGroup = "READY TO MERGE"
	YourPRsBlocked QueueGroup = "YOUR PRS BLOCKED"
	AssignedToYou  QueueGroup = "ASSIGNED TO YOU"
	QuietlyStalled QueueGroup = "QUIETLY STALLED"
)

type CheckStatus string

const (
	CheckPassed  CheckStatus = "passed"
	CheckFailed  CheckStatus = "failed"
	CheckRunning CheckStatus = "running"
)

type Check struct {
	Name   string      `json:"name"`
	Status CheckStatus `json:"status"`
}

type Changes struct {
	Additions int `json:"additions"`
	Deletions int `json:"deletions"`
	Files     int `json:"files"`
}

type ReasonParts struct {
	Prefix   string `json:"prefix,omitempty"`
	Emphasis string `json:"emphasis,omitempty"`
	Suffix   string `json:"suffix,omitempty"`
}

type Schedule struct {
	Expected    string        `json:"expected"`
	Interval    time.Duration `json:"interval"`
	HistoryDays int           `json:"history_days"`
	Branch      string        `json:"branch,omitempty"`
}

// Action is a write the user can ask for on a pull request.
type Action string

const (
	Approve Action = "approve"
	Merge   Action = "merge"
	Comment Action = "comment"
)

type QueueItem struct {
	HeadSHA     string `json:"head_sha,omitempty"`
	MergeMethod string `json:"merge_method,omitempty"`

	ID          string        `json:"id"`
	Kind        ItemKind      `json:"kind"`
	Group       QueueGroup    `json:"group"`
	Repository  string        `json:"repository"`
	Number      int           `json:"number,omitempty"`
	Title       string        `json:"title"`
	Reason      string        `json:"reason"`
	ReasonParts *ReasonParts  `json:"reason_parts,omitempty"`
	Action      string        `json:"action"`
	Age         time.Duration `json:"age"`
	Changes     Changes       `json:"changes,omitempty"`
	Checks      []Check       `json:"checks,omitempty"`
	Schedule    *Schedule     `json:"schedule,omitempty"`
	Details     string        `json:"details,omitempty"`
	URL         string        `json:"url,omitempty"`
}
