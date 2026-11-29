package eventdefinition

import (
	"log"
	"net/http"

	repo "github.com/TaichKarna/Relay/internal/db/generated"
	jsonutils "github.com/TaichKarna/Relay/pkg/jsonutils"
	"github.com/TaichKarna/Relay/pkg/pagination"
	"github.com/go-chi/chi/v5"
)

type EventDefinitionHandler struct {
	svc *EventDefinitionService
}

func NewHanlder(svc *EventDefinitionService) *EventDefinitionHandler {
	return &EventDefinitionHandler{
		svc: svc,
	}
}

func (h *EventDefinitionHandler) CreateEventDefintion(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var eventDef repo.CreateEventDefinitionParams

	err := jsonutils.ReadJSON(r, &eventDef)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	event_definition_id, err := h.svc.repo.CreateEventDefinition(r.Context(), eventDef)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonutils.WriteJSONResponse(w, http.StatusCreated, event_definition_id)
}

func (h *EventDefinitionHandler) GetEventDefinitionByTechnicalName(w http.ResponseWriter, r *http.Request) {
	technicalName := chi.URLParam(r, "technical_name")

	eventDef, err := h.svc.repo.GetEventDefinitionByTechnicalName(r.Context(), technicalName)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonutils.WriteJSONResponse(w, http.StatusOK, eventDef)
}

func (h *EventDefinitionHandler) GetAllEventDefinition(w http.ResponseWriter, r *http.Request) {

	pg := pagination.ReqToPagination(r)

	arg := repo.GetAllEventDefinitionParams{
		Limit:  pg.GetLimit(),
		Offset: pg.GetOffset(),
	}

	eventDef, err := h.svc.getAllEventDefinition(r.Context(), arg)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonutils.WriteJSONResponse(w, http.StatusOK, eventDef)
}
