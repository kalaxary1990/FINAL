// pkg/api/api.go
package api

import (
	"net/http"
	"time"
)

// Init регистрирует все API-обработчики
func Init() {
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/task", addTaskHandler) // ← добавь эту строку
	http.HandleFunc("/api/tasks", tasksHandler)
}

// nextDateHandler обрабатывает запросы к /api/nextdate
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем параметры из URL
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	// Если now не указан — используем текущую дату
	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		parsed, err := time.Parse(DateLayout, nowStr)
		if err != nil {
			http.Error(w, "некорректный формат параметра now", http.StatusBadRequest)
			return
		}
		now = parsed
	}

	// Усекаем время до дня, сохраняя локальную зону
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Вызываем функцию вычисления следующей даты
	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Возвращаем результат
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(nextDate))
}
