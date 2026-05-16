package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"scrumfather/internal/config"
	"scrumfather/internal/models"
)

type Client struct {
	baseURL    string
	email      string
	apiToken   string
	projectKey string
	httpClient *http.Client
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		baseURL:    cfg.JiraBaseURL,
		email:      cfg.JiraEmail,
		apiToken:   cfg.JiraAPIToken,
		projectKey: cfg.JiraProjectKey,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) CreateIssue(ctx context.Context, req *models.JiraIssueRequest) (*models.JiraIssueResponse, error) {
	projectKey := req.ProjectKey
	if projectKey == "" {
		projectKey = c.projectKey
	}

	description := buildDescription(req.Description, req.SlackLink)

	payload := map[string]interface{}{
		"fields": map[string]interface{}{
			"project": map[string]string{
				"key": projectKey,
			},
			"summary": req.Summary,
			"description": map[string]interface{}{
				"type":    "doc",
				"version": 1,
				"content": []interface{}{
					map[string]interface{}{
						"type": "paragraph",
						"content": []interface{}{
							map[string]interface{}{
								"type": "text",
								"text": description,
							},
						},
					},
				},
			},
			"issuetype": map[string]string{
				"name": req.IssueType,
			},
			"priority": map[string]string{
				"name": req.Priority,
			},
		},
	}

	fields := payload["fields"].(map[string]interface{})
	if req.AssigneeEmail != "" {
		if accountID, err := c.FindUserByEmail(ctx, req.AssigneeEmail); err == nil && accountID != "" {
			fields["assignee"] = map[string]string{"id": accountID}
		}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/rest/api/3/issue", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	c.setHeaders(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("jira api error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result models.JiraIssueResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) AddComment(ctx context.Context, issueKey, comment string) error {
	payload := map[string]interface{}{
		"body": map[string]interface{}{
			"type":    "doc",
			"version": 1,
			"content": []interface{}{
				map[string]interface{}{
					"type": "paragraph",
					"content": []interface{}{
						map[string]interface{}{
							"type": "text",
							"text": comment,
						},
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/rest/api/3/issue/%s/comment", c.baseURL, issueKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	c.setHeaders(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("jira comment error (status %d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(c.email, c.apiToken)
}

func (c *Client) FindUserByEmail(ctx context.Context, email string) (string, error) {
	url := fmt.Sprintf("%s/rest/api/3/user/search?query=%s", c.baseURL, email)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("jira user search failed (status %d)", resp.StatusCode)
	}

	var users []struct {
		AccountID string `json:"accountId"`
		Email     string `json:"emailAddress"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		return "", err
	}
	if len(users) == 0 {
		return "", nil
	}
	return users[0].AccountID, nil
}

func buildDescription(text, slackLink string) string {
	desc := text
	if slackLink != "" {
		desc += "\n\nOriginal Slack discussion:\n" + slackLink
	}
	return desc
}
