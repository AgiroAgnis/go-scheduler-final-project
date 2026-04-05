package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/agiroagnis/go-scheduler-final-project/pkg/db"
)

// Функция writeJSON отправляет JSON-ответ с правильными заголовками
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	if data == nil {
		return
	}

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Если не удалось закодировать ответ, возвращаем 500
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
	}
}

// Функция checkDate валидирует и корректирует дату задачи
func checkDate(task *db.Task) error {
	now := time.Now()
	dateFormat := DateFormat // "20060102"

	// Если дата пустая берём текущую
	if task.Date == "" {
		task.Date = now.Format(dateFormat)
		return nil
	}

	// Парс даты для проверки
	parseDate, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format: expected YYYYMMDD")
	}

	// Если указано правило повторения, валидируем его и вычисляем следующую дату
	if task.Repeat != "" {
		// Сначала проверяем корректность правила
		_, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("invalid repeat rule: %w", err)
		}
		// Если дата задачи в прошлом (now > parseDate), вычисляем следующую дату
		if afterNow(now, parseDate) {
			next, _ := NextDate(now, task.Date, task.Repeat)
			task.Date = next
		}
		return nil
	}

	// Если правила нет и дата в прошлом, заменяем на текущую
	if !afterNow(parseDate, now) {
		task.Date = now.Format(dateFormat)
	}

	return nil
}
