package tui

import "testing"

func TestMenuNumbersFollowOrder(t *testing.T) {
	t.Parallel()
	for _, item := range menuItems() {
		m, _ := newModel(t)
		m, cmd := press(m, item.shortcut)
		m = finish(t, m, cmd)
		if m.page != item.page {
			t.Fatalf("menu %s opens wrong view", item.shortcut)
		}
	}
	items := menuItems()
	for i, item := range items {
		if item.shortcut != string(rune('1'+i)) {
			t.Fatal("menu numbers must follow display order")
		}
	}
}
