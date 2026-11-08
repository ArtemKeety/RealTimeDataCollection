package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryTwin struct {
	db *gorm.DB
}

func NewRepositoryTwin(db *gorm.DB) *RepositoryTwin {
	return &RepositoryTwin{
		db: db,
	}
}

func (r *RepositoryTwin) CountByCompany(ctx context.Context, companyID int64) (c int64, err error) {
	query := r.db.WithContext(ctx).Model(&model.Twin{})
	query = query.Where("company_id = ?", companyID).Count(&c)
	if err := query.Error; err != nil {
		return c, err
	}
	return c, nil
}

func (r *RepositoryTwin) CountByProfile(ctx context.Context, profileID int64) (c int64, err error) {
	query := r.db.WithContext(ctx).Model(&model.ProfileCompany{})
	query = query.Joins("JOIN energy_twin on energy_twin.company_id = profile_company.company_id ")
	query = query.Where("profile_company.profile_id = ?", profileID).Count(&c)
	if err := query.Error; err != nil {
		return c, err
	}
	return c, nil
}

func (r *RepositoryTwin) Create(ctx context.Context, input *sh.CreateTwin) (*model.Twin, error) {
	twin := &model.Twin{
		Name:      input.Name,
		CompanyID: input.CompanyID,
	}
	query := r.db.WithContext(ctx).Create(twin)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, AlreadyExists
	case err != nil:
		return nil, err
	default:
		return twin, nil
	}
}

func (r *RepositoryTwin) Get(ctx context.Context, ID int64) (*model.Twin, error) {
	twin := &model.Twin{}
	db := r.db.WithContext(ctx)
	query := db.Model(&model.Twin{})

	query = query.First(twin, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return twin, nil
	}
}

func (r *RepositoryTwin) GetByProfile(ctx context.Context, profileID, ID int64) (*model.Twin, error) {
	twin := &model.Twin{}
	db := r.db.WithContext(ctx)
	query := db.Model(&model.Twin{})

	access := db.Model(&model.ProfileCompany{})
	access = access.Select("company_id").Where("profile_id = ?", profileID)
	query = query.Where("energy_twin.company_id in (?)", access)

	query = query.First(twin, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return twin, nil
	}
}

func (r *RepositoryTwin) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Twin, error) {
	twins := make([]model.Twin, 0, cursor.Limit)
	db := r.db.WithContext(ctx)
	query := db.Model(&model.Twin{})
	if cursor.ID != nil {
		query = query.Where("energy_twin.id < ?", *cursor.ID)
	}
	query = query.Order("energy_twin.id DESC").Limit(cursor.Limit).Find(&twins)
	if err := query.Error; err != nil {
		return twins, err
	}
	return twins, nil
}

func (r *RepositoryTwin) GetAllByProfile(ctx context.Context, profileID int64, cursor *sh.Cursor) ([]model.Twin, error) {
	twins := make([]model.Twin, 0, cursor.Limit)
	db := r.db.WithContext(ctx)
	query := db.Model(&model.Twin{})

	access := db.Model(&model.ProfileCompany{})
	access = access.Select("company_id").Where("profile_id = ?", profileID)
	query = query.Where("energy_twin.company_id in (?)", access)

	if cursor.ID != nil {
		query = query.Where("energy_twin.id < ?", *cursor.ID)
	}
	query = query.Order("energy_twin.id DESC").Limit(cursor.Limit).Find(&twins)
	if err := query.Error; err != nil {
		return twins, err
	}
	return twins, nil
}

func (r *RepositoryTwin) ProfileHas(ctx context.Context, profileID, twinID int64) (exist bool, err error) {
	db := r.db.WithContext(ctx)

	sub := db.Model(&model.ProfileCompany{})
	sub = sub.Select("1")
	sub = sub.Joins("JOIN energy_twin ON energy_twin.company_id = profile_company.company_id")
	sub = sub.Where("energy_twin.id = ?", twinID).Where("profile_company.profile_id = ?", profileID)

	query := db.Raw("SELECT EXISTS(?)", sub).Scan(&exist)
	if err := query.Error; err != nil {
		return exist, err
	}
	return exist, nil
}

func (r *RepositoryTwin) Delete(ctx context.Context, twinID int64) error {
	db := r.db.WithContext(ctx)
	query := db.Delete(&model.Twin{}, twinID)
	if err := query.Error; err != nil {
		return err
	}
	if query.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *RepositoryTwin) LockByID(ctx context.Context, ID int64) error {
	lock := r.db.WithContext(ctx)
	lock = lock.Clauses(clause.Locking{Strength: "Update"}).First(&model.Twin{}, ID)
	if err := lock.Error; err != nil {
		return err
	}
	return nil
}
