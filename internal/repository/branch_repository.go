package repository

import (
	"github.com/poorna-9/payment/internal/models"

	"gorm.io/gorm"
)

type BranchRepository struct {
	db *gorm.DB
}

func NewBranchRepository(db *gorm.DB) *BranchRepository {
	return &BranchRepository{db: db}
}

func (r *BranchRepository) AddBranch(branch *models.Branch) error {
	return r.db.Create(branch).Error
}

func (r *BranchRepository) GetBranchByID(branchID string) (*models.Branch, error) {
	var branch models.Branch
	if err := r.db.Where("id = ?", branchID).First(&branch).Error; err != nil {
		return nil, err
	}
	return &branch, nil
}

func (r *BranchRepository) GetAllBranches() ([]*models.Branch, error) {
	var branches []*models.Branch
	if err := r.db.Find(&branches).Error; err != nil {
		return nil, err
	}
	return branches, nil
}

func (r *BranchRepository) GetBranchesByDistrict(district string) ([]*models.Branch, error) {
	var branches []*models.Branch
	if err := r.db.Where("district = ?", district).Find(&branches).Error; err != nil {
		return nil, err
	}
	return branches, nil
}

func (r *BranchRepository) GetBranchesByState(state string) ([]*models.Branch, error) {
	var branches []*models.Branch
	if err := r.db.Where("state = ?", state).Find(&branches).Error; err != nil {
		return nil, err
	}
	return branches, nil
}

func (r *BranchRepository) UpdateBranch(branch *models.Branch) error {
	return r.db.Save(branch).Error
}

func (r *BranchRepository) DeleteBranch(branchID string) error {
	return r.db.Delete(&models.Branch{}, "id = ?", branchID).Error
}

func (r *BranchRepository) GetBranchesByCountry(country string) ([]*models.Branch, error) {
	var branches []*models.Branch
	if err := r.db.Where("country = ?", country).Find(&branches).Error; err != nil {
		return nil, err
	}
	return branches, nil
}

func (r *BranchRepository) GetBranchesByIFSC(ifsc string) ([]*models.Branch, error) {
	var branches []*models.Branch
	if err := r.db.Where("ifsc = ?", ifsc).Find(&branches).Error; err != nil {
		return nil, err
	}
	return branches, nil
}
