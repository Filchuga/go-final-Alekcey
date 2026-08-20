package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()

	loc := now.Location()

	dateOnly := time.Date(y1, m1, d1, 0, 0, 0, 0, loc)
	nowOnly := time.Date(y2, m2, d2, 0, 0, 0, 0, loc)

	return dateOnly.After(nowOnly)
}

func nextDate(now time.Time, dstart string, repeat string) (string, error) {
	baseDate, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	if repeat == "" {
		return "", errors.New("Отсутствует правило повторения")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("Отсутствует правило повторения")
	}

	rule := parts[0]

	y, m, d := now.Date()
	nowStart := time.Date(y, m, d, 0, 0, 0, 0, now.Location())

	yb, mb, db := baseDate.Date()
	baseStart := time.Date(yb, mb, db, 0, 0, 0, 0, baseDate.Location())

	var startPoint time.Time
	if afterNow(baseStart, nowStart) {
		startPoint = baseStart
	} else {
		startPoint = nowStart
	}

	switch rule {
	case "y":
		if len(parts) > 1 {
			return "", errors.New("Правило 'y' не принимает дополнительных параметров")
		}

		if afterNow(baseStart, nowStart) {
			return baseStart.AddDate(1, 0, 0).Format(dateFormat), nil
		}

		yearsDiff := y - yb
		currentYearDate := baseStart.AddDate(yearsDiff, 0, 0)

		if !afterNow(currentYearDate, nowStart) {
			return currentYearDate.AddDate(1, 0, 0).Format(dateFormat), nil
		}
		return currentYearDate.Format(dateFormat), nil

	case "d":
		if len(parts) < 2 {
			return "", errors.New("Отсутствует количество дней для правила d")
		}
		stepDays, err := strconv.Atoi(parts[1])
		if err != nil || stepDays < 1 || stepDays > 400 {
			return "", errors.New("Неверное значение дней для правила d")
		}

		if afterNow(baseStart, nowStart) {
			return baseStart.AddDate(0, 0, stepDays).Format(dateFormat), nil
		}

		durationDiff := nowStart.Sub(baseStart)
		daysDiff := int(durationDiff.Hours() / 24)

		passedSteps := daysDiff / stepDays
		stepsToAdd := passedSteps + 1

		next := baseStart.AddDate(0, 0, stepsToAdd*stepDays)
		return next.Format(dateFormat), nil

	case "w":
		if len(parts) < 2 {
			return "", errors.New("Отсутствуют дни недели для правила w")
		}

		daysParts := strings.Split(parts[1], ",")
		weekDays := make(map[int]bool)

		for _, dayStr := range daysParts {
			day, err := strconv.Atoi(dayStr)

			if err != nil || day < 1 || day > 7 {
				return "", errors.New("Неверное значение дня недели для правила w (ожидается от 1 до 7)")
			}
			weekDays[day] = true
		}

		for i := 1; i <= 7; i++ {
			next := startPoint.AddDate(0, 0, i)
			goWeekday := int(next.Weekday())

			if goWeekday == 0 {
				goWeekday = 7
			}

			if weekDays[goWeekday] {
				if afterNow(baseStart, nowStart) && !afterNow(next, baseStart) {
					continue
				}
				return next.Format(dateFormat), nil
			}
		}
		return "", errors.New("Не удалось вычислить следующий день недели")

	case "m":
		if len(parts) < 2 {
			return "", errors.New("Отсутствуют дни месяца для правила m")
		}

		monthDaysParts := strings.Split(parts[1], ",")
		monthDays := make([]int, 0)

		for _, dayStr := range monthDaysParts {
			day, err := strconv.Atoi(dayStr)

			if err != nil || day < -2 || day > 31 || day == 0 {
				return "", errors.New("Неверное значение дня месяца для правила m")
			}

			monthDays = append(monthDays, day)
		}

		targetMonths := make(map[int]bool)
		if len(parts) >= 3 {
			monthParts := strings.Split(parts[2], ",")

			for _, mStr := range monthParts {
				month, err := strconv.Atoi(mStr)

				if err != nil || month < 1 || month > 12 {
					return "", errors.New("Неверное значение месяца для правила m")
				}

				targetMonths[month] = true
			}
		}

		for i := 1; i <= 730; i++ {
			next := startPoint.AddDate(0, 0, i)
			nxtY, nxtM, nxtD := next.Date()
			nxtMonthInt := int(nxtM)

			if len(targetMonths) > 0 && !targetMonths[nxtMonthInt] {
				continue
			}

			lastDayOfMonth := time.Date(nxtY, nxtM+1, 0, 0, 0, 0, 0, next.Location()).Day()
			match := false

			for _, d := range monthDays {
				if d > 0 && nxtD == d {
					match = true
					break
				}

				if d < 0 && nxtD == (lastDayOfMonth+d+1) {
					match = true
					break
				}
			}

			if match {

				if afterNow(baseStart, nowStart) && !afterNow(next, baseStart) {
					continue
				}
				return next.Format(dateFormat), nil
			}
		}
		return "", errors.New("Не удалось вычислить следующий день месяца")

	default:
		return "", fmt.Errorf("Неизвестное правило: %s", rule)
	}
}
