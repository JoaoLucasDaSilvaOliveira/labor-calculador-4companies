package employee

import (
	"fmt"
	command "labor-calculador-4companies/internal/application/command/employee"
	query "labor-calculador-4companies/internal/application/query/employee"
	receiptQuery "labor-calculador-4companies/internal/application/query/receipt"
	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/repository"
)

type CreateEmployeeUsecase struct {
	repository        repository.EmployeeRepository
	companyRepository repository.CompanyRepository
}

func NewCreateEmployeeUsecase(
	employeeRepository repository.EmployeeRepository,
	companyRepository repository.CompanyRepository,
) *CreateEmployeeUsecase {
	return &CreateEmployeeUsecase{
		repository:        employeeRepository,
		companyRepository: companyRepository,
	}
}
func (uc *CreateEmployeeUsecase) Execute(cmd command.CreateEmployeeCommand) (*entity.Employee, error) {
	if uc.companyRepository == nil {
		return nil, fmt.Errorf("repositório de empresa não configurado")
	}
	employee, err := entity.NewEmployee(cmd.CompanyID, cmd.FirstName, cmd.LastName, cmd.CPF.String())
	if err != nil {
		return nil, err
	}

	company, err := uc.companyRepository.GetByID(cmd.CompanyID)
	if err != nil {
		return nil, err
	}
	if company == nil {
		return nil, fmt.Errorf("empresa não encontrada: %d", cmd.CompanyID)
	}

	if err := uc.repository.Create(employee); err != nil {
		return nil, err
	}

	return employee, nil
}

//---------------------------------------------------------------------------------

type DeleteEmployeeUsecase struct {
	repository        repository.EmployeeRepository
	receiptRepository repository.ReceiptRepository
}

func NewDeleteEmployeeUsecase(
	employeeRepository repository.EmployeeRepository,
	receiptRepository repository.ReceiptRepository,
) *DeleteEmployeeUsecase {
	return &DeleteEmployeeUsecase{
		repository:        employeeRepository,
		receiptRepository: receiptRepository,
	}
}
func (uc *DeleteEmployeeUsecase) Execute(cmd command.DeleteEmployeeCommand) error {
	if uc.receiptRepository == nil {
		return fmt.Errorf("repositório de recibo não configurado")
	}
	receipts, err := uc.receiptRepository.GetByEmployeeIdWithFilter(receiptQuery.GetReceiptWithFilter{IDEmployee: cmd.IDEmployee})
	if err != nil {
		return err
	}
	if len(receipts) > 0 {
		return fmt.Errorf("%w: exclua os recibos antes de excluir o funcionário", entity.ErrEmployeeHasReceipts)
	}

	return uc.repository.Delete(cmd.IDEmployee)
}

//---------------------------------------------------------------------------------

type UpdateEmployeeUsecase struct {
	repository repository.EmployeeRepository
}

func NewUpdateEmployeeUsecase(repository repository.EmployeeRepository) *UpdateEmployeeUsecase {
	return &UpdateEmployeeUsecase{repository: repository}
}
func (uc *UpdateEmployeeUsecase) Execute(cmd command.UpdateEmployeeCommand) error {
	employee, err := entity.LoadEmployee(cmd.IDEmployee, cmd.CompanyID, cmd.FirstName, cmd.LastName, cmd.CPF.String())
	if err != nil {
		return err
	}

	return uc.repository.Update(employee)
}

//---------------------------------------------------------------------------------

type GetEmployeeUsecase struct {
	repository repository.EmployeeRepository
}

func NewGetEmployeeUsecase(repository repository.EmployeeRepository) *GetEmployeeUsecase {
	return &GetEmployeeUsecase{repository: repository}
}
func (uc *GetEmployeeUsecase) Execute(qry query.GetEmployeeWithFilter) ([]*entity.Employee, error) {
	return uc.repository.GetByCompanyIdWithFilter(qry)
}

//---------------------------------------------------------------------------------

type GetEmployeeByIdUsecase struct {
	repository repository.EmployeeRepository
}

func NewGetEmployeeByIdUsecase(repository repository.EmployeeRepository) *GetEmployeeByIdUsecase {
	return &GetEmployeeByIdUsecase{repository: repository}
}
func (uc *GetEmployeeByIdUsecase) Execute(cmd command.GetEmployeeById) (*entity.Employee, error) {
	return uc.repository.GetByID(cmd.IDEmployee)
}
