package server

import (
	"fmt"
	"net/http"
	"time"

	"scrumfather/internal/config"
	"scrumfather/internal/services/database"
	"scrumfather/internal/services/jira"
	"scrumfather/internal/services/queue"
	"scrumfather/internal/services/slack"
)

type Server struct {
	port  int
	cfg   *config.Config
	db    database.Service
	slack *slack.Client
	jira  *jira.Client
	queue *queue.Queue
}

func NewServer(cfg *config.Config) (*http.Server, *Server) {
	s := &Server{
		port:  cfg.Port,
		cfg:   cfg,
		db:    database.New(cfg),
		slack: slack.NewClient(cfg.SlackBotToken),
		jira:  jira.NewClient(cfg),
		queue: queue.New(cfg),
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", s.port),
		Handler:      s.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server, s
}

func (s *Server) DB() database.Service       { return s.db }
func (s *Server) Queue() *queue.Queue        { return s.queue }
func (s *Server) SlackClient() *slack.Client { return s.slack }
func (s *Server) JiraClient() *jira.Client   { return s.jira }
func (s *Server) Config() *config.Config     { return s.cfg }
