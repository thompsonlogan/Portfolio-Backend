// Package github provides a thin client over the GitHub REST + GraphQL APIs
// used to sync a user's public profile, repositories, and pinned repos.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	restBaseURL = "https://api.github.com"
	graphqlURL  = "https://api.github.com/graphql"
	apiVersion  = "2022-11-28"
)

// Client talks to the GitHub API. Token may be empty (unauthenticated public access).
type Client struct {
	http  *http.Client
	token string
}

// NewClient builds a GitHub client. An empty token falls back to the
// unauthenticated public API (lower rate limits, no pinned-repo support).
func NewClient(token string) *Client {
	return &Client{
		http:  &http.Client{Timeout: 20 * time.Second},
		token: token,
	}
}

// HasToken reports whether authenticated (token) requests are available.
func (c *Client) HasToken() bool {
	return c.token != ""
}

// User is the subset of GET /users/{username} we care about.
type User struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	Bio         string `json:"bio"`
	Company     string `json:"company"`
	Location    string `json:"location"`
	AvatarURL   string `json:"avatar_url"`
	HTMLURL     string `json:"html_url"`
	Blog        string `json:"blog"`
	Followers   int32  `json:"followers"`
	Following   int32  `json:"following"`
	PublicRepos int32  `json:"public_repos"`
}

// Repo is the subset of GET /users/{username}/repos we care about.
type Repo struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	HTMLURL     string    `json:"html_url"`
	Homepage    string    `json:"homepage"`
	Language    string    `json:"language"`
	Topics      []string  `json:"topics"`
	Stars       int32     `json:"stargazers_count"`
	Forks       int32     `json:"forks_count"`
	Watchers    int32     `json:"watchers_count"`
	OpenIssues  int32     `json:"open_issues_count"`
	Fork        bool      `json:"fork"`
	Archived    bool      `json:"archived"`
	PushedAt    time.Time `json:"pushed_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (c *Client) newRequest(ctx context.Context, method, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", "portfolio-backend")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	return req, nil
}

func (c *Client) doJSON(ctx context.Context, method, url string, body io.Reader, out any) error {
	req, err := c.newRequest(ctx, method, url, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("github %s %s: status %d: %s", method, url, resp.StatusCode, string(snippet))
	}

	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// GetUser fetches the public profile for a username.
func (c *Client) GetUser(ctx context.Context, username string) (*User, error) {
	var u User
	url := fmt.Sprintf("%s/users/%s", restBaseURL, username)
	if err := c.doJSON(ctx, http.MethodGet, url, nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// ListRepos fetches every owned repository for a user, following pagination.
func (c *Client) ListRepos(ctx context.Context, username string) ([]Repo, error) {
	var all []Repo
	for page := 1; page <= 20; page++ { // hard cap to avoid runaway pagination
		var batch []Repo
		url := fmt.Sprintf("%s/users/%s/repos?per_page=100&page=%d&sort=pushed&type=owner", restBaseURL, username, page)
		if err := c.doJSON(ctx, http.MethodGet, url, nil, &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < 100 {
			break
		}
	}
	return all, nil
}

// RepoLanguages fetches the language byte breakdown for a single repo.
func (c *Client) RepoLanguages(ctx context.Context, fullName string) (map[string]int64, error) {
	out := map[string]int64{}
	url := fmt.Sprintf("%s/repos/%s/languages", restBaseURL, fullName)
	if err := c.doJSON(ctx, http.MethodGet, url, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// PinnedRepo identifies a pinned repository by its REST database id and name.
type PinnedRepo struct {
	DatabaseID int64
	Name       string
}

// ListPinned fetches the user's pinned repositories via the GraphQL API.
// Returns an empty slice (no error) when no token is configured, since the
// GraphQL endpoint requires authentication.
func (c *Client) ListPinned(ctx context.Context, username string) ([]PinnedRepo, error) {
	if c.token == "" {
		return nil, nil
	}

	query := map[string]any{
		"query": `query($login:String!){
			user(login:$login){
				pinnedItems(first:6, types:REPOSITORY){
					nodes{ ... on Repository { databaseId name } }
				}
			}
		}`,
		"variables": map[string]any{"login": username},
	}
	payload, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}

	var result struct {
		Data struct {
			User struct {
				PinnedItems struct {
					Nodes []struct {
						DatabaseID int64  `json:"databaseId"`
						Name       string `json:"name"`
					} `json:"nodes"`
				} `json:"pinnedItems"`
			} `json:"user"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := c.doJSON(ctx, http.MethodPost, graphqlURL, bytes.NewReader(payload), &result); err != nil {
		return nil, err
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("github graphql: %s", result.Errors[0].Message)
	}

	pinned := make([]PinnedRepo, 0, len(result.Data.User.PinnedItems.Nodes))
	for _, n := range result.Data.User.PinnedItems.Nodes {
		pinned = append(pinned, PinnedRepo{DatabaseID: n.DatabaseID, Name: n.Name})
	}
	return pinned, nil
}

// ContributionDay is a single day in the contribution calendar. Level is a
// normalized 0–4 intensity (0 = none, 4 = highest quartile).
type ContributionDay struct {
	Date  string `json:"date"`
	Count int32  `json:"count"`
	Level int32  `json:"level"`
}

// ContributionCalendar is the rolling ~12-month contribution graph.
type ContributionCalendar struct {
	TotalContributions int32             `json:"totalContributions"`
	Days               []ContributionDay `json:"days"`
}

// contributionLevels maps GitHub's GraphQL contributionLevel enum to 0–4.
var contributionLevels = map[string]int32{
	"NONE":            0,
	"FIRST_QUARTILE":  1,
	"SECOND_QUARTILE": 2,
	"THIRD_QUARTILE":  3,
	"FOURTH_QUARTILE": 4,
}

// Contributions fetches the user's contribution calendar via the GraphQL API.
// Returns nil (no error) when no token is configured, since GraphQL requires auth.
func (c *Client) Contributions(ctx context.Context, username string) (*ContributionCalendar, error) {
	if c.token == "" {
		return nil, nil
	}

	query := map[string]any{
		"query": `query($login:String!){
			user(login:$login){
				contributionsCollection{
					contributionCalendar{
						totalContributions
						weeks{
							contributionDays{ date contributionCount contributionLevel }
						}
					}
				}
			}
		}`,
		"variables": map[string]any{"login": username},
	}
	payload, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}

	var result struct {
		Data struct {
			User struct {
				ContributionsCollection struct {
					ContributionCalendar struct {
						TotalContributions int32 `json:"totalContributions"`
						Weeks              []struct {
							ContributionDays []struct {
								Date              string `json:"date"`
								ContributionCount int32  `json:"contributionCount"`
								ContributionLevel string `json:"contributionLevel"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := c.doJSON(ctx, http.MethodPost, graphqlURL, bytes.NewReader(payload), &result); err != nil {
		return nil, err
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("github graphql: %s", result.Errors[0].Message)
	}

	cal := result.Data.User.ContributionsCollection.ContributionCalendar
	out := &ContributionCalendar{TotalContributions: cal.TotalContributions}
	for _, w := range cal.Weeks {
		for _, d := range w.ContributionDays {
			out.Days = append(out.Days, ContributionDay{
				Date:  d.Date,
				Count: d.ContributionCount,
				Level: contributionLevels[d.ContributionLevel],
			})
		}
	}
	return out, nil
}
