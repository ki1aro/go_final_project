package api

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	WEEKDAY = "w"
	DAY     = "d"
	MONTH   = "m"
	YEAR    = "y"
)

var repeatTypes = []string{WEEKDAY, DAY, MONTH, YEAR}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	parsedDate, err := time.Parse(Dateformat, dstart)
	if err != nil {
		return "", err
	}

	parsedRepeat, err := parseRepeat(repeat)
	if err != nil {
		return "", err
	}

	if parsedRepeat.rType == DAY {
		for {
			parsedDate = parsedDate.AddDate(0, 0, parsedRepeat.days[0])
			if afterNow(parsedDate, now) {
				break
			}
		}
	}

	if parsedRepeat.rType == YEAR {
		for {
			parsedDate = parsedDate.AddDate(1, 0, 0)
			if afterNow(parsedDate, now) {
				break
			}
		}
	}

	if parsedRepeat.rType == WEEKDAY {
		var dayOfWeek [7]bool
		for _, day := range parsedRepeat.days {
			idx := day % 7
			dayOfWeek[idx] = true
		}

		for {
			if afterNow(parsedDate, now) {
				weekdayIdx := int(parsedDate.Weekday())
				if dayOfWeek[weekdayIdx] {
					break
				}
			}
			parsedDate = parsedDate.AddDate(0, 0, 1)
		}
	}

	if parsedRepeat.rType == MONTH {
		var dayOfMonth [32]bool
		lastDay := false
		secondLastDay := false
		var months [13]bool
		allMonths := len(parsedRepeat.months) == 0

		for _, day := range parsedRepeat.days {
			switch {
			case day > 0:
				dayOfMonth[day] = true
			case day == -1:
				lastDay = true
			case day == -2:
				secondLastDay = true
			}
		}

		if allMonths {
			for i := 1; i <= 12; i++ {
				months[i] = true
			}
		} else {
			for _, month := range parsedRepeat.months {
				months[month] = true
			}
		}

		for {
			if afterNow(parsedDate, now) {
				monthIdx := parsedDate.Month()
				if months[monthIdx] && validMonthlyDate(parsedDate, &dayOfMonth, lastDay, secondLastDay) {
					break
				}
			}
			parsedDate = parsedDate.AddDate(0, 0, 1)
		}
	}

	return parsedDate.Format(Dateformat), nil
}

type Parsed struct {
	rType  string
	days   []int
	months []int
}

func parseRepeat(repeat string) (*Parsed, error) {
	result := new(Parsed)

	if repeat == "" {
		return result, errors.New("repeat is empty")
	}

	params := strings.Fields(repeat)
	if len(params) == 0 {
		return result, errors.New("repeat is empty")
	}
	repType := params[0]
	repParams := params[1:]

	if repType == "" || !slices.Contains(repeatTypes, repType) {
		return result, errors.New("invalid repeat type")
	}

	if repType == DAY {
		if len(repParams) != 1 {
			return result, errors.New("invalid repeat params")
		}

		days, err := strconv.Atoi(repParams[0])
		if err != nil {
			return result, err
		}

		if days <= 0 || days > 400 {
			return result, errors.New("invalid repeat params")
		}
		result.days = []int{days}
	}

	if repType == YEAR {
		if len(repParams) > 0 {
			return result, errors.New("invalid repeat params")
		}
	}

	// * WEEKDAY
	if repType == WEEKDAY {
		if len(repParams) != 1 {
			return result, errors.New("invalid repeat params")
		}

		daysArr := strings.Split(repParams[0], ",")

		if len(daysArr) == 0 || len(daysArr) > 7 {
			return result, errors.New("invalid repeat params")
		}

		parsedDaysArr := make([]int, 0, len(daysArr))

		for _, day := range daysArr {
			day = strings.TrimSpace(day)
			if day == "" {
				return result, errors.New("invalid repeat params")
			}
			count, err := strconv.Atoi(day)
			if err != nil {
				return result, err
			}

			if count < 1 || count > 7 {
				return result, errors.New("invalid repeat params")
			}

			parsedDaysArr = append(parsedDaysArr, count)
		}

		result.days = parsedDaysArr
	}

	// * MONTH
	if repType == MONTH {
		if len(repParams) == 0 || len(repParams) > 2 {
			return result, errors.New("invalid repeat params")
		}

		daysArr := strings.Split(repParams[0], ",")
		if len(daysArr) == 0 {
			return result, errors.New("invalid repeat params")
		}
		monthsArr := make([]string, 0)

		if len(repParams) == 2 {
			monthsArr = strings.Split(repParams[1], ",")
		}

		parsedDaysArr := make([]int, 0, len(daysArr))
		for _, day := range daysArr {
			day = strings.TrimSpace(day)
			if day == "" {
				return result, errors.New("invalid repeat params")
			}
			count, err := strconv.Atoi(day)
			if err != nil {
				return result, err
			}

			if count == 0 || count > 31 {
				return result, errors.New("invalid repeat params")
			}

			if count < 0 && count != -1 && count != -2 {
				return result, errors.New("invalid repeat params")
			}

			parsedDaysArr = append(parsedDaysArr, count)
		}

		parsedMonthsArr := make([]int, 0, len(monthsArr))
		if len(monthsArr) != 0 {
			for _, month := range monthsArr {
				month = strings.TrimSpace(month)
				if month == "" {
					return result, errors.New("invalid repeat params")
				}
				count, err := strconv.Atoi(month)
				if err != nil {
					return result, err
				}

				if count < 1 || count > 12 {
					return result, errors.New("invalid repeat params")
				}

				parsedMonthsArr = append(parsedMonthsArr, count)
			}
		}

		result.months = parsedMonthsArr
		result.days = parsedDaysArr
	}

	result.rType = repType

	return result, nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func isLastDayOfMonth(date time.Time) bool {
	return date.AddDate(0, 0, 1).Month() != date.Month()
}

func isSecondLastDayOfMonth(date time.Time) bool {
	return date.AddDate(0, 0, 2).Month() != date.Month()
}

func validMonthlyDate(date time.Time, dayOfMonth *[32]bool, lastDay, secondLastDay bool) bool {
	day := date.Day()
	if dayOfMonth[day] {
		return true
	}
	if lastDay && isLastDayOfMonth(date) {
		return true
	}
	if secondLastDay && isSecondLastDayOfMonth(date) {
		return true
	}
	return false
}

func nextDateHandler(w http.ResponseWriter, req *http.Request) {
	nowStr := req.FormValue("now")
	date := req.FormValue("date")
	repeat := req.FormValue("repeat")

	var parsedNow time.Time
	if nowStr != "" {
		var err error
		parsedNow, err = time.Parse(Dateformat, nowStr)
		if err != nil {
			http.Error(w, "incorrect now", http.StatusBadRequest)
			return
		}
	} else {
		parsedNow = time.Now()
	}

	nextDate, err := NextDate(parsedNow, date, repeat)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	io.WriteString(w, nextDate)
}
