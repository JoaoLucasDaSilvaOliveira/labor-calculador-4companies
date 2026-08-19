package sqlite

import (
	"errors"
	"fmt"
	query "labor-calculador-4companies/internal/application/query/company"
	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/repository"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CompanyRepository struct {
	db *gorm.DB
}

type companyModel struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string    `gorm:"column:name"`
	CNPJ      string    `gorm:"column:cnpj"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (companyModel) TableName() string {
	return "company"
}

func NewCompanyRepository(db *gorm.DB) repository.CompanyRepository {
	return &CompanyRepository{db: db}
}

func (r *CompanyRepository) Create(company *entity.Company) error {
	model := companyModel{
		Name: company.Name(),
		CNPJ: company.CNPJ(),
	}

	if err := r.db.Create(&model).Error; err != nil {
		return normalizeCompanyPersistenceError(err)
	}

	if err := company.SetId(model.ID); err != nil {
		return err
	}

	return nil
}

func (r *CompanyRepository) Update(company *entity.Company) error {
	model := companyModel{
		ID:   company.GetId(),
		Name: company.Name(),
		CNPJ: company.CNPJ(),
	}

	return normalizeCompanyPersistenceError(r.db.Save(&model).Error)
}

func (r *CompanyRepository) Delete(sequencialID int) error {
	return r.db.Delete(&companyModel{}, sequencialID).Error
}

func (r *CompanyRepository) Get(filter query.GetCompanyWithFilter) ([]*entity.Company, error) {
	dbQuery := r.db.Model(&companyModel{})

	if filter.IDCompany > 0 {
		dbQuery = dbQuery.Where("id = ?", filter.IDCompany)
	}

	if filter.Name != "" {
		dbQuery = dbQuery.Where("name LIKE ? COLLATE NOCASE", "%"+filter.Name+"%")
	}

	if filter.CNPJ != "" {
		dbQuery = dbQuery.Where("cnpj = ?", filter.CNPJ.String())
	}

	var models []companyModel
	if err := dbQuery.Find(&models).Error; err != nil {
		return nil, err
	}

	return toCompanyEntities(models)
}

func (r *CompanyRepository) GetByID(sequencialID int) (*entity.Company, error) {
	var model companyModel
	if err := r.db.First(&model, sequencialID).Error; err != nil {
		return nil, err
	}

	return toCompanyEntity(model)
}

func toCompanyEntities(models []companyModel) ([]*entity.Company, error) {
	companies := make([]*entity.Company, 0, len(models))

	for _, model := range models {
		company, err := toCompanyEntity(model)
		if err != nil {
			return nil, err
		}

		companies = append(companies, company)
	}

	return companies, nil
}

func toCompanyEntity(model companyModel) (*entity.Company, error) {
	return entity.LoadCompany(model.ID, model.Name, model.CNPJ)
}

func normalizeCompanyPersistenceError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "UNIQUE constraint failed: company.cnpj") {
		return fmt.Errorf("%w: %v", entity.ErrCompanyCNPJAlreadyRegistered, err)
	}

	return err
}
