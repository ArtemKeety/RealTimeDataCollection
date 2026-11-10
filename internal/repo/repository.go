package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"

	"gorm.io/gorm"
)

type IProfileRepository interface {
	LockByID(ctx context.Context, ID int64) error
	Create(ctx context.Context, input *sh.CreateProfile) (*model.Profile, error)
	Exists(ctx context.Context, input *sh.CreateProfile) (*model.Profile, error)
	Get(ctx context.Context, ID int64) (*model.Profile, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Profile, error)
}

type IRepositoryCompany interface {
	LockByID(ctx context.Context, ID int64) error
	Create(ctx context.Context, ownerID int64, input *sh.CreateCompany) (*model.Company, error)
	AddMember(ctx context.Context, input *sh.IncludeInCompany) error
	Get(ctx context.Context, ID int64) (*model.Company, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Company, error)
	IsOwner(ctx context.Context, profileID, CompanyID int64) (bool, error)
	IsMember(ctx context.Context, profileID, CompanyID int64) (bool, error)
	CountByProfile(ctx context.Context, ownerID int64) (int64, error)
	GetByProfile(ctx context.Context, ID int64, profileID int64) (*model.Company, error)
	GetAllByProfile(ctx context.Context, cursor *sh.Cursor, profileID int64) ([]model.Company, error)
}

type IRepositoryTwin interface {
	CountByCompany(ctx context.Context, companyID int64) (int64, error)
	CountByProfile(ctx context.Context, profileID int64) (int64, error)
	Create(ctx context.Context, input *sh.CreateTwin) (*model.Twin, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Twin, error)
	Get(ctx context.Context, ID int64) (*model.Twin, error)
	ProfileHas(ctx context.Context, profileID, twinID int64) (bool, error)
	Delete(ctx context.Context, twinID int64) error
	GetByProfile(ctx context.Context, profileID, ID int64) (*model.Twin, error)
	GetAllByProfile(ctx context.Context, profileID int64, cursor *sh.Cursor) ([]model.Twin, error)
	LockByID(ctx context.Context, ID int64) error
}

type IRepositoryMeasurement interface {
	Create(ctx context.Context, input *sh.CreateMeasurement) (*model.Measurement, error)
	Get(ctx context.Context, ID int64) (*model.Measurement, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Measurement, error)
	Update(ctx context.Context, m *model.Measurement) (*model.Measurement, error)
	Delete(ctx context.Context, ID int64) error
}

type IRepositoryGranularity interface {
	Create(ctx context.Context, input *sh.CreateGranularity) (*model.Granularity, error)
	Get(ctx context.Context, ID int64) (*model.Granularity, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Granularity, error)
	Update(ctx context.Context, m *model.Granularity) (*model.Granularity, error)
	Delete(ctx context.Context, ID int64) error
}

type IRepositoryApiKey interface {
	Delete(ctx context.Context, ID int64) error
	Create(ctx context.Context, input *sh.CreateApiKey, profileID int64) (*model.ApiKey, error)
	Get(ctx context.Context, ID int64) (*model.ApiKey, error)
	GetByProfile(ctx context.Context, profileID, ID int64) (*model.ApiKey, error)
	GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.ApiKey, error)
	GetAllByProfile(ctx context.Context, cursor *sh.Cursor, profileID int64) ([]model.ApiKey, error)
	CountByTwin(ctx context.Context, twinID int64) (c int64, err error)
	FindTwinIDByHashKey(ctx context.Context, hashKey string) (twinID int64, err error)
	HasAccess(ctx context.Context, profileID, ID int64) (exist bool, err error)
}

type IRepositoryMeasurementValue interface {
	Add(ctx context.Context, values []model.MeasurementValue) error
	Get(ctx context.Context, v *sh.FindMeasurementValue) ([]model.MeasurementValue, error)
}

type Repository struct {
	Twin             IRepositoryTwin
	Profile          IProfileRepository
	Company          IRepositoryCompany
	Measurement      IRepositoryMeasurement
	Granularity      IRepositoryGranularity
	ApiKey           IRepositoryApiKey
	MeasurementValue IRepositoryMeasurementValue
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		Twin:             NewRepositoryTwin(db),
		Profile:          NewRepositoryProfile(db),
		Company:          NewRepositoryCompany(db),
		Measurement:      NewRepositoryMeasurement(db),
		Granularity:      NewRepoGranularity(db),
		ApiKey:           NewRepositoryAPIKey(db),
		MeasurementValue: NewRepositoryMeasurementValue(db),
	}
}
