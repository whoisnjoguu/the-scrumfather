package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"scrumfather/internal/config"
	"scrumfather/internal/models"
)

type Service interface {
	Health() map[string]string
	Close() error
	Migrate() error
	LinkExists(ctx context.Context, channelID, messageTS, reaction string) (bool, error)
	CreateLink(ctx context.Context, link *models.SlackJiraLink) error
	GetEmojiMappings(ctx context.Context) ([]models.EmojiMapping, error)
	UpsertEmojiMapping(ctx context.Context, mapping *models.EmojiMapping) error
	GetChannelMapping(ctx context.Context, channelID string) (*models.ChannelTeamMapping, error)
}

type service struct {
	db *sql.DB
}

func New(cfg *config.Config) Service {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable&search_path=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSchema,
	)
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	return &service{db: db}
}

// Health checks the health of the database connection by pinging the database\
func (s *service) Health() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	stats := make(map[string]string)
	err := s.db.PingContext(ctx)
	if err != nil {
		stats["status"] = "down"
		stats["error"] = fmt.Sprintf("db down: %v", err)
		return stats
	}
	stats["status"] = "up"
	stats["message"] = "healthy"
	return stats
}

func (s *service) Close() error {
	return s.db.Close()
}

func (s *service) Migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS emoji_mappings (
			emoji TEXT PRIMARY KEY,
			issue_type TEXT NOT NULL,
			priority TEXT NOT NULL DEFAULT 'Medium',
			assign_to TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS slack_jira_links (
			id BIGSERIAL PRIMARY KEY,
			channel_id TEXT NOT NULL,
			message_ts TEXT NOT NULL,
			slack_permalink TEXT NOT NULL DEFAULT '',
			jira_issue_key TEXT NOT NULL,
			jira_issue_id TEXT NOT NULL DEFAULT '',
			reaction TEXT NOT NULL,
			created_by TEXT NOT NULL,
			assigned_to TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(channel_id, message_ts, reaction)
		)`,
		`CREATE TABLE IF NOT EXISTS channel_team_mappings (
			channel_id TEXT PRIMARY KEY,
			team_name TEXT NOT NULL,
			default_assign TEXT NOT NULL DEFAULT ''
		)`,
	}
	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	return nil
}

func (s *service) LinkExists(ctx context.Context, channelID, messageTS, reaction string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM slack_jira_links WHERE channel_id=$1 AND message_ts=$2 AND reaction=$3)`,
		channelID, messageTS, reaction,
	).Scan(&exists)
	return exists, err
}

func (s *service) CreateLink(ctx context.Context, link *models.SlackJiraLink) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO slack_jira_links (channel_id, message_ts, slack_permalink, jira_issue_key, jira_issue_id, reaction, created_by, assigned_to)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		link.ChannelID, link.MessageTS, link.SlackPermalink, link.JiraIssueKey, link.JiraIssueID, link.Reaction, link.CreatedBy, link.AssignedTo,
	)
	return err
}

func (s *service) GetEmojiMappings(ctx context.Context) ([]models.EmojiMapping, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT emoji, issue_type, priority, assign_to FROM emoji_mappings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mappings []models.EmojiMapping
	for rows.Next() {
		var m models.EmojiMapping
		if err := rows.Scan(&m.Emoji, &m.IssueType, &m.Priority, &m.AssignTo); err != nil {
			return nil, err
		}
		mappings = append(mappings, m)
	}
	return mappings, rows.Err()
}

func (s *service) UpsertEmojiMapping(ctx context.Context, mapping *models.EmojiMapping) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO emoji_mappings (emoji, issue_type, priority, assign_to)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (emoji) DO UPDATE SET issue_type=EXCLUDED.issue_type, priority=EXCLUDED.priority, assign_to=EXCLUDED.assign_to`,
		mapping.Emoji, mapping.IssueType, mapping.Priority, mapping.AssignTo,
	)
	return err
}

func (s *service) GetChannelMapping(ctx context.Context, channelID string) (*models.ChannelTeamMapping, error) {
	var m models.ChannelTeamMapping
	err := s.db.QueryRowContext(ctx,
		`SELECT channel_id, team_name, default_assign FROM channel_team_mappings WHERE channel_id=$1`,
		channelID,
	).Scan(&m.ChannelID, &m.TeamName, &m.DefaultAssign)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &m, err
}
