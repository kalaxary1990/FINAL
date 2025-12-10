// pkg/api/tasks.go
package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	limit := 50
	search := r.FormValue("search")

	tasks, err := db.Tasks(limit, search)
	if err != nil {
		sendError(w, "ошибка при получении задач", http.StatusInternalServerError)
		return
	}

	if search != "" {
		writeJSON(w, map[string][]*db.Task{"tasks": tasks})
		return
	}

	writeJSON(w, tasks)
}
