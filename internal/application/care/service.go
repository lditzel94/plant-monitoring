package care

import (
	"context"
	"fmt"

	"github.com/lditzel94/plant-monitoring/internal/domain/care"
	"github.com/lditzel94/plant-monitoring/pkg/clock"
	"github.com/lditzel94/plant-monitoring/pkg/uuid"
)

type Service struct {
	eventRepo    care.Repository
	scheduleRepo care.ScheduleRepository
	uuidGen      uuid.Generator
	clock        clock.Clock
}

func NewService(eventRepo care.Repository, scheduleRepo care.ScheduleRepository, uuidGen uuid.Generator, clk clock.Clock) *Service {
	return &Service{eventRepo: eventRepo, scheduleRepo: scheduleRepo, uuidGen: uuidGen, clock: clk}
}

type LogEventRequest struct {
	PlantID     string
	Type        care.EventType
	PerformedBy string
	Notes       string
	Amount      *care.Amount
	Metadata    map[string]string
}

func (s *Service) LogEvent(ctx context.Context, req *LogEventRequest) (*care.Event, error) {
	now := s.clock.Now()
	e := &care.Event{
		ID:          s.uuidGen.Generate(),
		PlantID:     req.PlantID,
		Type:        req.Type,
		PerformedAt: now,
		PerformedBy: req.PerformedBy,
		Notes:       req.Notes,
		Amount:      req.Amount,
		Metadata:    req.Metadata,
		CreatedAt:   now,
	}
	if err := s.eventRepo.Create(ctx, e); err != nil {
		return nil, fmt.Errorf("log care event: %w", err)
	}
	return e, nil
}

func (s *Service) GetEventsByPlant(ctx context.Context, plantID string, filter care.EventFilter) ([]*care.Event, error) {
	events, err := s.eventRepo.GetByPlantID(ctx, plantID, filter)
	if err != nil {
		return nil, fmt.Errorf("get care events: %w", err)
	}
	return events, nil
}

func (s *Service) GetRecentEvents(ctx context.Context, limit int) ([]*care.Event, error) {
	events, err := s.eventRepo.GetRecent(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("get recent care events: %w", err)
	}
	return events, nil
}

type CreateScheduleRequest struct {
	PlantID   string
	EventType care.EventType
	Frequency care.Frequency
	Amount    *care.Amount
}

func (s *Service) CreateSchedule(ctx context.Context, req *CreateScheduleRequest) (*care.Schedule, error) {
	now := s.clock.Now()
	sched := &care.Schedule{
		ID:        s.uuidGen.Generate(),
		PlantID:   req.PlantID,
		EventType: req.EventType,
		Frequency: req.Frequency,
		Amount:    req.Amount,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.scheduleRepo.Create(ctx, sched); err != nil {
		return nil, fmt.Errorf("create care schedule: %w", err)
	}
	return sched, nil
}

func (s *Service) GetSchedulesByPlant(ctx context.Context, plantID string) ([]*care.Schedule, error) {
	schedules, err := s.scheduleRepo.GetByPlantID(ctx, plantID)
	if err != nil {
		return nil, fmt.Errorf("get care schedules: %w", err)
	}
	return schedules, nil
}

func (s *Service) GetDueSchedules(ctx context.Context) ([]*care.Schedule, error) {
	schedules, err := s.scheduleRepo.GetDue(ctx, s.clock.Now())
	if err != nil {
		return nil, fmt.Errorf("get due schedules: %w", err)
	}
	return schedules, nil
}

func (s *Service) MarkScheduleDone(ctx context.Context, scheduleID string) error {
	sched, err := s.scheduleRepo.GetByID(ctx, scheduleID)
	if err != nil {
		return fmt.Errorf("get schedule: %w", err)
	}
	if sched == nil {
		return fmt.Errorf("schedule not found: %s", scheduleID)
	}

	now := s.clock.Now()
	sched.LastDoneAt = &now
	sched.UpdatedAt = now

	if err := s.scheduleRepo.Update(ctx, sched); err != nil {
		return fmt.Errorf("update schedule: %w", err)
	}
	return nil
}

func (s *Service) DeleteSchedule(ctx context.Context, id string) error {
	if err := s.scheduleRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete schedule: %w", err)
	}
	return nil
}
