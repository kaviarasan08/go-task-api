package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go_task_api/internal/model"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

func (r *TaskRepository) CreateTask(ctx context.Context, userId int64, title string, description string) (*model.Task, error) {
	var task model.Task

	query := `
		INSERT INTO tasks(title, description, user_id) 
		VALUES($1, $2, $3)
		RETURNING id, title, description, completed, user_id, created_at,updated_at
	`

	err := r.db.QueryRowContext(ctx, query, title, description, userId).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.UserId,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &task, err

}

func (r *TaskRepository) GetAllTasks(ctx context.Context, userId int64, limit, offset int, search string, completed *bool) ([]model.Task, error) {
	// var tasks []model.Task
	tasks := make([]model.Task, 0)
	args := []any{userId}

	// query := `
	//     SELECT id, title, COALESCE(description, ''), completed, created_at, updated_at, user_id
	//     FROM tasks
	// 	WHERE user_id=$1
	// 	AND title ILIKE '%' || $4 || '%'
	// 	ORDER BY created_at DESC
	// 	LIMIT $2
	// 	OFFSET $3
	// `
	query := `
        SELECT id, title, COALESCE(description, ''), completed, created_at, updated_at, user_id
        FROM tasks 
		WHERE user_id=$1
    `

	if search != "" {
		args = append(args, "%"+search+"%")
		query += fmt.Sprintf(" AND title ILIKE $%d", len(args))
	}

	if completed != nil {
		args = append(args, *completed)
		query += fmt.Sprintf(" And completed = $%d", len(args))
	}

	query += " ORDER BY created_at DESC"

	args = append(args, limit)
	query += fmt.Sprintf(" LIMIT $%d", len(args))

	args = append(args, offset)
	query += fmt.Sprintf(" OFFSET $%d", len(args))

	// log.Println("Generated SQL Query:", query)
	// log.Printf("SQL Arguments: %#v\n", args)

	rows, err := r.db.QueryContext(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var task model.Task

		err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Completed, &task.CreatedAt, &task.UpdatedAt, &task.UserId)

		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// fmt.Println("DB Status: ", r.db.Stats())
	// fmt.Printf("DB Status: %+v\n", r.db.Stats())
	// stats := r.db.Stats()

	// fmt.Println("========== Database Pool Status ==========")
	// fmt.Printf("Max Open Connections : %d\n", stats.MaxOpenConnections)
	// fmt.Printf("Open Connections     : %d\n", stats.OpenConnections)
	// fmt.Printf("Connections In Use   : %d\n", stats.InUse)
	// fmt.Printf("Idle Connections     : %d\n", stats.Idle)
	// fmt.Printf("Wait Count           : %d\n", stats.WaitCount)
	// fmt.Printf("Wait Duration        : %v\n", stats.WaitDuration)
	// fmt.Printf("Max Idle Closed      : %d\n", stats.MaxIdleClosed)
	// fmt.Printf("Max Idle Time Closed : %d\n", stats.MaxIdleTimeClosed)
	// fmt.Printf("Max Lifetime Closed  : %d\n", stats.MaxLifetimeClosed)
	// fmt.Println("==========================================")

	return tasks, nil

}

func (r *TaskRepository) GetTaskById(ctx context.Context, id int, userId int64) (*model.Task, error) {
	var task model.Task

	query := `
	SELECT id, title, COALESCE(description, ''), completed, created_at, updated_at, user_id
	FROM TASKS 
	WHERE id = $1 AND user_id = $2
	`

	err := r.db.QueryRowContext(ctx, query, id, userId).Scan(&task.ID, &task.Title, &task.Description, &task.Completed, &task.CreatedAt, &task.CreatedAt, &task.UserId)

	if err != nil {
		return nil, err
	}

	return &task, nil

}

func (r *TaskRepository) DeleteTaskById(ctx context.Context, id int, userId int64) (string, error) {

	query := `
		DELETE FROM tasks WHERE id = $1 AND user_id = $2
	`

	result, err := r.db.ExecContext(ctx, query, id, userId)

	if err != nil {
		return "", err
	}

	rowsAffected, err := result.RowsAffected()

	if errors.Is(sql.ErrNoRows, err) {
		return "", fmt.Errorf("No Task in the required id")
	}
	if err != nil {
		return "", err
	}

	if rowsAffected == 0 {
		return "", sql.ErrNoRows
	}

	return "Deleted successfully", nil
}

func (r *TaskRepository) UpdateTaskById(ctx context.Context, task model.Task, userId int64) (string, error) {

	query := `
		UPDATE tasks 
		SET title = $1,
		description = $2,
		completed = $3,
		updated_at = CURRENT_TIMESTAMP
		WHERE id = $4 AND user_id = $5
	`

	result, err := r.db.ExecContext(ctx, query, task.Title, task.Description, task.Completed, task.ID, userId)
	if err != nil {
		return "", err
	}

	// if errors.Is(sql.ErrNoRows)

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return "", err
	}

	if rowsAffected == 0 {
		return "", sql.ErrNoRows
	}

	return "Updated successfully", nil
}
