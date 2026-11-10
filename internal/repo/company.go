package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryCompany struct {
	db *gorm.DB
}

func NewRepositoryCompany(db *gorm.DB) *RepositoryCompany {
	return &RepositoryCompany{
		db: db,
	}
}

func (r *RepositoryCompany) CountByProfile(ctx context.Context, ownerID int64) (c int64, err error) {
	db := r.db.WithContext(ctx).Model(&model.Company{})
	getCount := db.Where("owner_id = ?", ownerID).Count(&c)
	if err := getCount.Error; err != nil {
		return c, err
	}
	return c, nil
}

func (r *RepositoryCompany) Create(ctx context.Context, ownerID int64, input *sh.CreateCompany) (*model.Company, error) {
	company := &model.Company{
		Name:    input.Name,
		OwnerID: ownerID,
	}
	query := r.db.WithContext(ctx).Create(company)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, AlreadyExists
	case err != nil:
		return nil, err
	default:
		return company, nil
	}
}

func (r *RepositoryCompany) IsOwner(ctx context.Context, profileID, CompanyID int64) (exist bool, err error) {
	db := r.db.WithContext(ctx)

	sub := db.Model(&model.Company{})
	sub = sub.Select("1")
	sub = sub.Where("owner_id = ?", profileID)
	sub = sub.Where("id = ?", CompanyID)

	query := db.Raw("SELECT EXISTS(?)", sub).Scan(&exist)
	if err := query.Error; err != nil {
		return exist, err
	}
	return exist, nil
}

func (r *RepositoryCompany) IsMember(ctx context.Context, profileID, CompanyID int64) (exist bool, err error) {
	db := r.db.WithContext(ctx)

	sub := db.Model(&model.ProfileCompany{})
	sub = sub.Select("1")
	sub = sub.Where("profile_id = ?", profileID)
	sub = sub.Where("company_id = ?", CompanyID)

	query := db.Raw("SELECT EXISTS(?)", sub).Scan(&exist)
	if err := query.Error; err != nil {
		return exist, err
	}
	return exist, nil
}

func (r *RepositoryCompany) AddMember(ctx context.Context, input *sh.IncludeInCompany) error {
	add := &model.ProfileCompany{
		ProfileID: input.ProfileID,
		CompanyID: input.CompanyID,
	}
	query := r.db.WithContext(ctx).Create(add)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return AlreadyExists
	case err != nil:
		return err
	default:
		return nil
	}
}

func (r *RepositoryCompany) Get(ctx context.Context, ID int64) (*model.Company, error) {
	company := &model.Company{}
	db := r.db.WithContext(ctx)
	query := db.Model(company)
	query = query.First(company, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return company, nil
	}
}

func (r *RepositoryCompany) GetByProfile(ctx context.Context, ID int64, profileID int64) (*model.Company, error) {
	company := &model.Company{}
	db := r.db.WithContext(ctx)
	query := db.Model(company)

	access := db.Model(&model.ProfileCompany{})
	access = access.Select("company_id").Where("profile_id = ?", profileID)
	query = query.Where("company.id IN (?)", access)

	query = query.First(company, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return company, nil
	}
}

func (r *RepositoryCompany) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Company, error) {
	company := make([]model.Company, 0, cursor.Limit)
	db := r.db.WithContext(ctx)
	query := db.Model(&model.Company{})
	if cursor.ID != nil {
		query = query.Where("company.id < ?", *cursor.ID)
	}
	query = query.Order("company.id DESC").Limit(cursor.Limit).Find(&company)
	if err := query.Error; err != nil {
		return company, err
	}
	return company, nil
}

func (r *RepositoryCompany) GetAllByProfile(ctx context.Context, cursor *sh.Cursor, profileID int64) ([]model.Company, error) {
	company := make([]model.Company, 0, cursor.Limit)
	db := r.db.WithContext(ctx)
	query := db.Model(&model.Company{})

	access := db.Model(&model.ProfileCompany{})
	access = access.Select("company_id").Where("profile_id = ?", profileID)
	query = query.Where("company.id IN (?)", access)

	if cursor.ID != nil {
		query = query.Where("company.id < ?", *cursor.ID)
	}
	query = query.Order("company.id DESC").Limit(cursor.Limit).Find(&company)
	if err := query.Error; err != nil {
		return company, err
	}
	return company, nil
}

func (r *RepositoryCompany) LockByID(ctx context.Context, ID int64) error {
	lock := r.db.WithContext(ctx)
	lock = lock.Clauses(clause.Locking{Strength: "Update"}).First(&model.Company{}, ID)
	if err := lock.Error; err != nil {
		return err
	}
	return nil
}
