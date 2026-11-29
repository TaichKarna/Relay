package events

import (
	"context"

	repo "github.com/TaichKarna/Relay/internal/db/generated"
	"github.com/google/uuid"
)

type EventService struct {
	repo repo.Querier
}

func NewEventService(repo repo.Querier) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) CreateEvent(ctx context.Context, arg repo.CreateEventParams) (repo.Event, error) {
	return s.repo.CreateEvent(ctx, arg)
}

func (s *EventService) GetAllEvents(ctx context.Context, arg repo.GetAllEventsParams) ([]repo.Event, error) {
	return s.repo.GetAllEvents(ctx, arg)
}

func (s *EventService) GetEventById(ctx context.Context, eventID uuid.UUID) (repo.Event, error) {
	return s.repo.GetEventById(ctx, eventID)
}

func (s *EventService) GetEventsByTechnicalName(ctx context.Context, eventTechnicalName string) (repo.GetEventsByTechnicalNameRow, error) {
	return s.repo.GetEventsByTechnicalName(ctx, eventTechnicalName)
}
