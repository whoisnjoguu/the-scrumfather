package models

import "time"

type EmojiMapping struct {
	Emoji     string `json:"emoji"`
	IssueType string `json:"issueType"`
	Priority  string `json:"priority"`
	AssignTo  string `json:"assignTo"`
}

type SlackJiraLink struct {
	ID             int64     `json:"id"`
	ChannelID      string    `json:"channelId"`
	MessageTS      string    `json:"messageTs"`
	SlackPermalink string    `json:"slackPermalink"`
	JiraIssueKey   string    `json:"jiraIssueKey"`
	JiraIssueID    string    `json:"jiraIssueId"`
	Reaction       string    `json:"reaction"`
	CreatedBy      string    `json:"createdBy"`
	AssignedTo     string    `json:"assignedTo"`
	CreatedAt      time.Time `json:"createdAt"`
}

type ChannelTeamMapping struct {
	ChannelID     string `json:"channelId"`
	TeamName      string `json:"teamName"`
	DefaultAssign string `json:"defaultAssign"`
}

type ReactionEvent struct {
	Type     string `json:"type"`
	User     string `json:"user"`
	Reaction string `json:"reaction"`
	ItemUser string `json:"item_user"`
	Item     struct {
		Type    string `json:"type"`
		Channel string `json:"channel"`
		TS      string `json:"ts"`
	} `json:"item"`
	EventTS string `json:"event_ts"`
}

type SlackEventPayload struct {
	Token     string        `json:"token"`
	Challenge string        `json:"challenge"`
	Type      string        `json:"type"`
	TeamID    string        `json:"team_id"`
	Event     ReactionEvent `json:"event"`
}

type JiraIssueRequest struct {
	ProjectKey    string
	Summary       string
	Description   string
	IssueType     string
	Priority      string
	AssigneeEmail string
	ReporterEmail string
	SlackLink     string
}

type JiraIssueResponse struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

type QueueJob struct {
	Event     ReactionEvent `json:"event"`
	Timestamp time.Time     `json:"timestamp"`
}
