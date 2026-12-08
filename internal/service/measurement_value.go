package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"EnergyProject/utils"
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrEmptyValues = errors.New("measurement values: empty slice")

type MeasurementValueService struct {
	repo           *repo.Repository
	session        *session.Storage
	txMgr          *repo.TransactionManager
	sessionManager *session.SessionManager
}

func NewMeasurementValueService(r *repo.Repository, s *session.Storage, txMgr *repo.TransactionManager) *MeasurementValueService {
	return &MeasurementValueService{
		repo:           r,
		session:        s,
		txMgr:          txMgr,
		sessionManager: session.NewSessionManager(s),
	}
}

func (s *MeasurementValueService) InsertManyFull(ctx context.Context, isAdmin bool, values []sh.MeasurementValueFull) error {
	if len(values) == 0 {
		return ErrEmptyValues
	}
	if !isAdmin {
		return fmt.Errorf("only admin")
	}
	models := make([]model.MeasurementValue, len(values))
	for i := range values {
		models[i] = model.MeasurementValue{
			TwinID:        values[i].TwinId,
			GranularityID: values[i].GranularityID,
			MeasurementID: values[i].MeasurementID,
			Time:          values[i].Time,
			Value:         values[i].Value,
		}
	}
	if err := s.session.MeasurementValue.EnqueueBatch(ctx, models); err != nil {
		return err
	}
	return nil
}

func (s *MeasurementValueService) InsertMany(ctx context.Context, twinID int64, values []sh.MeasurementValue) error {
	if len(values) == 0 {
		return ErrEmptyValues
	}
	models := make([]model.MeasurementValue, len(values))
	for i := range values {
		models[i] = model.MeasurementValue{
			TwinID:        twinID,
			GranularityID: values[i].GranularityID,
			MeasurementID: values[i].MeasurementID,
			Time:          values[i].Time,
			Value:         values[i].Value,
		}
	}
	if err := s.session.MeasurementValue.EnqueueBatch(ctx, models); err != nil {
		return err
	}
	return nil
}

func (s *MeasurementValueService) Insert(ctx context.Context, twinID int64, value *sh.MeasurementValue) error {
	m := &model.MeasurementValue{
		TwinID:        twinID,
		GranularityID: value.GranularityID,
		MeasurementID: value.MeasurementID,
		Time:          value.Time,
		Value:         value.Value,
	}
	if err := s.session.MeasurementValue.Enqueue(ctx, m); err != nil {
		return err
	}
	return nil
}

func (s *MeasurementValueService) ProcessBatch(ctx context.Context) error {
	unique, err := utils.GenerateUniqueString(32)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("values:%d:%s", time.Now().Unix(), unique)
	models, err := s.session.MeasurementValue.ClaimBatch(ctx, key)
	if err != nil {
		return err
	}
	if err := s.repo.MeasurementValue.Add(ctx, models); err != nil {
		return err
	}
	if err := s.session.MeasurementValue.Ack(ctx, key); err != nil {
		return err
	}
	return nil
}

func (s *MeasurementValueService) Get(ctx context.Context, v *sh.FindMeasurementValue) ([]model.MeasurementValue, error) {
	res, err := s.repo.MeasurementValue.Get(ctx, v)
	if err != nil {
		return nil, err
	}
	return res, nil
}
