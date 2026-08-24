package db

import (
	"database/sql"
	"fmt"
)

func (d *Store) DeleteTask(id int) error {
	res, err := d.DB.Exec("DELETE FROM scheduler WHERE id = :id", sql.Named("id", id))
	if err != nil {
		return fmt.Errorf("failed to delete task from database: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get deleted rows count: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}
