package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gp-13sprint/pkg/api"
)

const CountLimit = 50

func (d *Store) GetTasks(searchValue string) ([]Task, error) {
	var (
		result []Task
		rows   *sql.Rows
		err    error
	)

	switch {
	case searchValue == "":
		rows, err = d.DB.Query("SELECT id, date, title, comment, repeat FROM scheduler order by date limit :count",
			sql.Named("count", CountLimit))

	case searchValue != "":
		if searchDate, err := time.Parse("02.01.2006", searchValue); err == nil {
			rows, err = d.DB.Query("SELECT id, date, title, comment, repeat FROM scheduler where date = :date order by date limit :count",
				sql.Named("date", searchDate.Format(api.Layout)),
				sql.Named("count", CountLimit))
		} else {
			rows, err = d.DB.Query(`SELECT id, date, title, comment, repeat FROM scheduler where title like :value or comment like :value order by date limit :count`,
				sql.Named("value", `%`+searchValue+`%`),
				sql.Named("count", CountLimit))
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to read tasks from database: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		t := Task{}
		err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task row: %w", err)
		}
		result = append(result, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed during row iteration: %w", err)
	}

	return result, nil
}

func (d *Store) GetTaskByID(id int) (*Task, error) {
	row := d.DB.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler where id = :id", sql.Named("id", id))

	t := &Task{}
	err := row.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return t, fmt.Errorf("failed to read task from database: %w", err)
	}

	return t, nil
}
