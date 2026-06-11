package service

import "time"

func CurrentStreak(totals map[string]int, today time.Time) int {
	cursor := today
	if totals[FormatDate(cursor)] <= 0 {
		cursor = cursor.AddDate(0, 0, -1)
	}

	streak := 0
	for totals[FormatDate(cursor)] > 0 {
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return streak
}

func LongestStreak(totals map[string]int, start, end time.Time) int {
	longest := 0
	current := 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if totals[FormatDate(d)] > 0 {
			current++
			if current > longest {
				longest = current
			}
		} else {
			current = 0
		}
	}
	return longest
}
