package events

import (
	"log"
	"net/http"

	repo "github.com/TaichKarna/Relay/internal/db/generated"
	"github.com/TaichKarna/Relay/pkg/jsonutils"
	"github.com/TaichKarna/Relay/pkg/pagination"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type EventHandler struct {
	svc *EventService
}

func NewEventHandler(svc *EventService) *EventHandler {
	return &EventHandler{svc: svc}
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {

	var event repo.CreateEventParams
	if err := jsonutils.ReadJSON(r, &event); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	newEvt, err := h.svc.repo.CreateEvent(r.Context(), event)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonutils.WriteJSONResponse(w, http.StatusOK, newEvt)
}

func (h *EventHandler) GetAllEvents(w http.ResponseWriter, r *http.Request) {

	pg := pagination.ReqToPagination(r)

	arg := repo.GetAllEventsParams{
		Limit:  pg.GetLimit(),
		Offset: pg.GetOffset(),
	}

	evts, err := h.svc.repo.GetAllEvents(r.Context(), arg)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonutils.WriteJSONResponse(w, http.StatusOK, evts)

}

func (h *EventHandler) GetEventByID(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "event_id")

	if eventID == "" {
		http.Error(w, "event_id is required", http.StatusBadRequest)
		return
	}

	uid, err := uuid.Parse(eventID)

	if err != nil {
		http.Error(w, "event_id is invalid", http.StatusBadRequest)
		return
	}

	event, err := h.svc.repo.GetEventById(r.Context(), uid)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonutils.WriteJSONResponse(w, http.StatusOK, event)
}

func (h *EventHandler) GetEventsByTechnicalName(w http.ResponseWriter, r *http.Request) {
	technicalName := chi.URLParam(r, "technical_name")

	event, err := h.svc.repo.GetEventDefinitionByTechnicalName(r.Context(), technicalName)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonutils.WriteJSONResponse(w, http.StatusOK, event)

}
