package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"context"
	"fmt"
	"os"
	"strconv"
)

type CompanyService struct {
	repo           *repo.Repository
	session        *session.Storage
	txMgr          *repo.TransactionManager
	sessionManager *session.SessionManager
	maxCompany     int64
}

func NewCompanyService(repo *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager) *CompanyService {
	maxCompany, err := strconv.ParseInt(os.Getenv("MAX_COMPANY"), 10, 64)
	if err != nil {
		panic(err.Error())
	}
	return &CompanyService{
		repo:           repo,
		session:        s,
		maxCompany:     maxCompany,
		txMgr:          txMgr,
		sessionManager: session.NewSessionManager(s),
	}
}

func (s *CompanyService) Create(ctx context.Context, ownerID int64, input *sh.CreateCompany) (*model.Company, error) {
	result, err := s.txMgr.WithResult(ctx, func(ctx context.Context, repo *repo.Repository) (*model.Company, error) {
		if err := repo.Profile.LockByID(ctx, ownerID); err != nil {
			return nil, err
		}
		count, err := repo.Company.CountByProfile(ctx, ownerID)
		if err != nil {
			return nil, err
		}
		if count >= s.maxCompany {
			return nil, fmt.Errorf("limit exceeded, max company - %d", s.maxCompany)
		}
		company, err := repo.Company.Create(ctx, ownerID, input)
		if err != nil {
			return nil, err
		}
		addMember := &sh.IncludeInCompany{
			ProfileID: ownerID,
			CompanyID: company.ID,
		}
		if err := repo.Company.AddMember(ctx, addMember); err != nil {
			return nil, err
		}
		return company, nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *CompanyService) AddMember(ctx context.Context, isAdmin bool, profileID int64, input *sh.IncludeInCompany) error {
	err := s.txMgr.With(ctx, func(ctx context.Context, repo *repo.Repository) error {
		ok, err := repo.Company.IsOwner(ctx, profileID, input.CompanyID)
		if err != nil {
			return err
		}
		if !ok && !isAdmin {
			return fmt.Errorf("user %d doesn`t have access to company %d", profileID, input.CompanyID)
		}
		if err := repo.Company.AddMember(ctx, input); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

func (s *CompanyService) Get(ctx context.Context, id int64, isAdmin bool, profileID int64) (company *model.Company, err error) {
	if isAdmin {
		company, err = s.repo.Company.Get(ctx, id)
	} else {
		company, err = s.repo.Company.GetByProfile(ctx, id, profileID)
	}
	if err != nil {
		return nil, err
	}
	if company == nil {
		return nil, fmt.Errorf("company %d not found", id)
	}
	return company, nil
}

func (s *CompanyService) GetAll(ctx context.Context, cursor *sh.Cursor, isAdmin bool, profileID int64) (company []model.Company, err error) {
	if isAdmin {
		company, err = s.repo.Company.GetAll(ctx, cursor)
	} else {
		company, err = s.repo.Company.GetAllByProfile(ctx, cursor, profileID)
	}
	if err != nil {
		return nil, err
	}
	return company, nil
}
