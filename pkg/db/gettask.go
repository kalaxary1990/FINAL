// pkg/db/gettask.go
package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

func GetTask(id string) (*Task, error) {
	var idInt int64
	var task Task
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	err := DB.QueryRow(query, id).Scan(&idInt, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("задача не найдена")
	}
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении задачи: %w", err)
	}

	task.ID = strconv.FormatInt(idInt, 10)
	return &task, nil
}
