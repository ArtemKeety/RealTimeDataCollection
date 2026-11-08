package repo

import (
	sh "EnergyProject/internal/schemes"
	"context"
	"errors"

	"EnergyProject/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	AlreadyExists = errors.New("already exists")
)

type RepositoryProfile struct {
	db *gorm.DB
}

func NewRepositoryProfile(db *gorm.DB) *RepositoryProfile {
	return &RepositoryProfile{db: db}
}

func (r *RepositoryProfile) Exists(ctx context.Context, input *sh.CreateProfile) (*model.Profile, error) {
	profile := &model.Profile{}
	db := r.db.WithContext(ctx)
	query := db.Where("login = ?", input.Login)
	if input.Email != "" {
		query = query.Or("email = ?", input.Email)
	}
	query = query.First(profile)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return profile, nil
	}
}

func (r *RepositoryProfile) Create(ctx context.Context, input *sh.CreateProfile) (*model.Profile, error) {
	profile := &model.Profile{
		Login:        input.Login,
		Email:        input.Email,
		PasswordHash: input.Password,
	}
	query := r.db.WithContext(ctx).Create(profile)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, AlreadyExists
	case err != nil:
		return nil, err
	default:
		return profile, nil
	}
}

func (r *RepositoryProfile) Get(ctx context.Context, ID int64) (*model.Profile, error) {
	profile := &model.Profile{}
	query := r.db.WithContext(ctx).First(profile, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return profile, nil
	}
}

func (r *RepositoryProfile) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Profile, error) {
	profiles := make([]model.Profile, 0, cursor.Limit)
	query := r.db.WithContext(ctx).Model(&model.Profile{})
	if cursor.ID != nil {
		query = query.Where("id < ?", *cursor.ID)
	}
	query = query.Order("id DESC").Limit(cursor.Limit).Find(&profiles)
	if err := query.Error; err != nil {
		return profiles, err
	}
	return profiles, nil
}

func (r *RepositoryProfile) LockByID(ctx context.Context, ID int64) error {
	lock := r.db.WithContext(ctx)
	lock = lock.Clauses(clause.Locking{Strength: "UPDATE"}).First(&model.Profile{}, ID)
	if err := lock.Error; err != nil {
		return err
	}
	return nil
}
