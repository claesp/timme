package tui

import (
	"fmt"
	"time"
)

func (m Model) adjustTime(value, key string) string {
	delta := m.data.profile.TimeInterval
	switch key {
	case "left":
		delta = -delta
	case "right":
	default:
		return value
	}
	clock, err := time.Parse("15:04", value)
	if err != nil {
		return value
	}
	minutes := max(0, min(24*60-1, clock.Hour()*60+clock.Minute()+delta))
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}
