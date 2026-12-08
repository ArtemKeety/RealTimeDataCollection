package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"context"
	"fmt"
)

type GranularityService struct {
	repo           *repo.Repository
	session        *session.Storage
	txMgr          *repo.TransactionManager
	sessionManager *session.SessionManager
}

func NewGranularityService(repo *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager) *GranularityService {
	return &GranularityService{
		repo:           repo,
		session:        s,
		txMgr:          txMgr,
		sessionManager: session.NewSessionManager(s),
	}
}

func (s *GranularityService) Create(ctx context.Context, isAdmin bool, input *sh.CreateGranularity) (*model.Granularity, error) {
	if !isAdmin {
		return nil, fmt.Errorf("No access")
	}
	res, err := s.repo.Granularity.Create(ctx, input)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *GranularityService) Get(ctx context.Context, ID int64) (*model.Granularity, error) {
	res, err := s.repo.Granularity.Get(ctx, ID)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, fmt.Errorf("Granularity not found")
	}
	return res, nil
}

func (s *GranularityService) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Granularity, error) {
	res, err := s.repo.Granularity.GetAll(ctx, cursor)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *GranularityService) Update(ctx context.Context, isAdmin bool, m *model.Granularity) (*model.Granularity, error) {
	if !isAdmin {
		return nil, fmt.Errorf("No access")
	}
	res, err := s.repo.Granularity.Update(ctx, m)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *GranularityService) Delete(ctx context.Context, isAdmin bool, ID int64) error {
	if !isAdmin {
		return fmt.Errorf("No access")
	}
	if err := s.repo.Granularity.Delete(ctx, ID); err != nil {
		return err
	}
	return nil
}
