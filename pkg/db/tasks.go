// pkg/db/tasks.go
package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

func Tasks(limit int, search string) ([]*Task, error) {
	var rows *sql.Rows
	var err error

	baseQuery := `SELECT id, date, title, comment, repeat FROM scheduler`
	if search != "" {
		search = "%" + search + "%"
		query := baseQuery + ` WHERE title LIKE ? OR comment LIKE ? ORDER BY date ASC LIMIT ?`
		rows, err = DB.Query(query, search, search, limit)
	} else {
		query := baseQuery + ` ORDER BY date ASC LIMIT ?`
		rows, err = DB.Query(query, limit)
	}

	if err != nil {
		return nil, fmt.Errorf("ошибка при выполнении запроса: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var idInt int64
		var task Task
		if err := rows.Scan(&idInt, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, fmt.Errorf("ошибка при сканировании строки: %w", err)
		}
		task.ID = strconv.FormatInt(idInt, 10)
		tasks = append(tasks, &task)
	}

	return tasks, nil
}
