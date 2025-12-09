// pkg/db/tasks.go
package db

import (
	"fmt"
	"strconv"
	"time"
)

const DateLayout = "20060102"

// Tasks возвращает до limit задач, отсортированных по дате (по возрастанию)
func Tasks(limit int) ([]*Task, error) {
	query := `SELECT id, date, title, COALESCE(comment, ''), COALESCE(repeat, '') FROM scheduler ORDER BY date ASC LIMIT ?`

	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var task Task
		var id int64
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения строки: %w", err)
		}

		// Проверка на пустую дату
		if task.Date == "" {
			task.Date = time.Now().In(time.UTC).Format(DateLayout)
		}

		task.ID = strconv.FormatInt(id, 10) // int64 → string
		tasks = append(tasks, &task)
	}

	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}
