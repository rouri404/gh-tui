package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func BenchmarkUpdateTwoThousandItems(b *testing.B) {
	m := newModel(1)
	key := tea.KeyPressMsg{Code: tea.KeyDown}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updated, _ := m.Update(key)
		m = updated.(model)
	}
}

func TestDownUpKeepsSelection(t *testing.T) {
	m := newModel(1)
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = updated.(model)
	if m.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.cursor)
	}
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m = updated.(model)
	if m.cursor != 0 {
		t.Fatalf("cursor = %d, want 0", m.cursor)
	}
}

func TestAllDirectionsRenderAt120By40(t *testing.T) {
	for mode := 1; mode <= 3; mode++ {
		m := newModel(mode)
		m.width = 120
		m.height = 40
		view := m.render()
		if view == "" {
			t.Fatalf("mode %d returned an empty view", mode)
		}
	}
}
