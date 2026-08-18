// Package npm checks names in the public npm registry.
package npm

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/akshitkrnagpal/namescout/scout"
)

const registryURL = "https://registry.npmjs.org"

// Checker checks public, unscoped npm package names.
type Checker struct {
	client  *http.Client
	baseURL string
}

// New creates an npm checker.
func New(client *http.Client) *Checker {
	return &Checker{client: client, baseURL: registryURL}
}

// Check implements scout.Checker.
func (c *Checker) Check(ctx context.Context, name string) []scout.Result {
	result := scout.Result{Target: "npm"}
	if !validName(name) {
		result.Status = scout.StatusUnknown
		result.Detail = "invalid npm name"
		return []scout.Result{result}
	}

	endpoint := strings.TrimRight(c.baseURL, "/") + "/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		result.Status = scout.StatusUnknown
		result.Detail = err.Error()
		return []scout.Result{result}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "namescout")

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
	if len(name) == 0 || len(name) > 214 || name != strings.ToLower(name) || name[0] == '.' || name[0] == '_' {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_' && r != '.' && r != '~' {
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
