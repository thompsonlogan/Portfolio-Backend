package github

func toProfileResponse(u *User, totalStars int32) ProfileResponse {
	return ProfileResponse{
		Login:       u.Login,
		Name:        u.Name,
		Bio:         u.Bio,
		Company:     u.Company,
		Location:    u.Location,
		AvatarURL:   u.AvatarURL,
		HTMLURL:     u.HTMLURL,
		Blog:        u.Blog,
		Followers:   u.Followers,
		Following:   u.Following,
		PublicRepos: u.PublicRepos,
		TotalStars:  totalStars,
	}
}

func toRepoResponse(r Repo, pinned bool) RepoResponse {
	topics := r.Topics
	if topics == nil {
		topics = []string{}
	}
	return RepoResponse{
		ID:          r.ID,
		Name:        r.Name,
		FullName:    r.FullName,
		Description: r.Description,
		HTMLURL:     r.HTMLURL,
		Homepage:    r.Homepage,
		Language:    r.Language,
		Topics:      topics,
		Stars:       r.Stars,
		Forks:       r.Forks,
		Watchers:    r.Watchers,
		OpenIssues:  r.OpenIssues,
		IsPinned:    pinned,
		IsFork:      r.Fork,
		IsArchived:  r.Archived,
		PushedAt:    r.PushedAt,
	}
}

func toRepoResponses(repos []Repo, pinnedSet map[int64]bool) []RepoResponse {
	out := make([]RepoResponse, 0, len(repos))
	for _, r := range repos {
		out = append(out, toRepoResponse(r, pinnedSet[r.ID]))
	}
	return out
}

func toLanguageResponses(langs []Language) []LanguageResponse {
	out := make([]LanguageResponse, 0, len(langs))
	for _, l := range langs {
		out = append(out, LanguageResponse{
			Language:  l.Name,
			Bytes:     l.Bytes,
			RepoCount: l.RepoCount,
			Percent:   l.Percent,
		})
	}
	return out
}

func toContributionsResponse(cal *ContributionCalendar) ContributionsResponse {
	resp := ContributionsResponse{Days: []ContributionDayResponse{}}
	if cal == nil {
		return resp
	}
	resp.TotalContributions = cal.TotalContributions
	for _, d := range cal.Days {
		resp.Days = append(resp.Days, ContributionDayResponse{
			Date:  d.Date,
			Count: d.Count,
			Level: d.Level,
		})
	}
	return resp
}
