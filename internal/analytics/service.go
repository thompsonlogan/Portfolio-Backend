package analytics

import (
	"errors"

	"api/internal/data/model"

	"gorm.io/gorm"
)

type Service interface {
	AddVisit(visit *model.PortfolioVisit) error
	AddGithubVisit(visit *model.PortfolioVisit) error
	AddLinkedinVisit(visit *model.PortfolioVisit) error
	AddResumeDownload(visit *model.PortfolioVisit) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) AddVisit(visit *model.PortfolioVisit) error {
	existingVisit, err := s.repo.GetVisitByIpAndSource(visit.IP, visit.Source)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			visit.VisitCount = 1
			return s.repo.AddVisit(visit)
		}
		return err
	}

	existingVisit.VisitCount++
	return s.repo.UpdateVisit(existingVisit)
}

func (s *service) AddGithubVisit(visit *model.PortfolioVisit) error {
	existingVisit, err := s.repo.GetVisitByIpAndSource(visit.IP, visit.Source)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			visit.VisitCount = 1
			visit.GithubVisitCount = 1
			return s.repo.AddVisit(visit)
		}
		return err
	}

	existingVisit.GithubVisitCount++
	return s.repo.UpdateVisit(existingVisit)
}

func (s *service) AddLinkedinVisit(visit *model.PortfolioVisit) error {
	existingVisit, err := s.repo.GetVisitByIpAndSource(visit.IP, visit.Source)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			visit.VisitCount = 1
			visit.LinkedinVisitCount = 1
			return s.repo.AddVisit(visit)
		}
		return err
	}

	existingVisit.LinkedinVisitCount++
	return s.repo.UpdateVisit(existingVisit)
}

func (s *service) AddResumeDownload(visit *model.PortfolioVisit) error {
	existingVisit, err := s.repo.GetVisitByIpAndSource(visit.IP, visit.Source)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			visit.VisitCount = 1
			visit.ResumeDownloadCount = 1
			return s.repo.AddVisit(visit)
		}
		return err
	}

	existingVisit.ResumeDownloadCount++
	return s.repo.UpdateVisit(existingVisit)
}
