package main

import (
	"fmt"
	"time"
)

func getPriority(sentTime time.Time, due time.Time) string {
	priority := "low"
	if !due.IsZero() {
		delta := due.Sub(sentTime)
		if delta <= 48*time.Hour {
			priority = "high"
		} else if delta <= 7*24*time.Hour {
			priority = "med"
		}
	}
	return priority
}

func buildDueDate(sent time.Time, weekday, hhmm string) (time.Time, error) {
	if weekday == "" {
		return time.Time{}, nil
	}

	weekdayMap := map[string]time.Weekday{
		"today":     sent.Weekday(),
		"monday":    time.Monday,
		"tuesday":   time.Tuesday,
		"wednesday": time.Wednesday,
		"thursday":  time.Thursday,
		"friday":    time.Friday,
		"saturday":  time.Saturday,
		"sunday":    time.Sunday,
	}

	targetDay := weekdayMap[weekday]

	due := sent
	for due.Weekday() != targetDay {
		due = due.Add(24 * time.Hour)
	}

	h, m := 12, 0
	if hhmm != "" {
		fmt.Sscanf(hhmm, "%d:%d", &h, &m)
	}

	loc, err := time.LoadLocation("Europe/Prague")
	if err != nil {
		return time.Time{}, err
	}

	return time.Date(
		due.Year(), due.Month(), due.Day(),
		h, m, 0, 0,
		loc,
	), nil
}
