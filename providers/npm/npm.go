// Package npm checks names in the public npm registry.
package npm

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/akshitkrnagpal/namescout/scout"
)

const registryURL = "https://registry.npmjs.org"

// Target selects an npm namespace to check.
type Target string

const (
	TargetPackage Target = "package"
	TargetOrg     Target = "org"
)

// Checker checks public, unscoped npm package names and organization scopes.
type Checker struct {
	client  *http.Client
	baseURL string
	targets []Target
}

// New creates an npm checker. With no targets, it checks both package and org.
func New(client *http.Client, targets ...Target) *Checker {
	if len(targets) == 0 {
		targets = []Target{TargetPackage, TargetOrg}
	}
	return &Checker{client: client, baseURL: registryURL, targets: append([]Target(nil), targets...)}
}

// Check implements scout.Checker.
func (c *Checker) Check(ctx context.Context, name string) []scout.Result {
	results := make([]scout.Result, len(c.targets))
	endpoints := make([]string, len(c.targets))
	baseURL := strings.TrimRight(c.baseURL, "/")
	for i, target := range c.targets {
		switch target {
		case TargetPackage:
			results[i].Target = "npm-pkg"
			endpoints[i] = baseURL + "/" + url.PathEscape(name)
		case TargetOrg:
			results[i].Target = "npm-org"
			endpoints[i] = baseURL + "/-/org/" + url.PathEscape(name) + "/user"
		default:
			results[i] = scout.Result{Target: "npm-" + string(target), Status: scout.StatusUnknown, Detail: "invalid npm target"}
		}
	}
	if !validName(name) {
		for i := range results {
			if results[i].Detail != "" {
				continue
			}
			results[i].Status = scout.StatusUnknown
			results[i].Detail = "invalid npm name"
		}
		return results
	}

	var wg sync.WaitGroup
	for i := range results {
		if endpoints[i] == "" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = c.check(ctx, results[i].Target, endpoints[i])
		}()
	}
	wg.Wait()
	return results
}

func (c *Checker) check(ctx context.Context, target, endpoint string) scout.Result {
	result := scout.Result{Target: target}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		result.Status = scout.StatusUnknown
		result.Detail = err.Error()
		return result
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "namescout")

	resp, err := c.client.Do(req)
	if err != nil {
		result.Status = scout.StatusUnknown
		result.Detail = shortError(err)
		return result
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
	return result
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
