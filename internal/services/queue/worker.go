package queue

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"scrumfather/internal/config"
	"scrumfather/internal/services/database"
	"scrumfather/internal/services/jira"
	"scrumfather/internal/services/slack"
	"scrumfather/internal/models"
)

type Worker struct {
	queue *Queue
	db    database.Service
	slack *slack.Client
	jira  *jira.Client
	cfg   *config.Config
	stop  chan struct{}
}

func NewWorker(q *Queue, db database.Service, sc *slack.Client, jc *jira.Client, cfg *config.Config) *Worker {
	return &Worker{
		queue: q,
		db:    db,
		slack: sc,
		jira:  jc,
		cfg:   cfg,
		stop:  make(chan struct{}),
	}
}

func (w *Worker) Start(ctx context.Context) {
	log.Println("worker started")
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stop:
			return
		default:
			job, err := w.queue.Dequeue(ctx)
			if err != nil {
				log.Printf("dequeue error: %v", err)
				time.Sleep(time.Second)
				continue
			}
			if job == nil {
				continue
			}
			if err := w.process(ctx, job); err != nil {
				log.Printf("process error: %v", err)
			}
		}
	}
}

func (w *Worker) Stop() {
	close(w.stop)
}

func (w *Worker) process(ctx context.Context, job *models.QueueJob) error {
	event := job.Event
	channel := event.Item.Channel
	ts := event.Item.TS

	exists, err := w.db.LinkExists(ctx, channel, ts, event.Reaction)
	if err != nil {
		return fmt.Errorf("dedup check: %w", err)
	}
	if exists {
		return nil
	}

	mappings, err := w.db.GetEmojiMappings(ctx)
	if err != nil {
		return fmt.Errorf("get emoji mappings: %w", err)
	}

	var emojiCfg *models.EmojiMapping
	for i := range mappings {
		if mappings[i].Emoji == event.Reaction {
			emojiCfg = &mappings[i]
			break
		}
	}
	if emojiCfg == nil {
		return nil
	}

	msg, err := w.slack.GetMessage(ctx, channel, ts)
	if err != nil {
		return fmt.Errorf("get message: %w", err)
	}

	_, reactorEmail, err := w.slack.GetUserInfo(ctx, event.User)
	if err != nil {
		return fmt.Errorf("get reactor info: %w", err)
	}

	var authorEmail string
	if msg.User != "" {
		_, authorEmail, _ = w.slack.GetUserInfo(ctx, msg.User)
	}

	summary := buildSummary(msg.Text, emojiCfg.IssueType)

	assigneeEmail := emojiCfg.AssignTo
	if assigneeEmail == "" {
		if chMap, _ := w.db.GetChannelMapping(ctx, channel); chMap != nil {
			assigneeEmail = chMap.DefaultAssign
		}
	}

	issue, err := w.jira.CreateIssue(ctx, &models.JiraIssueRequest{
		Summary:       summary,
		Description:   msg.Text,
		IssueType:     emojiCfg.IssueType,
		Priority:      emojiCfg.Priority,
		AssigneeEmail: assigneeEmail,
		ReporterEmail: reactorEmail,
		SlackLink:     msg.Permalink,
	})
	if err != nil {
		return fmt.Errorf("create jira issue: %w", err)
	}

	err = w.db.CreateLink(ctx, &models.SlackJiraLink{
		ChannelID:      channel,
		MessageTS:      ts,
		SlackPermalink: msg.Permalink,
		JiraIssueKey:   issue.Key,
		JiraIssueID:    issue.ID,
		Reaction:       event.Reaction,
		CreatedBy:      reactorEmail,
		AssignedTo:     assigneeEmail,
	})
	if err != nil {
		log.Printf("failed to store link: %v", err)
	}

	w.notify(ctx, event, msg, issue, assigneeEmail, authorEmail)
	return nil
}

func (w *Worker) notify(ctx context.Context, event models.ReactionEvent, msg *slack.MessageInfo, issue *models.JiraIssueResponse, assigneeEmail, authorEmail string) {
	issueURL := fmt.Sprintf("%s/browse/%s", w.cfg.JiraBaseURL, issue.Key)
	text := fmt.Sprintf("🎫 Jira ticket created: <%s|%s>\nAssigned to: %s\nPriority: triggered by :%s:", issueURL, issue.Key, assigneeEmail, event.Reaction)

	switch w.cfg.NotificationMode {
	case "thread":
		threadTS := msg.ThreadTS
		if threadTS == "" {
			threadTS = event.Item.TS
		}
		_ = w.slack.PostMessage(ctx, msg.Channel, text, threadTS)
	case "dm":
		_ = w.slack.SendDM(ctx, event.User, text)
		if assigneeEmail != "" && authorEmail != assigneeEmail {
			assigneeText := fmt.Sprintf("You were assigned a Jira issue: <%s|%s>\n\nSlack context: %s", issueURL, issue.Key, msg.Permalink)
			_ = w.slack.PostMessage(ctx, msg.Channel, assigneeText, "")
		}
	case "silent":
		// no notification
	}
}

func buildSummary(text, issueType string) string {
	summary := strings.ReplaceAll(text, "\n", " ")
	if len(summary) > 100 {
		summary = summary[:100]
	}
	return fmt.Sprintf("[Slack %s] %s", issueType, summary)
}
