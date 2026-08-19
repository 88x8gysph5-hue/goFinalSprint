package api

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/88x8gysph5-hue/goFinalSprint/pkg/db"
)

var (
	ErrEmptyRepeat     = errors.New("правило повторения не указано")
	ErrUnknownToken    = errors.New("неизвестный тип правила повторения")
	ErrIncorrectFormat = errors.New("некорректный формат правила повторения")
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	dstart = strings.TrimSpace(dstart)
	if len(repeat) == 0 {
		return "", ErrEmptyRepeat
	}
	tokens := strings.Split(repeat, " ")
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	timeStart, err := time.Parse(db.TimeFormat, dstart)
	if err != nil {
		return "", err
	}
	switch tokens[0] {
	case "d":
		return dayRepeat(now, timeStart, tokens[1:])
	case "y":
		return yearRepeat(now, timeStart)
	case "w":
		return weekRepeat(now, timeStart, tokens[1:])
	case "m":
		return monthRepeat(now, timeStart, tokens[1:])
	default:
		return "", ErrUnknownToken
	}
}

func dayRepeat(now time.Time, timeStart time.Time, dates []string) (string, error) {
	if len(dates) != 1 {
		return "", ErrIncorrectFormat
	}
	days, err := strconv.Atoi(dates[0])
	if err != nil {
		return "", err
	}
	if days > 400 || days <= 0 {
		return "", ErrIncorrectFormat
	}
	timeRepeat := timeStart.AddDate(0, 0, days)
	for !timeRepeat.After(now) {
		timeRepeat = timeRepeat.AddDate(0, 0, days)
	}
	return timeRepeat.Format(db.TimeFormat), nil
}

func yearRepeat(now time.Time, timeStart time.Time) (string, error) {
	timeRepeat := timeStart.AddDate(1, 0, 0)
	for !timeRepeat.After(now) {
		timeRepeat = timeRepeat.AddDate(1, 0, 0)
	}
	return timeRepeat.Format(db.TimeFormat), nil
}

func weekRepeat(now time.Time, timeStart time.Time, dates []string) (string, error) {
	if len(dates) != 1 {
		return "", ErrIncorrectFormat
	}
	weakDaysString := strings.Split(dates[0], ",")
	if len(weakDaysString) == 0 {
		return "", ErrIncorrectFormat
	}
	var weekDays = make([]int, 0, 1)
	for _, w := range weakDaysString {
		d, err := strconv.Atoi(w)
		if err != nil {
			return "", err
		}
		if d > 7 || d <= 0 {
			return "", ErrIncorrectFormat
		}
		weekDays = append(weekDays, d)
	}
	date := now
	if timeStart.After(now) {
		date = timeStart
	}
	y := int(date.Weekday())
	if y == 0 {
		y = 7
	}
	var daysToRepeat int = 8
	var day int
	for _, x := range weekDays {
		if x > y {
			day = x - y
		} else {
			day = 7 - y + x
		}
		if daysToRepeat > day && day != 0 {
			daysToRepeat = day
		}
	}
	timeRepeat := date.AddDate(0, 0, daysToRepeat)
	return timeRepeat.Format(db.TimeFormat), nil
}

func monthRepeat(now time.Time, timeStart time.Time, dates []string) (string, error) {
	var day [32]bool
	var month [13]bool
	var minus1, minus2 bool
	if len(dates) != 1 && len(dates) != 2 {
		return "", ErrIncorrectFormat
	}
	if len(dates) == 2 {
		for _, m := range strings.Split(dates[1], ",") {
			monthNumber, err := strconv.Atoi(m)
			if err != nil {
				return "", ErrIncorrectFormat
			}
			if monthNumber > 0 && monthNumber < 13 {
				month[monthNumber] = true
			} else {
				return "", ErrIncorrectFormat
			}
		}
	} else {
		for m := 1; m <= 12; m++ {
			month[m] = true
		}
	}
	daysSliceString := strings.Split(dates[0], ",")
	if len(daysSliceString) < 1 {
		return "", ErrIncorrectFormat
	}
	for _, d := range daysSliceString {
		dayNumber, err := strconv.Atoi(d)
		if err != nil {
			return "", err
		}
		if dayNumber == -1 {
			minus1 = true
		} else if dayNumber == -2 {
			minus2 = true
		} else if dayNumber > 0 && dayNumber < 32 {
			day[dayNumber] = true
		} else {
			return "", ErrIncorrectFormat
		}
	}
	date := now
	if timeStart.After(now) {
		date = timeStart
	}
	for i := 0; i < 5*366; i++ {
		date = date.AddDate(0, 0, 1)
		if !month[int(date.Month())] {
			date = time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC)
			continue
		}
		lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if day[date.Day()] || (minus1 && date.Day() == lastDay) || (minus2 && date.Day() == lastDay-1) {
			return date.Format(db.TimeFormat), nil
		}
	}
	return "", ErrIncorrectFormat
}

func afterNow(date, now time.Time) bool {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return d.After(n)
}

func checkDate(task *db.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(db.TimeFormat)
	}
	t, err := time.Parse(db.TimeFormat, task.Date)
	if err != nil {
		return err
	}
	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	if afterNow(now, t) {
		if task.Repeat == "" {
			task.Date = now.Format(db.TimeFormat)
		} else {
			task.Date = next
		}
	}

	return nil
}
