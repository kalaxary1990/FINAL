// pkg/db/deletetask.go
package db

import (
	"fmt"
	"strconv"
)

func DeleteTask(id string) error {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("некорректный идентификатор задачи")
	}

	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := DB.Exec(query, taskID)
	if err != nil {
		return fmt.Errorf("ошибка при удалении задачи: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке удалённых строк: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}
