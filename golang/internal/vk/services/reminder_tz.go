package services

import (
	"fmt"
	"os"
	"time"
)

// LoadReminderLocation — TZ для кронов напоминаний (по умолчанию Ижевск UTC+4).
func LoadReminderLocation() (*time.Location, error) {
	name := os.Getenv("REMINDER_TZ")
	if name == "" {
		name = "Europe/Samara"
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		if name == "Europe/Samara" || name == "Asia/Yekaterinburg" {
			return time.FixedZone(name, 4*3600), nil
		}
		return nil, fmt.Errorf("REMINDER_TZ=%q: %w", name, err)
	}
	return loc, nil
}

// TodayIn — сегодняшняя дата (полночь) в loc.
func TodayIn(now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.Local
	}
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}
