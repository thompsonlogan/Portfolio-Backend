package github

import (
	"context"
	"log"
	"sort"
	"sync"
	"time"
)

// Language is an aggregated language-usage entry across the user's repos.
type Language struct {
	Name      string
	Bytes     int64
	RepoCount int32
	Percent   float64
}

type Service interface {
	GetProfile(ctx context.Context) (ProfileResponse, error)
	GetRepos(ctx context.Context) ([]RepoResponse, error)
	GetPinned(ctx context.Context) ([]RepoResponse, error)
	GetLanguages(ctx context.Context) ([]LanguageResponse, error)
	GetContributions(ctx context.Context) (ContributionsResponse, error)
}

// snapshot is the fully-mapped, cached response payload for one refresh.
type snapshot struct {
	profile       ProfileResponse
	repos         []RepoResponse
	pinned        []RepoResponse
	languages     []LanguageResponse
	contributions ContributionsResponse
}

type service struct {
	client   *Client
	username string
	ttl      time.Duration

	mu        sync.Mutex
	snap      *snapshot
	fetchedAt time.Time
}

func NewService(client *Client, username string, ttl time.Duration) Service {
	return &service{client: client, username: username, ttl: ttl}
}

func (s *service) GetProfile(ctx context.Context) (ProfileResponse, error) {
	snap, err := s.load(ctx)
	if err != nil {
		return ProfileResponse{}, err
	}
	return snap.profile, nil
}

func (s *service) GetRepos(ctx context.Context) ([]RepoResponse, error) {
	snap, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	return snap.repos, nil
}

func (s *service) GetPinned(ctx context.Context) ([]RepoResponse, error) {
	snap, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	return snap.pinned, nil
}

func (s *service) GetLanguages(ctx context.Context) ([]LanguageResponse, error) {
	snap, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	return snap.languages, nil
}

func (s *service) GetContributions(ctx context.Context) (ContributionsResponse, error) {
	snap, err := s.load(ctx)
	if err != nil {
		return ContributionsResponse{}, err
	}
	return snap.contributions, nil
}

// load returns the cached snapshot when fresh, otherwise refreshes it. On a
// refresh failure it serves the last-good snapshot if one exists (resilience),
// and only surfaces the error on a cold cache.
func (s *service) load(ctx context.Context) (*snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.snap != nil && time.Since(s.fetchedAt) < s.ttl {
		return s.snap, nil
	}

	fresh, err := s.fetch(ctx)
	if err != nil {
		if s.snap != nil {
			log.Printf("github: refresh failed, serving cached snapshot: %v", err)
			return s.snap, nil
		}
		return nil, err
	}

	s.snap = fresh
	s.fetchedAt = time.Now()
	return s.snap, nil
}

// fetch pulls the profile, repos, pinned repos, languages, and contribution
// calendar from GitHub and maps them into a ready-to-serve snapshot.
func (s *service) fetch(ctx context.Context) (*snapshot, error) {
	user, err := s.client.GetUser(ctx, s.username)
	if err != nil {
		return nil, err
	}

	repos, err := s.client.ListRepos(ctx, s.username)
	if err != nil {
		return nil, err
	}

	// Pinned repos are best-effort (require a token).
	pinnedSet := map[int64]bool{}
	if pinned, perr := s.client.ListPinned(ctx, s.username); perr != nil {
		log.Printf("github: pinned lookup failed (continuing): %v", perr)
	} else {
		for _, p := range pinned {
			pinnedSet[p.DatabaseID] = true
		}
	}

	// Contribution calendar is best-effort (requires a token).
	var contributions *ContributionCalendar
	if cal, cerr := s.client.Contributions(ctx, s.username); cerr != nil {
		log.Printf("github: contributions lookup failed (continuing): %v", cerr)
	} else {
		contributions = cal
	}

	// Aggregate stars and language usage across owned, non-fork repos.
	var totalStars int32
	langBytes := map[string]int64{}
	langRepoCount := map[string]int32{}
	for _, r := range repos {
		if r.Fork {
			continue
		}
		totalStars += r.Stars
		if r.Language != "" {
			langRepoCount[r.Language]++
		}
		// Detailed byte breakdown is best-effort (extra API call per repo).
		detail, derr := s.client.RepoLanguages(ctx, r.FullName)
		if derr != nil {
			log.Printf("github: languages for %s failed (continuing): %v", r.FullName, derr)
			continue
		}
		for lang, bytes := range detail {
			langBytes[lang] += bytes
		}
	}

	// Rank repos by stars then most recently pushed.
	sort.Slice(repos, func(i, j int) bool {
		if repos[i].Stars != repos[j].Stars {
			return repos[i].Stars > repos[j].Stars
		}
		return repos[i].PushedAt.After(repos[j].PushedAt)
	})

	pinnedRepos := make([]Repo, 0, len(pinnedSet))
	for _, r := range repos {
		if pinnedSet[r.ID] {
			pinnedRepos = append(pinnedRepos, r)
		}
	}

	languages := buildLanguageAggregate(langBytes, langRepoCount)

	return &snapshot{
		profile:       toProfileResponse(user, totalStars),
		repos:         toRepoResponses(repos, pinnedSet),
		pinned:        toRepoResponses(pinnedRepos, pinnedSet),
		languages:     toLanguageResponses(languages),
		contributions: toContributionsResponse(contributions),
	}, nil
}

// buildLanguageAggregate turns raw byte/count maps into ranked, percentage-scored rows.
func buildLanguageAggregate(langBytes map[string]int64, langRepoCount map[string]int32) []Language {
	// Union of language names seen either way.
	names := map[string]bool{}
	for k := range langBytes {
		names[k] = true
	}
	for k := range langRepoCount {
		names[k] = true
	}

	var totalBytes int64
	for _, b := range langBytes {
		totalBytes += b
	}
	var totalRepos int32
	for _, c := range langRepoCount {
		totalRepos += c
	}

	langs := make([]Language, 0, len(names))
	for name := range names {
		bytes := langBytes[name]
		count := langRepoCount[name]

		var percent float64
		switch {
		case totalBytes > 0:
			percent = float64(bytes) / float64(totalBytes) * 100
		case totalRepos > 0:
			percent = float64(count) / float64(totalRepos) * 100
		}

		langs = append(langs, Language{Name: name, Bytes: bytes, RepoCount: count, Percent: percent})
	}

	sort.Slice(langs, func(i, j int) bool {
		if langs[i].Bytes != langs[j].Bytes {
			return langs[i].Bytes > langs[j].Bytes
		}
		return langs[i].RepoCount > langs[j].RepoCount
	})
	return langs
}
