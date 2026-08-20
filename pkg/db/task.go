package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID      int64  `db:"id" json:"id"`
	Date    string `db:"date" json:"date"`
	Title   string `db:"title" json:"title"`
	Comment string `db:"comment" json:"comment"`
	Repeat  string `db:"repeat" json:"repeat"`
}

func AddTask(date, title, comment, repeat string) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := DB.Exec(query, date, title, comment, repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка при выполнении INSERT: %w", err)
	}

	// Получаем автоматически сгенерированный ID
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("не удалось получить LastInsertId: %w", err)
	}

	return id, nil
}

func DeleteTask(id string) error {
	res, err := DB.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("Задача не найдена")
	}
	return nil
}

func UpdateDate(next string, id string) error {
	res, err := DB.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("Задача не найдена")
	}
	return nil
}

func GetTask(id string) (Task, error) {
	var t Task
	var commentNull, repeatNull sql.NullString

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	err := DB.QueryRow(query, id).Scan(&t.ID, &t.Date, &t.Title, &commentNull, &repeatNull)

	if err == sql.ErrNoRows {
		return t, errors.New("Задача не найдена")
	}

	if err != nil {
		return t, err
	}

	if commentNull.Valid {
		t.Comment = commentNull.String
	}

	if repeatNull.Valid {
		t.Repeat = repeatNull.String
	}

	return t, nil
}

func Search(limit int, search string) ([]*Task, error) {
	search = strings.TrimSpace(search)

	baseQuery := `SELECT id, date, title, comment, repeat FROM scheduler`
	var query string
	var args []any

	if search == "" {
		query = baseQuery + ` ORDER BY date ASC LIMIT ?`
		args = append(args, limit)
	}

	if search != "" {
		if _, err := strconv.ParseInt(search, 10, 64); err == nil {
			query = baseQuery + ` WHERE id = ?`
			args = append(args, search)
		}
	}

	if query == "" {
		isDateLike := strings.ContainsAny(search, ".-")

		if searchDate, parseErr := time.Parse("02.01.2006", search); parseErr == nil {
			formattedDate := searchDate.Format("20060102")
			query = baseQuery + ` WHERE date = ? ORDER BY date ASC LIMIT ?`
			args = append(args, formattedDate, limit)
		}

		if query == "" && isDateLike {
			return []*Task{}, nil
		}

		if query == "" {
			query = baseQuery + ` WHERE title LIKE ? OR comment LIKE ? ORDER BY date ASC LIMIT ?`
			searchPattern := "%" + search + "%"
			args = append(args, searchPattern, searchPattern, limit)
		}
	}

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)

	for rows.Next() {
		var t Task
		var commentNull, repeatNull sql.NullString

		err := rows.Scan(&t.ID, &t.Date, &t.Title, &commentNull, &repeatNull)
		if err != nil {
			return nil, err
		}

		if commentNull.Valid {
			t.Comment = commentNull.String
		}
		if repeatNull.Valid {
			t.Repeat = repeatNull.String
		}

		tasks = append(tasks, &t)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
