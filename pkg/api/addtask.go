package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go_final_project/pkg/db"
)

// taskRequest — структура входного JSON
type taskRequest struct {
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// addTaskHandler обрабатывает POST /api/task
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req taskRequest

	// Декодируем JSON
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	// Валидация: title обязателен
	if strings.TrimSpace(req.Title) == "" {
		sendError(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	// Обработка даты
	now := time.Now().In(time.UTC)
	date, err := processDate(req.Date, req.Repeat, now)
	if err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Формируем задачу для вставки
	task := db.Task{
		Date:    date,
		Title:   req.Title,
		Comment: req.Comment,
		Repeat:  req.Repeat,
	}

	// Добавляем в БД
	id, err := db.AddTask(task)
	if err != nil {
		sendError(w, "ошибка при добавлении задачи в базу", http.StatusInternalServerError)
		return
	}

	// Устанавливаем заголовок и возвращаем ID как строку
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"id": strconv.FormatInt(id, 10)})
}

// sendError — возвращает JSON-ошибку
func sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// processDate возвращает корректную дату для задачи
func processDate(dateStr, repeat string, now time.Time) (string, error) {
	// Если дата не указана — сегодня
	if strings.TrimSpace(dateStr) == "" {
		return now.Format(DateLayout), nil
	}

	// Парсим дату
	date, err := time.ParseInLocation(DateLayout, dateStr, time.UTC)
	if err != nil {
		return "", errors.New("некорректный формат даты")
	}

	// Приводим к началу дня
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	// Если есть правило повторения — вычисляем следующую дату, используя dateStr как базовую
	if strings.TrimSpace(repeat) != "" {
		next, err := NextDate(now, dateStr, repeat)
		if err != nil {
			return "", err
		}
		return next, nil
	}

	// Если нет repeat — и дата в прошлом — возвращаем ошибку
	if date.Before(now) {
		return "", errors.New("дата задачи не может быть в прошлом")
	}

	// Если дата сегодня — ставим сегодня
	if date.Equal(now) {
		return now.Format(DateLayout), nil
	}

	// Дата в будущем и нет repeat — оставляем как есть
	return dateStr, nil
}
