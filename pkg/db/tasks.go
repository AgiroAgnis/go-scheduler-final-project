package db

import (
	"fmt"
	"time"
)

// Функция Tasks возвращает список задач, отсортированных по дате, с ограничением limit.
// Если search не пустой:
//   - Если search в формате 02.01.2006 - поиск по точной дате
//   - Иначе - поиск по подстроке в title или comment
func Tasks(limit int, search string) ([]*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	var rows interface {
		Next() bool
		Scan(dest ...interface{}) error
		Close() error
		Err() error
	}

	var err error

	if search == "" {
		// Без поиска - возвращаем все задачи
		rows, err = DB.Query(
			`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`,
			limit,
		)
	} else {
		// Пробуем распознать дату в формате 02.01.2006
		if t, parseErr := time.Parse("02.01.2006", search); parseErr == nil {
			// Поиск по дате
			dateStr := t.Format("20060102")
			rows, err = DB.Query(
				`SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?`,
				dateStr, limit,
			)
		} else {
			// Поиск по подстроке в заголовке или комментарии
			likePattern := "%" + search + "%"
			rows, err = DB.Query(
				`SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`,
				likePattern, likePattern, limit,
			)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to query tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, fmt.Errorf("failed to scan task row: %w", err)
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	// Если задач нет, возвращаем пустой слайс, а не nil
	if tasks == nil {
		tasks = make([]*Task, 0)
	}

	return tasks, nil
}
