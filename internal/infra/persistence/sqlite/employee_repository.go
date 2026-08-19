package sqlite

import (
	"fmt"
	query "labor-calculador-4companies/internal/application/query/employee"
	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

type EmployeeRepository struct {
	db *gorm.DB
}

type employeeModel struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	CompanyID int       `gorm:"column:company_id"`
	FirstName string    `gorm:"column:first_name"`
	LastName  string    `gorm:"column:last_name"`
	CPF       string    `gorm:"column:cpf"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (employeeModel) TableName() string {
	return "employee"
}

func NewEmployeeRepository(db *gorm.DB) repository.EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) Create(employee *entity.Employee) error {
	model := employeeModel{
		CompanyID: employee.CompanyID(),
		FirstName: employee.FirstName(),
		LastName:  employee.LastName(),
		CPF:       employee.CPF(),
	}

	if err := r.db.Create(&model).Error; err != nil {
		return err
	}

	return employee.SetId(model.ID)
}

func (r *EmployeeRepository) Update(employee *entity.Employee) error {
	model := employeeModel{
		ID:        employee.GetId(),
		CompanyID: employee.CompanyID(),
		FirstName: employee.FirstName(),
		LastName:  employee.LastName(),
		CPF:       employee.CPF(),
	}

	return r.db.Save(&model).Error
}

func (r *EmployeeRepository) Delete(sequencialID int) error {
	return r.db.Delete(&employeeModel{}, sequencialID).Error
}

func (r *EmployeeRepository) GetByCompanyIdWithFilter(filter query.GetEmployeeWithFilter) ([]*entity.Employee, error) {
	//company id is not optional
	if filter.CompanyID <= 0 {
		return nil, fmt.Errorf("é preciso informar o id da empresa")
	}

	dbQuery := r.db.Model(&employeeModel{}).Where("company_id = ?", filter.CompanyID)

	if filter.FirstName != "" {
		dbQuery = dbQuery.Where("first_name LIKE ? COLLATE NOCASE", "%"+filter.FirstName+"%")
	}

	if filter.LastName != "" {
		dbQuery = dbQuery.Where("last_name LIKE ? COLLATE NOCASE", "%"+filter.LastName+"%")
	}

	if filter.CPF != "" {
		dbQuery = dbQuery.Where("cpf = ?", filter.CPF.String())
	}

	var models []employeeModel
	if err := dbQuery.Find(&models).Error; err != nil {
		return nil, err
	}

	return toEmployeeEntities(models)
}

func (r *EmployeeRepository) GetByID(sequencialID int) (*entity.Employee, error) {
	var model employeeModel
	if err := r.db.First(&model, sequencialID).Error; err != nil {
		return nil, err
	}

	return toEmployeeEntity(model)
}

func toEmployeeEntities(models []employeeModel) ([]*entity.Employee, error) {
	employees := make([]*entity.Employee, 0, len(models))

	for _, model := range models {
		employee, err := toEmployeeEntity(model)
		if err != nil {
			return nil, err
		}

		employees = append(employees, employee)
	}

	return employees, nil
}

func toEmployeeEntity(model employeeModel) (*entity.Employee, error) {
	return entity.LoadEmployee(model.ID, model.CompanyID, model.FirstName, model.LastName, model.CPF)
}
