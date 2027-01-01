package github

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rouri404/gh-tui/internal/domain"
)

const sample = `{"data":{
 "reviews":{"nodes":[{"number":1,"title":"Review \u001b[31mme","url":"https://github.com/o/r/pull/1","updatedAt":"2027-01-01T00:00:00Z","repository":{"nameWithOwner":"o/r"}}]},
 "mine":{"nodes":[
  {"number":2,"title":"Red","mergeable":"MERGEABLE","repository":{"nameWithOwner":"o/r"},"commits":{"nodes":[{"commit":{"statusCheckRollup":{"state":"FAILURE","contexts":{"nodes":[{"__typename":"CheckRun","name":"unit","status":"COMPLETED","conclusion":"FAILURE"}]}}}}]}},
  {"number":3,"title":"Green","mergeable":"MERGEABLE","reviewDecision":"APPROVED","repository":{"nameWithOwner":"o/r"},"commits":{"nodes":[{"commit":{"statusCheckRollup":{"state":"SUCCESS","contexts":{"nodes":[{"__typename":"StatusContext","context":"ci","state":"SUCCESS"}]}}}}]}},
  {"number":4,"title":"Waiting on others","mergeable":"MERGEABLE","reviewDecision":"REVIEW_REQUIRED","repository":{"nameWithOwner":"o/r"}},
  {"number":5,"title":"Draft","isDraft":true,"mergeable":"CONFLICTING","repository":{"nameWithOwner":"o/r"}}]},
 "assigned":{"nodes":[{"number":6,"title":"Issue","repository":{"nameWithOwner":"o/r"}}]}}}`

func TestQueueGroupsOnlyActionableWork(t *testing.T) {
	var got []string
	run := func(_ context.Context, args ...string) ([]byte, error) {
		got = args
		return []byte(sample), nil
	}
	items, err := Queue(context.Background(), run, time.Date(2027, 1, 1, 5, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]domain.QueueGroup{
		1: domain.WaitingForYou, 2: domain.YourPRsBlocked, 3: domain.ReadyToMerge, 6: domain.AssignedToYou,
	}
	if len(items) != len(want) {
		t.Fatalf("got %d items, want %d", len(items), len(want))
	}
	for _, item := range items {
		if item.Group != want[item.Number] {
			t.Errorf("#%d in group %q, want %q", item.Number, item.Group, want[item.Number])
		}
		if strings.ContainsRune(item.Title, 0x1b) {
			t.Errorf("#%d title keeps an escape character", item.Number)
		}
	}
	if items[0].Age != 5*time.Hour || items[1].Reason != "CI failed: unit" || items[2].Reason != "approved, checks ok, no conflict" {
		t.Errorf("unexpected fields: %+v", items[:3])
	}
	if len(got) < 2 || got[0] != "api" || got[1] != "graphql" || strings.Contains(got[len(got)-1], "mutation") {
		t.Errorf("gh must only run a read query, got %q", got)
	}
}

func TestQueueReportsCommandFailure(t *testing.T) {
	run := func(context.Context, ...string) ([]byte, error) { return nil, errors.New("gh: not logged in") }
	if _, err := Queue(context.Background(), run, time.Now()); err == nil {
		t.Fatal("want the gh error")
	}
}
