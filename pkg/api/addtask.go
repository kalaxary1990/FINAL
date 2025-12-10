// pkg/api/addtask.go
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go_final_project/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req db.Task
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Repeat = strings.TrimSpace(req.Repeat)
	req.Comment = strings.TrimSpace(req.Comment)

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

	id, err := db.AddTask(req)
	if err != nil {
		sendError(w, "ошибка при добавлении задачи", http.StatusInternalServerError)
		return
	}

	idStr := strconv.FormatInt(id, 10)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{"id": idStr}); err != nil {
		log.Printf("Ошибка при отправке JSON: %v", err)
		return
	}
}
