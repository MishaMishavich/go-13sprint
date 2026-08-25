package api

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

const Layout = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("parameter repeat is empty")
	}

	switch {
	case repeat == "y":
		nextDate, err := nextDateYear(now, dstart, repeat)
		if err != nil {
			return "", fmt.Errorf("failed to calculate: %w", err)
		}
		return nextDate, nil
	case strings.HasPrefix(repeat, "d "):
		nextDate, err := nextDateDays(now, dstart, repeat)
		if err != nil {
			return "", fmt.Errorf("failed to calculate: %w", err)
		}
		return nextDate, nil
	case strings.HasPrefix(repeat, "w "):
		nextDate, err := nextDateWeek(now, dstart, repeat)
		if err != nil {
			return "", fmt.Errorf("failed to calculate: %w", err)
		}
		return nextDate, nil
	case strings.HasPrefix(repeat, "m "):
		nextDate, err := nextDateMonth(now, dstart, repeat)
		if err != nil {
			return "", fmt.Errorf("failed to calculate: %w", err)
		}
		return nextDate, nil
	default:
		return "", fmt.Errorf("invalid format repeat")
	}
}

func nextDateYear(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse(Layout, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid format date: %w", err)
	}

	repeatDate := startDate.AddDate(1, 0, 0)
	for repeatDate.Before(now) || repeatDate.Equal(now) {
		repeatDate = repeatDate.AddDate(1, 0, 0)
	}

	return repeatDate.Format(Layout), nil
}

func nextDateDays(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse(Layout, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid format date: %w", err)
	}

	elementsRepeat := strings.Fields(repeat)
	if len(elementsRepeat) != 2 {
		return "", fmt.Errorf("invalid format repeat")
	}

	days, err := strconv.Atoi(elementsRepeat[1])
	if err != nil {
		return "", fmt.Errorf("failed to convert repeat value: %w", err)
	}

	if days < 1 || days > 400 {
		return "", fmt.Errorf("value out of range: %v", days)
	}

	repeatDate := startDate.AddDate(0, 0, days)
	for repeatDate.Before(now) || repeatDate.Equal(now) {
		repeatDate = repeatDate.AddDate(0, 0, days)
	}
	return repeatDate.Format(Layout), nil
}

func nextDateWeek(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse(Layout, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid format date: %w", err)
	}

	weekdayNumbers := strings.FieldsFunc(strings.TrimSpace(repeat[2:]), func(r rune) bool {
		return r == ',' || r == ' '
	})
	weekDays := make([]int, 0, len(weekdayNumbers))

	for _, value := range weekdayNumbers {
		if value == "" {
			continue
		}

		number, err := strconv.Atoi(value)
		if err != nil {
			return "", fmt.Errorf("failed to convert repeat value: %w", err)
		}
		if number < 1 || number > 7 {
			return "", fmt.Errorf("week value out of range: %v", number)
		}

		weekDays = append(weekDays, number)
	}

	if len(weekDays) == 0 {
		return "", fmt.Errorf("invalid format repeat")
	}

	for {
		for _, day := range weekDays {
			for startDate.Weekday() != time.Weekday(day%7) {
				startDate = startDate.AddDate(0, 0, 1)
			}
			if startDate.After(now) {
				return startDate.Format(Layout), nil
			}
		}
		startDate = startDate.AddDate(0, 0, 1)
	}
}

func nextDateMonth(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse(Layout, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid format date: %w", err)
	}

	parts := strings.Fields(repeat[2:])
	if len(parts) < 1 || len(parts) > 2 {
		return "", fmt.Errorf("invalid number of parameters")
	}

	var days []int
	for _, value := range strings.Split(parts[0], ",") {
		if value == "" {
			continue
		}

		dayNumber, err := strconv.Atoi(value)
		if err != nil {
			return "", fmt.Errorf("failed to convert day value: %w", err)
		}

		if dayNumber > 31 || dayNumber < -2 {
			return "", fmt.Errorf("day value out of range")
		}
		days = append(days, dayNumber)
	}

	if len(days) == 0 {
		return "", fmt.Errorf("invalid format repeat")
	}

	var months []int
	if len(parts) == 2 {
		for _, value := range strings.Split(parts[1], ",") {
			if value == "" {
				continue
			}

			monthNumber, err := strconv.Atoi(value)
			if err != nil {
				return "", fmt.Errorf("failed to convert month value: %w", err)
			}

			if monthNumber < 1 || monthNumber > 12 {
				return "", fmt.Errorf("month value out of range: %v", monthNumber)
			}

			months = append(months, monthNumber)
		}
	}

	var dateSlice []string
	for {
		if len(months) == 0 || isMonthIncluded(months, int(startDate.Month())) {
			for _, day := range days {
				dayDate := getDayByDate(startDate, day)
				if dayDate.After(now) {
					dateSlice = append(dateSlice, dayDate.Format(Layout))
				}
			}
			if len(dateSlice) != 0 {
				sort.Strings(dateSlice)
				return dateSlice[0], nil
			}
		}
		startDate = startDate.AddDate(0, 1, 0)
	}
}

func isMonthIncluded(months []int, month int) bool {
	for _, value := range months {
		if value == month {
			return true
		}
	}
	return false
}

func getDayByDate(date time.Time, day int) time.Time {
	firstDayNextMonth := time.Date(date.Year(), date.Month()+1, 1, 0, 0, 0, 0, date.Location())
	lastDayCurrentMonth := firstDayNextMonth.AddDate(0, 0, -1).Day()
	if day > lastDayCurrentMonth {
		return time.Date(date.Year(), date.Month()+1, day, 0, 0, 0, 0, date.Location())
	}
	if day > 0 {
		return time.Date(date.Year(), date.Month(), day, 0, 0, 0, 0, date.Location())
	}
	return time.Date(date.Year(), date.Month(), lastDayCurrentMonth+day+1, 0, 0, 0, 0, date.Location())
}
