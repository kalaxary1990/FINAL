// pkg/api/tasks.go
package api

import (
	"encoding/json"
	"log"
	"net/http"

	"go_final_project/pkg/db"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	limit := 50
	search := r.FormValue("search")

	// ✅ УДАЛЁН ЛОГ: log.Printf("📋 tasksHandler: limit=%d, search=%q", limit, search)

	tasks, err := db.Tasks(limit, search)
	if err != nil {
		log.Printf("❌ Ошибка при получении задач: %v", err)
		sendError(w, "ошибка при получении задач", http.StatusInternalServerError)
		return
	}

	// ✅ УДАЛЁН ЛОГ: log.Printf("✅ Найдено задач: %d", len(tasks))

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string][]*db.Task{"tasks": tasks}); err != nil {
		log.Printf("❌ Ошибка при кодировании JSON: %v", err)
	}
}
