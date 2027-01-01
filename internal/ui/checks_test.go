package ui

import (
	"strings"
	"testing"
)

func TestPullRequestWithoutChecksSaysSo(t *testing.T) {
	if got := renderChecks(nil, 40, darkTheme); !strings.Contains(got, "No checks") {
		t.Errorf("got %q", got)
	}
}
