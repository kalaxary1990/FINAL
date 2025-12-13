// pkg/db/updatetask.go
package db

import (
	"fmt"
	"strconv"
)

func UpdateTask(task *Task) error {
	taskID, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("некорректный идентификатор задачи")
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, taskID)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении задачи: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке изменённых строк: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}
