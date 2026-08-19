package company

import (
	"errors"
	"testing"

	command "labor-calculador-4companies/internal/application/command/company"
	query "labor-calculador-4companies/internal/application/query/company"
	employeeQuery "labor-calculador-4companies/internal/application/query/employee"
	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/valueobject"
)

type companyCreateRepository struct {
	created *entity.Company
	deleted bool
}

func (r *companyCreateRepository) Create(company *entity.Company) error {
	r.created = company
	return company.SetId(42)
}
func (r *companyCreateRepository) Update(*entity.Company) error { return nil }
func (r *companyCreateRepository) Delete(int) error             { r.deleted = true; return nil }
func (r *companyCreateRepository) Get(query.GetCompanyWithFilter) ([]*entity.Company, error) {
	return nil, nil
}
func (r *companyCreateRepository) GetByID(int) (*entity.Company, error) { return nil, nil }

type companyEmployeeRepository struct {
	employees []*entity.Employee
}

func (r companyEmployeeRepository) Create(*entity.Employee) error { return nil }
func (r companyEmployeeRepository) Update(*entity.Employee) error { return nil }
func (r companyEmployeeRepository) Delete(int) error              { return nil }
func (r companyEmployeeRepository) GetByCompanyIdWithFilter(employeeQuery.GetEmployeeWithFilter) ([]*entity.Employee, error) {
	return r.employees, nil
}
func (r companyEmployeeRepository) GetByID(int) (*entity.Employee, error) { return nil, nil }

func TestCreateCompanyReturnsPersistedEntity(t *testing.T) {
	repository := &companyCreateRepository{}
	cnpj, err := valueobject.NewCNPJ("11.222.333/0001-81")
	if err != nil {
		t.Fatal(err)
	}

	created, err := NewCreateCompanyUsecase(repository).Execute(command.CreateCompanyCommand{
		Name: "Empresa",
		CNPJ: cnpj,
	})
	if err != nil {
		t.Fatalf("Execute returned an error: %v", err)
	}
	if created.GetId() != 42 {
		t.Fatalf("created ID = %d, want 42", created.GetId())
	}
	if repository.created != created {
		t.Fatal("use case did not return the persisted entity")
	}
}

func TestDeleteCompanyBlocksWhenEmployeesExist(t *testing.T) {
	companyRepository := &companyCreateRepository{}
	employee, err := entity.LoadEmployee(7, 42, "Ana", "Silva", "52998224725")
	if err != nil {
		t.Fatal(err)
	}
	usecase := NewDeleteCompanyUsecase(companyRepository, companyEmployeeRepository{employees: []*entity.Employee{employee}})

	err = usecase.Execute(command.DeleteCompanyCommand{IDCompany: 42})
	if !errors.Is(err, entity.ErrCompanyHasEmployees) {
		t.Fatalf("error = %v, want ErrCompanyHasEmployees", err)
	}
	if companyRepository.deleted {
		t.Fatal("company was deleted despite having employees")
	}
}
