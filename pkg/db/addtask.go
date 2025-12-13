// pkg/db/addtask.go
package db

import (
	"fmt"
)

func AddTask(task Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	result, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка при вставке задачи: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("ошибка при проверке вставленных строк: %w", err)
	}
	if rowsAffected == 0 {
		return 0, fmt.Errorf("не удалось добавить задачу: ни одной строки не вставлено")
	}

	return result.LastInsertId()
}
