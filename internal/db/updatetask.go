package db

import (
	"database/sql"
	"fmt"
)

func (d *Store) UpdateTask(task *Task) error {
	res, err := d.DB.Exec(`UPDATE scheduler SET date = :date, title = :title, comment = :comment, repeat = :repeat 
								WHERE id = :id`,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID),
	)
	if err != nil {
		return fmt.Errorf("failed to update task in database: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get updated rows count: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}
