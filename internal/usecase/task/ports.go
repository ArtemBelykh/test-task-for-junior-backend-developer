package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, date *time.Time) ([]taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, date *time.Time) ([]taskdomain.Task, error)
}

// RecurrenceInput входные данные для настройки периодичности.
// Поля заполняются в зависимости от Type.
type RecurrenceInput struct {
	Type string `json:"type"`

	// Для daily
	IntervalDays int    `json:"interval_days"`
	StartDate    string `json:"start_date"` // формат: YYYY-MM-DD

	// Для monthly
	DayOfMonth int `json:"day_of_month"`

	// Для specific_dates: список дат в формате YYYY-MM-DD
	SpecificDates []string `json:"specific_dates"`

	// Для even_odd: "even" или "odd"
	Parity string `json:"parity"`
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  *RecurrenceInput // nil = разовая задача
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  *RecurrenceInput // nil = убрать периодичность
}
