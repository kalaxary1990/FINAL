// pkg/api/donetask.go
package api

import (
	"log"
	"net/http"
	"time"

	"go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		sendError(w, "не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		sendError(w, err.Error(), http.StatusNotFound)
		return
	}

	log.Printf("✅ doneTaskHandler: обработка задачи id=%s, date=%s, repeat=%q", task.ID, task.Date, task.Repeat)

	if task.Repeat == "" {
		log.Printf("🗑️ Удаляем задачу (нет repeat)")
		if err := db.DeleteTask(id); err != nil {
			sendError(w, "ошибка при удалении задачи", http.StatusInternalServerError)
			return
		}
	} else {
		now := time.Now().In(time.UTC)
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			log.Printf("❌ NextDate ошибка: %v", err)
			sendError(w, err.Error(), http.StatusBadRequest)
			return
		}

		log.Printf("🔁 Обновляем дату: %s → %s", task.Date, nextDate)
		if err := db.UpdateDate(nextDate, id); err != nil {
			sendError(w, "ошибка при обновлении даты задачи", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	writeJSON(w, map[string]interface{}{})
}
