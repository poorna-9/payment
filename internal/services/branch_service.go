package service

import (
	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"
)

type BranchService struct {
	repo *repository.BranchRepository
}

func NewBranchService(repo *repository.BranchRepository) *BranchService {
	return &BranchService{repo: repo}
}

func (s *BranchService) CreateBranch(branchName, branchAddress, branchCode, branchIFSC, branchMICR, branchContact, branchEmail, branchDistrict, branchstate, branchCountry string) error {
	branch := &models.Branch{
		Name:     branchName,
		Address:  branchAddress,
		Code:     branchCode,
		IFSC:     branchIFSC,
		MICR:     branchMICR,
		Contact:  branchContact,
		Email:    branchEmail,
		District: branchDistrict,
		State:    branchstate,
		Country:  branchCountry,
	}
	return s.repo.AddBranch(branch)
}

func (s *BranchService) GetBranchByID(branchID string) (*models.Branch, error) {
	return s.repo.GetBranchByID(branchID)
}

func (s *BranchService) UpdateBranch(branchName, branchAddress, branchCode, branchIFSC, branchMICR, branchContact, branchEmail, branchDistrict, branchstate, branchCountry string, branchID string) error {
	branch, err := s.repo.GetBranchByID(branchID)
	if err != nil {
		return err
	}
	branch.Name = branchName
	branch.Address = branchAddress
	branch.Code = branchCode
	branch.IFSC = branchIFSC
	branch.MICR = branchMICR
	branch.Contact = branchContact
	branch.Email = branchEmail
	branch.District = branchDistrict
	branch.State = branchstate
	branch.Country = branchCountry
	return s.repo.UpdateBranch(branch)
}

func (s *BranchService) DeleteBranch(branchID string) error {
	return s.repo.DeleteBranch(branchID)
}

func (s *BranchService) GetAllBranches() ([]*models.Branch, error) {
	return s.repo.GetAllBranches()
}

func (s *BranchService) GetBranchesByDistrict(district string) ([]*models.Branch, error) {
	return s.repo.GetBranchesByDistrict(district)
}

func (s *BranchService) GetBranchesByState(state string) ([]*models.Branch, error) {
	return s.repo.GetBranchesByState(state)
}

func (s *BranchService) GetBranchesByCountry(country string) ([]*models.Branch, error) {
	return s.repo.GetBranchesByCountry(country)
}

func (s *BranchService) GetBranchesByIFSC(ifsc string) ([]*models.Branch, error) {
	return s.repo.GetBranchesByIFSC(ifsc)
}
