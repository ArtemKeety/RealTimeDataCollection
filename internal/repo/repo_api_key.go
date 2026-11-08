package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"
	"errors"

	"gorm.io/gorm"
)

type RepositoryAPIKey struct {
	db *gorm.DB
}

func NewRepositoryAPIKey(db *gorm.DB) *RepositoryAPIKey {
	return &RepositoryAPIKey{
		db: db,
	}
}

func (r *RepositoryAPIKey) Create(ctx context.Context, input *sh.CreateApiKey, profileID int64) (*model.ApiKey, error) {
	key := &model.ApiKey{
		ProfileID: profileID,
		TwinID:    input.TwinID,
		HashKey:   input.HashKey,
	}
	query := r.db.WithContext(ctx).Create(key)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, AlreadyExists
	case err != nil:
		return nil, err
	default:
		return key, nil
	}
}

func (r *RepositoryAPIKey) Get(ctx context.Context, ID int64) (*model.ApiKey, error) {
	key := &model.ApiKey{}
	db := r.db.WithContext(ctx)
	query := db.Model(&model.ApiKey{})
	query = query.First(key, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return key, nil
	}
}

func (r *RepositoryAPIKey) GetByProfile(ctx context.Context, profileID, ID int64) (*model.ApiKey, error) {
	apiKey := &model.ApiKey{}
	db := r.db.WithContext(ctx)
	query := db.Model(&model.ApiKey{})

	query = query.Joins("JOIN energy_twin on energy_twin.id = api_key.twin_id")
	query = query.Joins("JOIN profile_company on profile_company.company_id = energy_twin.company_id")
	query = query.Where("profile_company.profile_id = ?", profileID)

	query = query.First(apiKey, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return apiKey, nil
	}
}

func (r *RepositoryAPIKey) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.ApiKey, error) {
	keys := make([]model.ApiKey, 0, cursor.Limit)
	db := r.db.WithContext(ctx)
	query := db.Model(&model.ApiKey{})
	if cursor.ID != nil {
		query = query.Where("api_key.id < ?", *cursor.ID)
	}
	query = query.Order("api_key.id DESC").Limit(cursor.Limit).Find(&keys)
	if err := query.Error; err != nil {
		return keys, err
	}
	return keys, nil
}

func (r *RepositoryAPIKey) GetAllByProfile(ctx context.Context, cursor *sh.Cursor, profileID int64) ([]model.ApiKey, error) {
	keys := make([]model.ApiKey, 0, cursor.Limit)
	db := r.db.WithContext(ctx)
	query := db.Model(&model.ApiKey{})
	if cursor.ID != nil {
		query = query.Where("api_key.id < ?", *cursor.ID)
	}

	query = query.Joins("JOIN energy_twin on energy_twin.id = api_key.twin_id")
	query = query.Joins("JOIN profile_company on profile_company.company_id = energy_twin.company_id")
	query = query.Where("profile_company.profile_id = ?", profileID)

	query = query.Order("api_key.id DESC").Limit(cursor.Limit).Find(&keys)
	if err := query.Error; err != nil {
		return keys, err
	}
	return keys, nil
}

func (r *RepositoryAPIKey) CountByTwin(ctx context.Context, twinID int64) (c int64, err error) {
	db := r.db.WithContext(ctx).Model(&model.ApiKey{})
	query := db.Where("twin_id = ?", twinID).Count(&c)
	if err := query.Error; err != nil {
		return c, err
	}
	return c, nil
}

func (r *RepositoryAPIKey) FindTwinIDByHashKey(ctx context.Context, hashKey string) (int64, error) {
	apiKey := &model.ApiKey{}
	db := r.db.WithContext(ctx)
	query := db.Select("twin_id")
	query = query.Where("hash_key = ?", hashKey)
	query = query.Take(apiKey)
	if err := query.Error; err != nil {
		return 0, err
	}
	return apiKey.TwinID, nil
}

func (r *RepositoryAPIKey) Delete(ctx context.Context, ID int64) error {
	db := r.db.WithContext(ctx)
	query := db.Delete(&model.ApiKey{}, ID)
	if err := query.Error; err != nil {
		return err
	}
	if query.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *RepositoryAPIKey) HasAccess(ctx context.Context, profileID, ID int64) (exist bool, err error) {
	db := r.db.WithContext(ctx)

	sub := db.Model(&model.ApiKey{})
	sub = sub.Select("1")
	sub = sub.Joins("JOIN energy_twin on energy_twin.id = api_key.twin_id")
	sub = sub.Joins("JOIN profile_company on profile_company.company_id = energy_twin.company_id")
	sub = sub.Where("profile_company.profile_id = ?", profileID)
	sub = sub.Where("api_key.id = ?", ID)

	query := db.Raw("SELECT EXISTS(?)", sub).Scan(&exist)
	if err := query.Error; err != nil {
		return exist, err
	}

	return exist, nil
}
