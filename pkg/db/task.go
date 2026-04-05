package db

import (
	"fmt"
	"strconv"
)

// Task представляет задачу для работы с БД и API
type Task struct {
	ID      int64  `json:"id,string" db:"id"`
	Date    string `json:"date" db:"date"`
	Title   string `json:"title" db:"title"`
	Comment string `json:"comment,omitempty" db:"comment"`
	Repeat  string `json:"repeat,omitempty" db:"repeat"`
}

// Функция AddTask добавляет задачу в таблицу scheduler и возвращает ID новой записи
func AddTask(task *Task) (int64, error) {
	if DB == nil {
		return 0, fmt.Errorf("database not initialized")
	}

	query := `INSERT INTO scheduler (date, title, comment, repeat)
		 	  VALUES (?, ?, ?, ?)`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("failed to insert task: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return id, nil
}

// Функция GetTaskById получает задачу по ID
func GetTaskById(id int64) (*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`

	var task Task
	err := DB.QueryRow(query, id).Scan(
		&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return &task, nil
}

// Функция GetTask получает задачу по строковому ID
func GetTask(id string) (*Task, error) {
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("неверный идентификатор")
	}

	task, err := GetTaskById(idInt)
	if err != nil {
		return nil, fmt.Errorf("Задача не найдена")
	}

	return task, nil
}

// Функция UpdateTask обновляет задачу в таблице scheduler
func UpdateTask(task *Task) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}

// Функция DeleteTask удаляет задачу из таблицы scheduler по ID
func DeleteTask(id string) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный идентификатор")
	}

	res, err := DB.Exec(`DELETE FROM scheduler WHERE id = ?`, idInt)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}

// Функция UpdateDate обновляет только дату задачи
func UpdateDate(next string, id string) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный идентификатор")
	}

	res, err := DB.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next, idInt)
	if err != nil {
		return fmt.Errorf("failed to update date: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}
