package service

import (
	"EnergyProject/internal/model"
	"EnergyProject/internal/repo"
	sh "EnergyProject/internal/schemes"
	session "EnergyProject/internal/session_storage"
	"context"
)

type IProfileService interface {
	Registry(ctx context.Context, profile *sh.CreateProfile) (*sh.AnswerTokens, error)
	Get(ctx context.Context, id int64) (*model.Profile, error)
	Login(ctx context.Context, profile *sh.CreateProfile) (*sh.AnswerTokens, error)
	Refresh(ctx context.Context, oldTokens *sh.Tokens) (*sh.AnswerTokens, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Profile, error)
	LogOut(ctx context.Context, oldTokens *sh.Tokens) error
}

type ICompanyService interface {
	Create(ctx context.Context, ownerID int64, input *sh.CreateCompany) (*model.Company, error)
	AddMember(ctx context.Context, isAdmin bool, profileID int64, input *sh.IncludeInCompany) error
	Get(ctx context.Context, id int64, isAdmin bool, profileID int64) (*model.Company, error)
	GetAll(ctx context.Context, cursor *sh.Cursor, admin bool, profileID int64) ([]model.Company, error)
}

type ITwinService interface {
	Create(ctx context.Context, profileID int64, isAdmin bool, input *sh.CreateTwin) (*model.Twin, error)
	GetAll(ctx context.Context, isAdmin bool, profileID int64, cursor *sh.Cursor) ([]model.Twin, error)
	Get(ctx context.Context, isAdmin bool, profileID, twinID int64) (*model.Twin, error)
	Delete(ctx context.Context, isAdmin bool, profileID, twinID int64) error
}

type IMeasurementService interface {
	Create(ctx context.Context, isAdmin bool, input *sh.CreateMeasurement) (*model.Measurement, error)
	Get(ctx context.Context, ID int64) (*model.Measurement, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Measurement, error)
	Update(ctx context.Context, isAdmin bool, m *model.Measurement) (*model.Measurement, error)
	Delete(ctx context.Context, isAdmin bool, ID int64) error
}

type IGranularityService interface {
	Create(ctx context.Context, isAdmin bool, input *sh.CreateGranularity) (*model.Granularity, error)
	Get(ctx context.Context, ID int64) (*model.Granularity, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Granularity, error)
	Update(ctx context.Context, isAdmin bool, m *model.Granularity) (*model.Granularity, error)
	Delete(ctx context.Context, isAdmin bool, ID int64) error
}

type IApiKeyService interface {
	Create(ctx context.Context, input *sh.CreateApiKey, profileID int64, isAdmin bool) (*sh.AnswerApiKey, error)
	Valid(ctx context.Context, key string) (int64, error)
	GetAll(ctx context.Context, profileID int64, isAdmin bool, cursor *sh.Cursor) (keys []model.ApiKey, err error)
	Get(ctx context.Context, profileID, ID int64, isAdmin bool) (keys *model.ApiKey, err error)
	Delete(ctx context.Context, profileID, ID int64, isAdmin bool) error
}

type IMeasurementValueService interface {
	InsertManyFull(ctx context.Context, isAdmin bool, values []sh.MeasurementValueFull) error
	InsertMany(ctx context.Context, twinID int64, values []sh.MeasurementValue) error
	Insert(ctx context.Context, twinID int64, value *sh.MeasurementValue) error
	ProcessBatch(ctx context.Context) error
	Get(ctx context.Context, v *sh.FindMeasurementValue) ([]model.MeasurementValue, error)
}

type Service struct {
	Profile          IProfileService
	Company          ICompanyService
	Twin             ITwinService
	Measurement      IMeasurementService
	Granularity      IGranularityService
	ApiKey           IApiKeyService
	MeasurementValue IMeasurementValueService
}

func NewService(r *repo.Repository, s *session.Storage, tr *repo.TransactionManager) *Service {
	manager := session.NewSessionManager(s)
	return &Service{
		Profile:          NewProfileService(r, s, tr, manager),
		Company:          NewCompanyService(r, s, tr, manager),
		Twin:             NewTwinService(r, s, tr, manager),
		Measurement:      NewMeasurementService(r, s, tr, manager),
		Granularity:      NewGranularityService(r, s, tr, manager),
		ApiKey:           NewApiKeyService(r, s, tr, manager),
		MeasurementValue: NewMeasurementValueService(r, s, tr, manager),
	}
}
