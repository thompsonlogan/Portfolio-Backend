package github

import "time"

// ProfileResponse is the public GitHub profile snapshot.
type ProfileResponse struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	Bio         string `json:"bio"`
	Company     string `json:"company"`
	Location    string `json:"location"`
	AvatarURL   string `json:"avatarUrl"`
	HTMLURL     string `json:"htmlUrl"`
	Blog        string `json:"blog"`
	Followers   int32  `json:"followers"`
	Following   int32  `json:"following"`
	PublicRepos int32  `json:"publicRepos"`
	TotalStars  int32  `json:"totalStars"`
}

// RepoResponse is a single repository.
type RepoResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	FullName    string    `json:"fullName"`
	Description string    `json:"description"`
	HTMLURL     string    `json:"htmlUrl"`
	Homepage    string    `json:"homepage"`
	Language    string    `json:"language"`
	Topics      []string  `json:"topics"`
	Stars       int32     `json:"stars"`
	Forks       int32     `json:"forks"`
	Watchers    int32     `json:"watchers"`
	OpenIssues  int32     `json:"openIssues"`
	IsPinned    bool      `json:"isPinned"`
	IsFork      bool      `json:"isFork"`
	IsArchived  bool      `json:"isArchived"`
	PushedAt    time.Time `json:"pushedAt"`
}

// LanguageResponse is an aggregated language usage entry.
type LanguageResponse struct {
	Language  string  `json:"language"`
	Bytes     int64   `json:"bytes"`
	RepoCount int32   `json:"repoCount"`
	Percent   float64 `json:"percent"`
}

// ContributionDayResponse is a single day in the contribution calendar.
// Level is a normalized 0–4 intensity (0 = none, 4 = highest quartile).
type ContributionDayResponse struct {
	Date  string `json:"date"`
	Count int32  `json:"count"`
	Level int32  `json:"level"`
}

// ContributionsResponse is the rolling ~12-month contribution graph.
type ContributionsResponse struct {
	TotalContributions int32                     `json:"totalContributions"`
	Days               []ContributionDayResponse `json:"days"`
}
