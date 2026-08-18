// Package github checks GitHub's shared username and organization namespace.
package github

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/akshitkrnagpal/namescout/scout"
)

const apiURL = "https://api.github.com"

// Checker checks GitHub usernames and organization names.
type Checker struct {
	client  *http.Client
	baseURL string
	token   string
}

// New creates a GitHub checker. token may be empty for unauthenticated use.
func New(client *http.Client, token string) *Checker {
	return &Checker{client: client, baseURL: apiURL, token: token}
}

// Check implements scout.Checker.
func (c *Checker) Check(ctx context.Context, name string) []scout.Result {
	result := scout.Result{Target: "github"}
	if !validName(name) {
		result.Status = scout.StatusUnknown
		result.Detail = "invalid GitHub name"
		return []scout.Result{result}
	}

	endpoint := strings.TrimRight(c.baseURL, "/") + "/users/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		result.Status = scout.StatusUnknown
		result.Detail = err.Error()
		return []scout.Result{result}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "namescout")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		result.Status = scout.StatusUnknown
		result.Detail = shortError(err)
		return []scout.Result{result}
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		result.Status = scout.StatusTaken
	case http.StatusNotFound:
		result.Status = scout.StatusFree
	default:
		result.Status = scout.StatusUnknown
		result.Detail = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return []scout.Result{result}
}

func validName(name string) bool {
	if len(name) == 0 || len(name) > 39 || name[0] == '-' || name[len(name)-1] == '-' || strings.Contains(name, "--") {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}

func shortError(err error) string {
	if strings.Contains(err.Error(), "context deadline exceeded") {
		return "timeout"
	}
	if strings.Contains(err.Error(), "context canceled") {
		return "canceled"
	}
	return err.Error()
}
