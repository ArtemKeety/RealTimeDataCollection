package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"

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
		CompanyID: input.CompanyID,
		HashKey:   input.HashKey,
	}
	query := r.db.WithContext(ctx).Create(key)
	if err := query.Error; err != nil {
		return nil, err
	}
	return key, nil
}

func (r *RepositoryAPIKey) Get(ctx context.Context, ID int64) (*model.ApiKey, error) {
	key := &model.ApiKey{}
	db := r.db.WithContext(ctx)
	query := db.Model(&model.ApiKey{})
	query = query.First(key, ID)
	if err := query.Error; err != nil {
		return nil, err
	}
	return key, nil
}

func (r *RepositoryAPIKey) GetByProfile(ctx context.Context, profileID, ID int64) (*model.ApiKey, error) {
	key := &model.ApiKey{}
	db := r.db.WithContext(ctx)
	query := db.Model(&model.ApiKey{})

	access := db.Model(&model.ProfileCompany{})
	access = access.Select("company_id").Where("profile_id = ?", profileID)
	sub := db.Where("api_key.profile_id = ?", profileID)
	sub = sub.Or("api_key.company_id in (?)", access)
	query = query.Where(sub)

	query = query.First(key, ID)
	if err := query.Error; err != nil {
		return nil, err
	}
	return key, nil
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

	access := db.Model(&model.ProfileCompany{})
	access = access.Select("company_id").Where("profile_id = ?", profileID)
	sub := db.Where("api_key.profile_id = ?", profileID)
	sub = sub.Or("api_key.company_id in (?)", access)
	query = query.Where(sub)

	query = query.Order("api_key.id DESC").Limit(cursor.Limit).Find(&keys)
	if err := query.Error; err != nil {
		return keys, err
	}
	return keys, nil
}

func (r *RepositoryAPIKey) CountByCompany(ctx context.Context, companyID int64) (c int64, err error) {
	db := r.db.WithContext(ctx).Model(&model.ApiKey{})
	query := db.Where("company_id = ?", companyID).Count(&c)
	if err := query.Error; err != nil {
		return c, err
	}
	return c, nil
}

func (r *RepositoryAPIKey) Exist(ctx context.Context, hashKey string) (exist bool, err error) {
	db := r.db.WithContext(ctx)

	sub := db.Model(&model.ApiKey{})
	sub = sub.Select("1")
	sub = sub.Where("hash key = ?", hashKey)

	query := db.Raw("SELECT EXISTS(?)", sub).Scan(&exist)
	if err := query.Error; err != nil {
		return exist, err
	}
	return exist, nil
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

func (r *RepositoryAPIKey) IsOwner(ctx context.Context, profileID, ID int64) (exist bool, err error) {
	db := r.db.WithContext(ctx)
	sub := db.Model(&model.ApiKey{})
	sub = sub.Select("1")
	sub = sub.Where("profile_id = ?", profileID)
	sub = sub.Where("id = ?", ID)

	query := db.Raw("SELECT EXISTS(?)", sub).Scan(&exist)
	if err := query.Error; err != nil {
		return exist, err
	}

	return exist, nil
}
