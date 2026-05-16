package server

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"scrumfather/internal/services/slack"
	"scrumfather/controllers/health"
	"scrumfather/controllers/slack_events"
	"scrumfather/controllers/emoji_mapping"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.GET("/health", health.HealthController(s.DB(), s.Queue()))

	slackGroup := r.Group("/slack")
	slackGroup.Use(slack.VerifySignatureMiddleware(s.cfg.SlackSignSecret))
	slackGroup.POST("/events", slack_events.SlackEventsHandler(s.DB(), s.Queue()))

	admin := r.Group("/admin")
	admin.POST("/emoji-mappings", emoji_mapping.UpsertEmojiMappingController(s.DB(), s.Queue()))
	admin.GET("/emoji-mappings", emoji_mapping.ListEmojiMappingsController(s.DB(), s.Queue()))

	return r
}






