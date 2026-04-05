package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/agiroagnis/go-scheduler-final-project/pkg/db"
)

// getTaskHandler обработчик GET /api/task?id=<N>
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// editTaskHandler обработчик PUT /api/task
func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Десериализация JSON-запроса
	// При невалидном ID (пустая строка, не число) json.Decode вернёт ошибку
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	// Проверка что ID > 0 (ноль означает отсутствие/невалидный ID)
	if task.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	// Валидация заголовка
	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	// Валидация даты и правила повторения
	if err := checkDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	// Обновляем задачу в БД
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	// Возвращаем пустой JSON
	writeJSON(w, http.StatusOK, map[string]string{})
}
