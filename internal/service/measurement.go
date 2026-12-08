package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"context"
	"fmt"
)

type MeasurementService struct {
	repo           *repo.Repository
	session        *session.Storage
	txMgr          *repo.TransactionManager
	sessionManager *session.SessionManager
}

func NewMeasurementService(repo *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager) *MeasurementService {
	return &MeasurementService{
		repo:           repo,
		session:        s,
		txMgr:          txMgr,
		sessionManager: session.NewSessionManager(s),
	}
}

func (s *MeasurementService) Create(ctx context.Context, isAdmin bool, input *sh.CreateMeasurement) (*model.Measurement, error) {
	if !isAdmin {
		return nil, fmt.Errorf("No access")
	}
	res, err := s.repo.Measurement.Create(ctx, input)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *MeasurementService) Get(ctx context.Context, ID int64) (*model.Measurement, error) {
	res, err := s.repo.Measurement.Get(ctx, ID)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, fmt.Errorf("Measurement not found")
	}
	return res, nil
}

func (s *MeasurementService) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Measurement, error) {
	res, err := s.repo.Measurement.GetAll(ctx, cursor)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *MeasurementService) Update(ctx context.Context, isAdmin bool, m *model.Measurement) (*model.Measurement, error) {
	if !isAdmin {
		return nil, fmt.Errorf("No access")
	}
	res, err := s.repo.Measurement.Update(ctx, m)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *MeasurementService) Delete(ctx context.Context, isAdmin bool, ID int64) error {
	if !isAdmin {
		return fmt.Errorf("No access")
	}
	if err := s.repo.Measurement.Delete(ctx, ID); err != nil {
		return err
	}
	return nil
}
