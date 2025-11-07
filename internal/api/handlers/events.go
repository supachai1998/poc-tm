package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/supachai1998/poc-tm/internal/domain"
	"github.com/supachai1998/poc-tm/internal/service"
	"github.com/supachai1998/poc-tm/pkg/response"
)

// EventHandler handles event-related HTTP requests
type EventHandler struct {
	eventService *service.EventService
}

// NewEventHandler creates a new event handler
func NewEventHandler(eventService *service.EventService) *EventHandler {
	return &EventHandler{
		eventService: eventService,
	}
}

// GetEvent handles GET /api/v1/events/:id
func (h *EventHandler) GetEvent(c *gin.Context) {
	eventID := c.Param("id")

	event, err := h.eventService.GetByID(c.Request.Context(), eventID)
	if err != nil {
		response.NotFound(c, "Event not found")
		return
	}

	response.Success(c, http.StatusOK, event)
}

// StartEvent handles POST /api/v1/events/:id/start
func (h *EventHandler) StartEvent(c *gin.Context) {
	eventID := c.Param("id")

	var req domain.StartEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request body", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	result, err := h.eventService.StartEvent(c.Request.Context(), eventID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidTransition, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, map[string]interface{}{
		"event":               result.Event,
		"affected_activities": result.AffectedActivities,
	})
}

// CompleteEvent handles POST /api/v1/events/:id/complete
func (h *EventHandler) CompleteEvent(c *gin.Context) {
	eventID := c.Param("id")

	var req domain.CompleteEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request body", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	result, err := h.eventService.CompleteEvent(c.Request.Context(), eventID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidTransition, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, map[string]interface{}{
		"event":               result.Event,
		"affected_activities": result.AffectedActivities,
	})
}

// BatchCreateEvents handles POST /api/v1/events/batch
func (h *EventHandler) BatchCreateEvents(c *gin.Context) {
	var req domain.BatchCreateEventsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request body", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	eventIDs, err := h.eventService.BatchCreateEvents(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, "Failed to create events")
		return
	}

	response.Success(c, http.StatusCreated, map[string]interface{}{
		"message":      "Events created successfully",
		"event_ids":    eventIDs,
		"events_count": len(eventIDs),
	})
}
