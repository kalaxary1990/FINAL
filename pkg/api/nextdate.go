package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateLayout = "20060102"

// isLeapYear проверяет, является ли год високосным
func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// NextDate вычисляет следующую дату, когда задача должна появиться
func NextDate(now time.Time, dateStr, repeat string) (string, error) {
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	current, err := time.ParseInLocation(DateLayout, dateStr, time.UTC)
	if err != nil {
		return "", err
	}
	current = time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, time.UTC)

	switch {
	case repeat == "y":
		next := current.AddDate(1, 0, 0)
		for !next.After(now) {
			next = next.AddDate(1, 0, 0)
		}
		if next.Month() == time.February && next.Day() == 29 && !isLeapYear(next.Year()) {
			next = time.Date(next.Year(), time.March, 1, 0, 0, 0, 0, time.UTC)
		}
		return next.Format(DateLayout), nil

	case strings.HasPrefix(repeat, "d "):
		parts := strings.Fields(repeat)
		if len(parts) != 2 || parts[0] != "d" {
			return "", errors.New("некорректное правило повтора")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n <= 0 || n > 366 {
			return "", errors.New("некорректное число дней")
		}

		next := current.AddDate(0, 0, n)
		for !next.After(now) {
			next = next.AddDate(0, 0, n)
		}
		return next.Format(DateLayout), nil

	default:
		return "", errors.New("неподдерживаемое правило повтора")
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if nowStr == "" || dateStr == "" {
		sendError(w, "не указаны параметры now или date", http.StatusBadRequest)
		return
	}

	now, err := time.Parse(DateLayout, nowStr)
	if err != nil {
		sendError(w, "некорректный формат now", http.StatusBadRequest)
		return
	}

	result, err := NextDate(now, dateStr, repeat)
	if err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}
