package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/supachai1998/poc-tm/internal/domain"
	"github.com/supachai1998/poc-tm/internal/service"
	"github.com/supachai1998/poc-tm/pkg/response"
)

// ActivityHandler handles activity-related HTTP requests
type ActivityHandler struct {
	activityService    *service.ActivityService
	progressCalculator *service.ProgressCalculator
}

// NewActivityHandler creates a new activity handler
func NewActivityHandler(
	activityService *service.ActivityService,
	progressCalculator *service.ProgressCalculator,
) *ActivityHandler {
	return &ActivityHandler{
		activityService:    activityService,
		progressCalculator: progressCalculator,
	}
}

// ListActivities handles GET /api/v1/activities
func (h *ActivityHandler) ListActivities(c *gin.Context) {
	var params domain.ListActivitiesParams

	if err := c.ShouldBindQuery(&params); err != nil {
		response.ValidationError(c, "Invalid query parameters", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	// Set defaults
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 20
	}

	result, err := h.activityService.List(c.Request.Context(), params)
	if err != nil {
		response.InternalError(c, "Failed to list activities")
		return
	}

	response.Success(c, http.StatusOK, result)
}

// GetActivity handles GET /api/v1/activities/:id
func (h *ActivityHandler) GetActivity(c *gin.Context) {
	activityID := c.Param("id")

	activity, err := h.activityService.GetDetail(c.Request.Context(), activityID)
	if err != nil {
		response.NotFound(c, "Activity not found")
		return
	}

	response.Success(c, http.StatusOK, activity)
}

// GetActivityProgress handles GET /api/v1/activities/:id/progress
func (h *ActivityHandler) GetActivityProgress(c *gin.Context) {
	activityID := c.Param("id")

	progress, err := h.progressCalculator.CalculateActivityProgress(c.Request.Context(), activityID)
	if err != nil {
		response.InternalError(c, "Failed to calculate progress")
		return
	}

	response.Success(c, http.StatusOK, progress)
}

// MapEventsToActivity handles POST /api/v1/activities/:id/events
func (h *ActivityHandler) MapEventsToActivity(c *gin.Context) {
	activityID := c.Param("id")

	var req domain.MapEventsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "Invalid request body", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	if err := h.activityService.MapEvents(c.Request.Context(), activityID, req); err != nil {
		response.InternalError(c, "Failed to map events to activity")
		return
	}

	response.Success(c, http.StatusOK, map[string]interface{}{
		"message":      "Events mapped successfully",
		"activity_id":  activityID,
		"events_count": len(req.EventMappings),
	})
}

// UnmapEventFromActivity handles DELETE /api/v1/activities/:activityId/events/:eventId
func (h *ActivityHandler) UnmapEventFromActivity(c *gin.Context) {
	activityID := c.Param("activityId")
	eventID := c.Param("eventId")

	if err := h.activityService.UnmapEvent(c.Request.Context(), activityID, eventID); err != nil {
		response.InternalError(c, "Failed to unmap event from activity")
		return
	}

	response.Success(c, http.StatusOK, map[string]interface{}{
		"message":     "Event unmapped successfully",
		"activity_id": activityID,
		"event_id":    eventID,
	})
}
