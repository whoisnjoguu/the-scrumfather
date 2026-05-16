package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	token      string
	httpClient *http.Client
}

func NewClient(botToken string) *Client {
	return &Client{
		token:      botToken,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type MessageInfo struct {
	Text      string
	User      string
	Channel   string
	ThreadTS  string
	Permalink string
}

func (c *Client) GetMessage(ctx context.Context, channel, ts string) (*MessageInfo, error) {
	params := url.Values{}
	params.Set("channel", channel)
	params.Set("latest", ts)
	params.Set("inclusive", "true")
	params.Set("limit", "1")

	resp, err := c.apiGet(ctx, "conversations.history", params)
	if err != nil {
		return nil, err
	}

	var result struct {
		OK       bool `json:"ok"`
		Messages []struct {
			Text     string `json:"text"`
			User     string `json:"user"`
			ThreadTS string `json:"thread_ts"`
			TS       string `json:"ts"`
		} `json:"messages"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("slack api error: %s", result.Error)
	}
	if len(result.Messages) == 0 {
		return nil, fmt.Errorf("message not found")
	}

	msg := result.Messages[0]
	permalink, _ := c.GetPermalink(ctx, channel, msg.TS)

	return &MessageInfo{
		Text:      msg.Text,
		User:      msg.User,
		Channel:   channel,
		ThreadTS:  msg.ThreadTS,
		Permalink: permalink,
	}, nil
}

func (c *Client) GetPermalink(ctx context.Context, channel, ts string) (string, error) {
	params := url.Values{}
	params.Set("channel", channel)
	params.Set("message_ts", ts)

	resp, err := c.apiGet(ctx, "chat.getPermalink", params)
	if err != nil {
		return "", err
	}

	var result struct {
		OK        bool   `json:"ok"`
		Permalink string `json:"permalink"`
		Error     string `json:"error"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	if !result.OK {
		return "", fmt.Errorf("slack api error: %s", result.Error)
	}
	return result.Permalink, nil
}

func (c *Client) PostMessage(ctx context.Context, channel, text, threadTS string) error {
	payload := map[string]string{
		"channel": channel,
		"text":    text,
	}
	if threadTS != "" {
		payload["thread_ts"] = threadTS
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://slack.com/api/chat.postMessage", strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var result struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}
	if !result.OK {
		return fmt.Errorf("slack api error: %s", result.Error)
	}
	return nil
}

func (c *Client) SendDM(ctx context.Context, userID, text string) error {
	openPayload := map[string]string{"users": userID}
	body, _ := json.Marshal(openPayload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://slack.com/api/conversations.open", strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var result struct {
		OK      bool `json:"ok"`
		Channel struct {
			ID string `json:"id"`
		} `json:"channel"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}
	if !result.OK {
		return fmt.Errorf("slack api error: %s", result.Error)
	}

	return c.PostMessage(ctx, result.Channel.ID, text, "")
}

func (c *Client) GetUserInfo(ctx context.Context, userID string) (string, string, error) {
	params := url.Values{}
	params.Set("user", userID)

	resp, err := c.apiGet(ctx, "users.info", params)
	if err != nil {
		return "", "", err
	}

	var result struct {
		OK   bool `json:"ok"`
		User struct {
			RealName string `json:"real_name"`
			Profile  struct {
				Email string `json:"email"`
			} `json:"profile"`
		} `json:"user"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", "", err
	}
	if !result.OK {
		return "", "", fmt.Errorf("slack api error: %s", result.Error)
	}
	return result.User.RealName, result.User.Profile.Email, nil
}

func (c *Client) apiGet(ctx context.Context, method string, params url.Values) ([]byte, error) {
	u := fmt.Sprintf("https://slack.com/api/%s?%s", method, params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
