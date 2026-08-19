package sqlite

import (
	"errors"
	"testing"

	"labor-calculador-4companies/internal/domain/entity"

	sqliteDriver "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCompanyRepositoryCreateAssignsIDAndRejectsDuplicateNormalizedCNPJ(t *testing.T) {
	db, err := gorm.Open(sqliteDriver.Open("file:company_repository_test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(&companyModel{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX idx_company_cnpj_unique_test ON company(cnpj)").Error; err != nil {
		t.Fatal(err)
	}

	repository := &CompanyRepository{db: db}
	first, err := entity.NewCompany("Primeira", "11.222.333/0001-81")
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Create(first); err != nil {
		t.Fatalf("first create returned an error: %v", err)
	}
	if first.GetId() <= 0 {
		t.Fatalf("created ID = %d, want a generated ID", first.GetId())
	}

	duplicate, err := entity.NewCompany("Duplicada", "11222333000181")
	if err != nil {
		t.Fatal(err)
	}
	err = repository.Create(duplicate)
	if !errors.Is(err, entity.ErrCompanyCNPJAlreadyRegistered) {
		t.Fatalf("duplicate error = %v, want ErrCompanyCNPJAlreadyRegistered", err)
	}
}
