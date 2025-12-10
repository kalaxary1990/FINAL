// pkg/api/deletetask.go
package api

import (
	"log"
	"net/http"

	"go_final_project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		sendError(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		sendError(w, "не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	log.Printf("🗑️ deleteTaskHandler: удаляем задачу id=%s", id)

	if err := db.DeleteTask(id); err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	writeJSON(w, map[string]interface{}{})
}
