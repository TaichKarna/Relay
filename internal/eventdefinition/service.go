package eventdefinition

import (
	"context"

	repo "github.com/TaichKarna/Relay/internal/db/generated"
	"github.com/jackc/pgx/v5/pgtype"
)

type EventDefinitionService struct {
	repo repo.Querier
}

type EventDefinitionServiceInterface interface {
	createEvent(ctx context.Context, arg repo.CreateEventDefinitionParams) error
	getEventDefinitionByTechnicalName(ctx context.Context, technicalName string) (repo.EventDefinition, error)
	getAllEventDefinition(ctx context.Context) ([]repo.EventDefinition, error)
}

func NewService(repo repo.Querier) *EventDefinitionService {
	return &EventDefinitionService{
		repo: repo,
	}
}

func (ev *EventDefinitionService) getEventDefinitionByTechnicalName(ctx context.Context, technicalName string) (repo.EventDefinition, error) {
	return ev.repo.GetEventDefinitionByTechnicalName(ctx, technicalName)
}

func (ev *EventDefinitionService) getAllEventDefinition(ctx context.Context, arg repo.GetAllEventDefinitionParams) ([]repo.EventDefinition, error) {
	return ev.repo.GetAllEventDefinition(ctx, arg)
}

func (ev *EventDefinitionService) createEvent(ctx context.Context, arg repo.CreateEventDefinitionParams) (pgtype.UUID, error) {
	return ev.repo.CreateEventDefinition(ctx, arg)
}
