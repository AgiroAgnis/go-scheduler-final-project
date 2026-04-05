package api

import (
	"net/http"

	"github.com/agiroagnis/go-scheduler-final-project/pkg/db"
)

// TasksResp - структура ответа для списка задач
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler обработчик GET /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	// Получаем параметр поиска
	search := r.FormValue("search")

	// Получаем задачи из БД (максимум 50)
	tasks, err := db.Tasks(50, search)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
