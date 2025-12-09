// pkg/api/nextdate.go
package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const DateLayout = "20060102"

// NextDate возвращает следующую дату выполнения задачи
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// Парсим dstart как дату в UTC
	start, err := time.ParseInLocation(DateLayout, dstart, time.UTC)
	if err != nil {
		return "", errors.New("некорректный формат даты dstart")
	}

	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", errors.New("правило повторения отсутствует")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("некорректный формат правила повторения")
	}

	// Приводим now к началу дня в UTC
	now = now.In(time.UTC)
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var nextDate time.Time
	var step func() time.Time

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("некорректный формат правила d: требуется одно число")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", errors.New("некорректное число дней в правиле d")
		}
		if n <= 0 {
			return "", errors.New("число дней в правиле d должно быть положительным")
		}
		if n > 400 {
			return "", errors.New("превышен максимально допустимый интервал: 400 дней")
		}

		// Первое выполнение — dstart, потом +n дней
		nextDate = start
		step = func() time.Time {
			nextDate = nextDate.AddDate(0, 0, n)
			return nextDate
		}

	case "y":
		if len(parts) != 1 {
			return "", errors.New("некорректный формат правила y: не должно быть дополнительных параметров")
		}

		// Первое выполнение — dstart, потом +1 год
		nextDate = start
		step = func() time.Time {
			nextDate = addYear(nextDate)
			return nextDate
		}

	default:
		return "", errors.New("неподдерживаемый формат правила повторения")
	}

	// Приводим nextDate к началу дня
	nextDate = time.Date(nextDate.Year(), nextDate.Month(), nextDate.Day(), 0, 0, 0, 0, time.UTC)

	// Пока nextDate < now — делаем шаг
	for nextDate.Before(now) {
		nextDate = step()
	}

	return nextDate.Format(DateLayout), nil
}

// addYear добавляет 1 год, обрабатывая 29 февраля
func addYear(t time.Time) time.Time {
	next := t.AddDate(1, 0, 0)
	if t.Month() == time.February && t.Day() == 29 && next.Day() < 29 {
		return time.Date(next.Year(), time.March, 1, 0, 0, 0, 0, time.UTC)
	}
	return next
}
