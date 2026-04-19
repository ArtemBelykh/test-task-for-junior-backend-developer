package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// recurrenceDTO JSON-представление настроек периодичности.
// Используется и для входящих запросов, и для исходящих ответов.
type recurrenceDTO struct {
	Type string `json:"type"`

	// Для daily
	IntervalDays int    `json:"interval_days,omitempty"`
	StartDate    string `json:"start_date,omitempty"`

	// Для monthly
	DayOfMonth int `json:"day_of_month,omitempty"`

	// Для specific_dates
	SpecificDates []string `json:"specific_dates,omitempty"`

	// Для even_odd
	Parity string `json:"parity,omitempty"`
}

// taskMutationDTO тело запроса для создания и обновления задачи.
// Recurrence опциональное если не передать, задача будет разовой.
type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

// taskDTO тело ответа при получении задачи.
type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

// newTaskDTO преобразует доменную модель Task в DTO для JSON-ответа.
func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if task.Recurrence != nil {
		dto.Recurrence = recurrenceDomainToDTO(task.Recurrence)
	}

	return dto
}

// recurrenceDomainToDTO преобразует доменный Recurrence в DTO для ответа.
func recurrenceDomainToDTO(r *taskdomain.Recurrence) *recurrenceDTO {
	dto := &recurrenceDTO{
		Type: string(r.Type),
	}

	switch r.Type {
	case taskdomain.RecurrenceDaily:
		dto.IntervalDays = r.IntervalDays
		dto.StartDate = r.StartDate.Format("2006-01-02")

	case taskdomain.RecurrenceMonthly:
		dto.DayOfMonth = r.DayOfMonth

	case taskdomain.RecurrenceSpecificDates:
		dates := make([]string, 0, len(r.SpecificDates))
		for _, d := range r.SpecificDates {
			dates = append(dates, d.Format("2006-01-02"))
		}
		dto.SpecificDates = dates

	case taskdomain.RecurrenceEvenOdd:
		dto.Parity = r.Parity
	}

	return dto
}

// преобразует DTO из запроса в usecase-input.
func recurrenceDTOToInput(dto *recurrenceDTO) *taskusecase.RecurrenceInput {
	if dto == nil {
		return nil
	}
	return &taskusecase.RecurrenceInput{
		Type:          dto.Type,
		IntervalDays:  dto.IntervalDays,
		StartDate:     dto.StartDate,
		DayOfMonth:    dto.DayOfMonth,
		SpecificDates: dto.SpecificDates,
		Parity:        dto.Parity,
	}
}
