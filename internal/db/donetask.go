package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"gp-13sprint/pkg/api"
)

func (d *Store) DoneTask(task *Task) error {
	if task.Repeat == "" {
		id, err := strconv.Atoi(task.ID)
		if err != nil {
			return fmt.Errorf("failed to convert task id: %w", err)
		}

		err = d.DeleteTask(id)
		if err != nil {
			return fmt.Errorf("failed to delete task from database: %w", err)
		}
		return nil
	}

	nextDate, err := api.NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		return fmt.Errorf("failed to calculate next task date: %w", err)
	}

	_, err = d.DB.Exec("UPDATE scheduler SET date = :date WHERE id = :id",
		sql.Named("date", nextDate),
		sql.Named("id", task.ID))

	if err != nil {
		return fmt.Errorf("failed to update task repeat date: %w", err)
	}
	return nil
}
