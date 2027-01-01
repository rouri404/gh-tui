package domain

type QueueItem struct {
	ID         string `json:"id"`
	Group      string `json:"group"`
	Repository string `json:"repository"`
	Number     int    `json:"number,omitempty"`
	Title      string `json:"title"`
	Reason     string `json:"reason"`
	Action     string `json:"action"`
	Details    string `json:"details,omitempty"`
	Meta       string `json:"meta,omitempty"`
}
