// pkg/db/updatedate.go
package db

import (
	"fmt"
	"strconv"
)

func UpdateDate(date, id string) error {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("некорректный идентификатор задачи")
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := DB.Exec(query, date, taskID)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении даты: %w", err)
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
