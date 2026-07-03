package github

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// GetProfile godoc
// @Summary Get GitHub profile
// @Description Returns the GitHub profile snapshot (followers, total stars, etc.).
// @Tags Github
// @Produce json
// @Success 200 {object} ProfileResponse
// @Failure 502 {object} map[string]string "error: upstream github error"
// @Router /github/profile [get]
func (h *Handler) GetProfile(c *gin.Context) {
	profile, err := h.service.GetProfile(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch github profile: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, profile)
}

// GetRepos godoc
// @Summary List GitHub repositories
// @Description Returns repositories, ranked by stars then most recently pushed.
// @Tags Github
// @Produce json
// @Success 200 {array} RepoResponse
// @Failure 502 {object} map[string]string "error: upstream github error"
// @Router /github/repos [get]
func (h *Handler) GetRepos(c *gin.Context) {
	repos, err := h.service.GetRepos(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch github repos: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, repos)
}

// GetPinned godoc
// @Summary List pinned GitHub repositories
// @Description Returns the user's pinned/featured repositories.
// @Tags Github
// @Produce json
// @Success 200 {array} RepoResponse
// @Failure 502 {object} map[string]string "error: upstream github error"
// @Router /github/pinned [get]
func (h *Handler) GetPinned(c *gin.Context) {
	repos, err := h.service.GetPinned(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch pinned repos: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, repos)
}

// GetLanguages godoc
// @Summary Get GitHub language breakdown
// @Description Returns aggregated language usage across all non-fork repositories.
// @Tags Github
// @Produce json
// @Success 200 {array} LanguageResponse
// @Failure 502 {object} map[string]string "error: upstream github error"
// @Router /github/languages [get]
func (h *Handler) GetLanguages(c *gin.Context) {
	langs, err := h.service.GetLanguages(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch languages: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, langs)
}

// GetContributions godoc
// @Summary Get GitHub contribution calendar
// @Description Returns the rolling ~12-month contribution graph (per-day counts and intensity levels).
// @Tags Github
// @Produce json
// @Success 200 {object} ContributionsResponse
// @Failure 502 {object} map[string]string "error: upstream github error"
// @Router /github/contributions [get]
func (h *Handler) GetContributions(c *gin.Context) {
	contributions, err := h.service.GetContributions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch contributions: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, contributions)
}
