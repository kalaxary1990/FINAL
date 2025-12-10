// pkg/api/utils.go
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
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

func processDate(dateStr, repeat string, now time.Time) (string, error) {
	dateStr = strings.TrimSpace(dateStr)
	repeat = strings.TrimSpace(repeat)

	if dateStr == "" {
		return now.Format(DateLayout), nil
	}

	date, err := time.ParseInLocation(DateLayout, dateStr, time.UTC)
	if err != nil {
		return "", err
	}
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	if repeat == "" {
		if date.Before(now) {
			return "", errors.New("дата задачи не может быть в прошлом")
		}
		return dateStr, nil
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		return "", err
	}

	return next, nil
}
