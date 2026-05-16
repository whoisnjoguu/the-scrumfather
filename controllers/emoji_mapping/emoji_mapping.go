package emoji_mapping

import (
	"scrumfather/internal/models"

	"net/http"
	"scrumfather/internal/services/database"
	"scrumfather/internal/services/queue"

	"github.com/gin-gonic/gin"
)

func UpsertEmojiMappingController(db database.Service, q *queue.Queue) gin.HandlerFunc {
	return func(c *gin.Context) {
		var mapping models.EmojiMapping
		if err := c.ShouldBindJSON(&mapping); err != nil {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}
		if mapping.Emoji == "" || mapping.IssueType == "" {
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "emoji and issueType required"})
			return
		}
		if err := db.UpsertEmojiMapping(c.Request.Context(), &mapping); err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "failed to save"})
			return
		}
		c.IndentedJSON(http.StatusOK, mapping)
	}
}

func ListEmojiMappingsController(db database.Service, q *queue.Queue) gin.HandlerFunc {
	return func(c *gin.Context) {
		mappings, err := db.GetEmojiMappings(c.Request.Context())
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch"})
			return
		}
		c.IndentedJSON(http.StatusOK, mappings)
	}
}
