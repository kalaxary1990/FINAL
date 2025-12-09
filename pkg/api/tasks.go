// pkg/api/tasks.go
package api

import (
	"encoding/json"
	"net/http"

	"go_final_project/pkg/db"
)

// tasksHandler обрабатывает GET /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	const maxTasks = 50
	tasks, err := db.Tasks(maxTasks)
	if err != nil {
		sendError(w, "ошибка при получении задач", http.StatusInternalServerError)
		return
	}

	// Если tasks == nil, заменяем на пустой срез
	if tasks == nil {
		tasks = []*db.Task{}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string][]*db.Task{
		"tasks": tasks,
	})
}
