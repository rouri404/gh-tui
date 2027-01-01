package domain

type ItemKind string

const (
	PullRequest ItemKind = "pull_request"
	Issue       ItemKind = "issue"
	Workflow    ItemKind = "workflow"
)

type QueueItem struct {
	ID         string   `json:"id"`
	Kind       ItemKind `json:"kind"`
	Group      string   `json:"group"`
	Repository string   `json:"repository"`
	Number     int      `json:"number,omitempty"`
	URL        string   `json:"url"`
	Title      string   `json:"title"`
	Reason     string   `json:"reason"`
	Action     string   `json:"action"`
	Details    string   `json:"details,omitempty"`
	Meta       string   `json:"meta,omitempty"`
}
