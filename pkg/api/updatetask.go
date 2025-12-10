// pkg/api/updatetask.go
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"go_final_project/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req db.Task
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Repeat = strings.TrimSpace(req.Repeat)
	req.Comment = strings.TrimSpace(req.Comment)

	if req.ID == "" {
		sendError(w, "не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		sendError(w, "не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	now := time.Now().In(time.UTC)
	date, err := processDate(req.Date, req.Repeat, now)
	if err != nil {
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	req.Date = date

	log.Printf("🔄 Обновляем задачу: id=%s, date=%s, title=%q, repeat=%q", req.ID, req.Date, req.Title, req.Repeat)

	if err := db.UpdateTask(&req); err != nil {
		sendError(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	writeJSON(w, map[string]interface{}{})
}
