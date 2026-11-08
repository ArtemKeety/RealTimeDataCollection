package repo

import (
	"EnergyProject/internal/model"
	"testing"

	"github.com/libtnb/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewRepositoryTest(t *testing.T) *Repository {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB(): %v", err)
	}
	sqlDB.SetMaxOpenConns(1)

	models := []interface{}{
		&model.Profile{},
		&model.Company{},
		&model.ProfileCompany{},
		&model.Twin{},
		&model.Measurement{},
		&model.Granularity{},
		&model.ApiKey{},
	}

	if err := db.AutoMigrate(models...); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = sqlDB.Close() })

	return NewRepository(db)
}
