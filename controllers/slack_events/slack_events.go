package slack_events

import (
	"scrumfather/internal/models"

	"net/http"
	"scrumfather/internal/services/database"
	"scrumfather/internal/services/queue"

	"github.com/gin-gonic/gin"
)

func SlackEventsHandler(db database.Service, q *queue.Queue) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload models.SlackEventPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}

		if payload.Type == "url_verification" {
			c.IndentedJSON(http.StatusOK, gin.H{"challenge": payload.Challenge})
			return
		}

		if payload.Type == "event_callback" && payload.Event.Type == "reaction_added" {
			_ = q.Enqueue(c.Request.Context(), payload.Event)
		}

		c.Status(http.StatusOK)
	}
}
