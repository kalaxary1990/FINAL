// pkg/db/addtask.go
package db

import (
	"fmt"
)

// AddTask добавляет задачу в таблицу scheduler и возвращает ID
func AddTask(task Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	result, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка при вставке задачи: %w", err)
	}

	return result.LastInsertId()
}
