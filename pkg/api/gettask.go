package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"go_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		sendError(w, "не указан идентификатор", http.StatusBadRequest)
		return
	}

	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		sendError(w, "некорректный идентификатор задачи", http.StatusBadRequest)
		return
	}

	log.Printf("🔍 getTaskHandler: запрашиваем задачу id=%s", id)

	task, err := db.GetTask(id)
	if err != nil {
		sendError(w, "задача не найдена", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("❌ Ошибка при кодировании JSON: %v", err)
	}
}
