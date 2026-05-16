package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"scrumfather/controllers/health"
	"scrumfather/internal/models"

	"github.com/gin-gonic/gin"
)

type mockDB struct{}

func (m *mockDB) Health() map[string]string { return map[string]string{"status": "up"} }

func (m *mockDB) Close() error              { return nil }

func (m *mockDB) Migrate() error            { return nil }

func (m *mockDB) LinkExists(ctx context.Context, channelID, messageTS, reaction string) (bool, error) {
	return false, nil
}

func (m *mockDB) CreateLink(ctx context.Context, link *models.SlackJiraLink) error { return nil }

func (m *mockDB) GetEmojiMappings(ctx context.Context) ([]models.EmojiMapping, error) {
	return nil, nil
}

func (m *mockDB) UpsertEmojiMapping(ctx context.Context, mapping *models.EmojiMapping) error {
	return nil
}

func (m *mockDB) GetChannelMapping(ctx context.Context, channelID string) (*models.ChannelTeamMapping, error) {
	return nil, nil
}

func TestHealthHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", health.HealthController(&mockDB{}, nil))

	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}
