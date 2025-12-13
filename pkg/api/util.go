// pkg/api/utils.go
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("Ошибка при отправке JSON: %v", err)
	}
}

func sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	writeJSON(w, map[string]string{"error": message})
}

// pkg/api/utils.go

func isValidRepeat(repeat string) bool {
	repeat = strings.TrimSpace(repeat)
	if repeat == "" || repeat == "y" {
		return true
	}
	if strings.HasPrefix(repeat, "d ") {
		parts := strings.Fields(repeat)
		if len(parts) != 2 || parts[0] != "d" {
			return false
		}
		n, err := strconv.Atoi(parts[1])
		return err == nil && n > 0 && n <= 366
	}
	return false
}

func processDate(dateStr, repeat string, now time.Time) (string, error) {
	dateStr = strings.TrimSpace(dateStr)
	repeat = strings.TrimSpace(repeat)

	// Обработка "today" и пустой даты
	if dateStr == "" || dateStr == "today" {
		return now.Format(DateLayout), nil
	}

	// Парсим дату
	date, err := time.ParseInLocation(DateLayout, dateStr, time.UTC)
	if err != nil {
		return "", errors.New("некорректный формат даты")
	}
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	// Проверяем, валиден ли repeat
	if repeat != "" && !isValidRepeat(repeat) {
		return "", errors.New("неподдерживаемое правило повтора")
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if date.Before(today) {
		if repeat != "" {
			nextDate, err := NextDate(now, dateStr, repeat)
			if err != nil {
				return "", err
			}
			return nextDate, nil
		} else {
			return today.Format(DateLayout), nil
		}
	}

	return date.Format(DateLayout), nil
}
