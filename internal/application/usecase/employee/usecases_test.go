package employee

import (
	"errors"
	"testing"

	command "labor-calculador-4companies/internal/application/command/employee"
	companyQuery "labor-calculador-4companies/internal/application/query/company"
	employeeQuery "labor-calculador-4companies/internal/application/query/employee"
	receiptQuery "labor-calculador-4companies/internal/application/query/receipt"
	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/valueobject"
)

type employeeCreateRepository struct {
	created *entity.Employee
	deleted bool
}

func (r *employeeCreateRepository) Create(employee *entity.Employee) error {
	r.created = employee
	return employee.SetId(7)
}
func (r *employeeCreateRepository) Update(*entity.Employee) error { return nil }
func (r *employeeCreateRepository) Delete(int) error              { r.deleted = true; return nil }
func (r *employeeCreateRepository) GetByCompanyIdWithFilter(employeeQuery.GetEmployeeWithFilter) ([]*entity.Employee, error) {
	return nil, nil
}
func (r *employeeCreateRepository) GetByID(int) (*entity.Employee, error) { return nil, nil }

type employeeCompanyRepository struct {
	company *entity.Company
	err     error
}

func (r employeeCompanyRepository) Create(*entity.Company) error { return nil }
func (r employeeCompanyRepository) Update(*entity.Company) error { return nil }
func (r employeeCompanyRepository) Delete(int) error             { return nil }
func (r employeeCompanyRepository) Get(companyQuery.GetCompanyWithFilter) ([]*entity.Company, error) {
	return nil, nil
}
func (r employeeCompanyRepository) GetByID(int) (*entity.Company, error) {
	return r.company, r.err
}

type employeeReceiptRepository struct {
	receipts []*entity.Receipt
}

func (r employeeReceiptRepository) Create(*entity.Receipt) error { return nil }
func (r employeeReceiptRepository) Update(*entity.Receipt) error { return nil }
func (r employeeReceiptRepository) Delete(int) error             { return nil }
func (r employeeReceiptRepository) GetByEmployeeIdWithFilter(receiptQuery.GetReceiptWithFilter) ([]*entity.Receipt, error) {
	return r.receipts, nil
}
func (r employeeReceiptRepository) GetByID(int) (*entity.Receipt, error) { return nil, nil }

func TestCreateEmployeeRequiresExistingCompany(t *testing.T) {
	repository := &employeeCreateRepository{}
	missing := errors.New("empresa não encontrada")
	creator := NewCreateEmployeeUsecase(repository, employeeCompanyRepository{err: missing})
	cpf, err := valueobject.NewCPF("529.982.247-25")
	if err != nil {
		t.Fatal(err)
	}

	created, err := creator.Execute(command.CreateEmployeeCommand{
		CompanyID: 10,
		FirstName: "Ana",
		LastName:  "Silva",
		CPF:       cpf,
	})
	if !errors.Is(err, missing) {
		t.Fatalf("error = %v, want missing company error", err)
	}
	if created != nil || repository.created != nil {
		t.Fatal("employee was created without an existing company")
	}
}

func TestCreateEmployeeRejectsInvalidCompanyIDBeforeLookup(t *testing.T) {
	repository := &employeeCreateRepository{}
	creator := NewCreateEmployeeUsecase(repository, employeeCompanyRepository{})
	cpf, err := valueobject.NewCPF("529.982.247-25")
	if err != nil {
		t.Fatal(err)
	}

	created, err := creator.Execute(command.CreateEmployeeCommand{
		CompanyID: 0,
		FirstName: "Ana",
		LastName:  "Silva",
		CPF:       cpf,
	})
	if !errors.Is(err, entity.ErrInvalidEmployeeCompanyID) {
		t.Fatalf("error = %v, want ErrInvalidEmployeeCompanyID", err)
	}
	if created != nil {
		t.Fatal("employee was created with an invalid company ID")
	}
}

func TestCreateEmployeeReturnsPersistedEntityAndAllowsRepeatedCPF(t *testing.T) {
	company, err := entity.LoadCompany(10, "Empresa", "11222333000181")
	if err != nil {
		t.Fatal(err)
	}
	repository := &employeeCreateRepository{}
	creator := NewCreateEmployeeUsecase(repository, employeeCompanyRepository{company: company})
	cpf, err := valueobject.NewCPF("529.982.247-25")
	if err != nil {
		t.Fatal(err)
	}

	created, err := creator.Execute(command.CreateEmployeeCommand{
		CompanyID: 10,
		FirstName: "Ana",
		LastName:  "Silva",
		CPF:       cpf,
	})
	if err != nil {
		t.Fatalf("Execute returned an error: %v", err)
	}
	if created.GetId() != 7 || created.CPF() != "52998224725" {
		t.Fatalf("created employee = ID %d, CPF %s", created.GetId(), created.CPF())
	}
}

func TestDeleteEmployeeBlocksWhenReceiptsExist(t *testing.T) {
	employeeRepository := &employeeCreateRepository{}
	receipt, err := entity.LoadReceipt(3, 7, "Recibo", nil)
	if err != nil {
		t.Fatal(err)
	}
	usecase := NewDeleteEmployeeUsecase(employeeRepository, employeeReceiptRepository{receipts: []*entity.Receipt{receipt}})

	err = usecase.Execute(command.DeleteEmployeeCommand{IDEmployee: 7})
	if !errors.Is(err, entity.ErrEmployeeHasReceipts) {
		t.Fatalf("error = %v, want ErrEmployeeHasReceipts", err)
	}
	if employeeRepository.deleted {
		t.Fatal("employee was deleted despite having receipts")
	}
}
