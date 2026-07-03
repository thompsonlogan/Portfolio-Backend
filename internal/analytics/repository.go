package analytics

import (
	"api/internal/data/model"

	"gorm.io/gorm"
)

type Repository interface {
	GetVisitByIpAndSource(ip string, src string) (*model.PortfolioVisit, error)
	AddVisit(visit *model.PortfolioVisit) error
	UpdateVisit(visit *model.PortfolioVisit) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetVisitByIpAndSource(ip string, source string) (*model.PortfolioVisit, error) {
	var visit model.PortfolioVisit
	if err := r.db.Where("ip = ? AND source = ?", ip, source).First(&visit).Error; err != nil {
		return nil, err
	}
	return &visit, nil
}

func (r *repository) AddVisit(visit *model.PortfolioVisit) error {
	return r.db.
		Where("ip = ? AND source = ?", visit.IP, visit.Source).
		FirstOrCreate(visit).
		Error
}

func (r *repository) UpdateVisit(visit *model.PortfolioVisit) error {
	return r.db.Model(visit).Updates(visit).Error
}
