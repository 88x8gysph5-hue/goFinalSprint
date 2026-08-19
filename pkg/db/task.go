package db

import (
	"database/sql"
	"errors"
	"strconv"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment,omitempty"`
	Repeat  string `json:"repeat"`
}

const (
	TimeSearchFormat        = "02.01.2006"
	TimeFormat       string = "20060102"
)

var (
	ErrTaskNotFound = errors.New("task not found")
)

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) 
          VALUES (:date, :title, :comment, :repeat)`
	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func Tasks(limit int) ([]*Task, error) {
	query := `SELECT * FROM scheduler ORDER BY Date LIMIT :limit`

	rows, err := db.Query(query, sql.Named("limit", limit))
	if err != nil {
		return []*Task{}, err
	}
	defer rows.Close()
	var tasks = make([]*Task, 0, limit)
	for rows.Next() {
		p := new(Task)
		err = rows.Scan(&p.ID, &p.Date, &p.Title, &p.Comment, &p.Repeat)
		if err != nil {
			return []*Task{}, err
		}
		tasks = append(tasks, p)
	}
	if err = rows.Err(); err != nil {
		return []*Task{}, err
	}
	return tasks, nil

}

func TasksSearch(search string, limit int) ([]*Task, error) {
	query := `SELECT * FROM scheduler 
              WHERE title LIKE :search OR comment LIKE :search 
              ORDER BY date LIMIT :limit`
	searchPattern := "%" + search + "%"
	rows, err := db.Query(query,
		sql.Named("search", searchPattern),
		sql.Named("limit", limit),
	)
	if err != nil {
		return []*Task{}, err
	}
	defer rows.Close()
	tasks := make([]*Task, 0, limit)
	for rows.Next() {
		p := new(Task)
		err = rows.Scan(&p.ID, &p.Date, &p.Title, &p.Comment, &p.Repeat)
		if err != nil {
			return []*Task{}, err
		}
		tasks = append(tasks, p)
	}
	if err = rows.Err(); err != nil {
		return []*Task{}, err
	}
	return tasks, nil
}

func TasksDataSearch(search string, limit int) ([]*Task, error) {
	date, err := time.Parse(TimeSearchFormat, search)
	if err != nil {
		return []*Task{}, err
	}
	dateStr := date.Format(TimeFormat)

	query := `SELECT * FROM scheduler 
              WHERE date = :date 
              ORDER BY date LIMIT :limit`

	rows, err := db.Query(query,
		sql.Named("date", dateStr),
		sql.Named("limit", limit),
	)
	if err != nil {
		return []*Task{}, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0, limit)
	for rows.Next() {
		p := new(Task)
		err = rows.Scan(&p.ID, &p.Date, &p.Title, &p.Comment, &p.Repeat)
		if err != nil {
			return []*Task{}, err
		}
		tasks = append(tasks, p)
	}
	if err = rows.Err(); err != nil {
		return []*Task{}, err
	}
	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	idInt, err := strconv.Atoi(id)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM scheduler WHERE id=:id`
	var task *Task = new(Task)
	err = db.QueryRow(query, sql.Named("id", idInt)).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return task, nil
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = :date, title = :title, comment = :comment, repeat = :repeat WHERE id = :id`
	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID),
	)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func DoneTask(task *Task) error {
	query := `UPDATE scheduler SET date = :date WHERE id = :id`
	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("id", task.ID),
	)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil

}

func DeleteTask(idstr string) error {
	id, err := strconv.Atoi(idstr)
	if err != nil {
		return err
	}
	query := `DELETE FROM scheduler WHERE id = :id`
	res, err := db.Exec(query, sql.Named("id", id))
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil
}
