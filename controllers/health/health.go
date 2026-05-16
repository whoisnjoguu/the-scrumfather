package health

import (
	"net/http"

	"scrumfather/internal/services/database"
	"scrumfather/internal/services/queue"

	"github.com/gin-gonic/gin"
)

func HealthController(db database.Service, q *queue.Queue) gin.HandlerFunc {
	return func(c *gin.Context) {
		dbHealth := db.Health()
		queueErr := q.Ping(c.Request.Context())
		status := "ok"
		if dbHealth["status"] != "up" || queueErr != nil {
			status = "degraded"
		}
		c.IndentedJSON(http.StatusOK, gin.H{
			"status": status,
			"db":     dbHealth["status"],
			"queue":  queueErr == nil,
		})
	}
}
