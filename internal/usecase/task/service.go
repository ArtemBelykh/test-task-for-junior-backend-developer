package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	recurrence, err := parseRecurrence(normalized.Recurrence)
	if err != nil {
		return nil, err
	}

	now := s.now()
	return s.repo.Create(ctx, &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  recurrence,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	recurrence, err := parseRecurrence(normalized.Recurrence)
	if err != nil {
		return nil, err
	}

	return s.repo.Update(ctx, &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  recurrence,
		UpdatedAt:   s.now(),
	})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := validateID(id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, date *time.Time) ([]taskdomain.Task, error) {
	return s.repo.List(ctx, date)
}

// валидация

func validateID(id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return nil
}

// normalizeTaskFields трmmит пробелы и проверяет что title не пустой.
// Общая логика для Create и Update.
func normalizeTaskFields(title, description string) (string, string, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" {
		return "", "", fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	return title, description, nil
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	var err error
	input.Title, input.Description, err = normalizeTaskFields(input.Title, input.Description)
	if err != nil {
		return CreateInput{}, err
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}
	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	var err error
	input.Title, input.Description, err = normalizeTaskFields(input.Title, input.Description)
	if err != nil {
		return UpdateInput{}, err
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

// parseRecurrence преобразует RecurrenceInput в доменный Recurrence.
// Возвращает nil, nil если input == nil.
func parseRecurrence(input *RecurrenceInput) (*taskdomain.Recurrence, error) {
	if input == nil {
		return nil, nil
	}

	rType := taskdomain.RecurrenceType(input.Type)
	if !rType.Valid() {
		return nil, fmt.Errorf("%w: invalid recurrence type %q", ErrInvalidInput, input.Type)
	}

	r := &taskdomain.Recurrence{Type: rType}

	switch rType {
	case taskdomain.RecurrenceDaily:
		if input.IntervalDays <= 0 {
			return nil, fmt.Errorf("%w: interval_days must be positive for daily recurrence", ErrInvalidInput)
		}
		if input.StartDate == "" {
			return nil, fmt.Errorf("%w: start_date is required for daily recurrence", ErrInvalidInput)
		}
		start, err := parseDate(input.StartDate)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid start_date: %s", ErrInvalidInput, err)
		}
		r.IntervalDays = input.IntervalDays
		r.StartDate = start

	case taskdomain.RecurrenceMonthly:
		if input.DayOfMonth < 1 || input.DayOfMonth > 30 {
			return nil, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
		r.DayOfMonth = input.DayOfMonth

	case taskdomain.RecurrenceSpecificDates:
		if len(input.SpecificDates) == 0 {
			return nil, fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}
		dates := make([]time.Time, 0, len(input.SpecificDates))
		for _, ds := range input.SpecificDates {
			d, err := parseDate(ds)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid date %q in specific_dates: %s", ErrInvalidInput, ds, err)
			}
			dates = append(dates, d)
		}
		r.SpecificDates = dates

	case taskdomain.RecurrenceEvenOdd:
		if input.Parity != "even" && input.Parity != "odd" {
			return nil, fmt.Errorf("%w: parity must be 'even' or 'odd'", ErrInvalidInput)
		}
		r.Parity = input.Parity
	}

	return r, nil
}

func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}
