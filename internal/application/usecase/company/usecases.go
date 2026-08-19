package company

import (
	"fmt"
	command "labor-calculador-4companies/internal/application/command/company"
	query "labor-calculador-4companies/internal/application/query/company"
	employeeQuery "labor-calculador-4companies/internal/application/query/employee"
	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/repository"
)

type CreateCompanyUsecase struct {
	repository repository.CompanyRepository
}

func NewCreateCompanyUsecase(repository repository.CompanyRepository) *CreateCompanyUsecase {
	return &CreateCompanyUsecase{repository: repository}
}
func (uc *CreateCompanyUsecase) Execute(cmd command.CreateCompanyCommand) (*entity.Company, error) {
	company, err := entity.NewCompany(cmd.Name, cmd.CNPJ.String())
	if err != nil {
		return nil, err
	}

	if err := uc.repository.Create(company); err != nil {
		return nil, err
	}

	return company, nil
}

//---------------------------------------------------------------------------------

type DeleteCompanyUsecase struct {
	repository         repository.CompanyRepository
	employeeRepository repository.EmployeeRepository
}

func NewDeleteCompanyUsecase(
	companyRepository repository.CompanyRepository,
	employeeRepository repository.EmployeeRepository,
) *DeleteCompanyUsecase {
	return &DeleteCompanyUsecase{
		repository:         companyRepository,
		employeeRepository: employeeRepository,
	}
}
func (uc *DeleteCompanyUsecase) Execute(cmd command.DeleteCompanyCommand) error {
	if uc.employeeRepository == nil {
		return fmt.Errorf("repositório de funcionário não configurado")
	}
	employees, err := uc.employeeRepository.GetByCompanyIdWithFilter(employeeQuery.GetEmployeeWithFilter{CompanyID: cmd.IDCompany})
	if err != nil {
		return err
	}
	if len(employees) > 0 {
		return fmt.Errorf("%w: exclua os funcionários antes de excluir a empresa", entity.ErrCompanyHasEmployees)
	}

	return uc.repository.Delete(cmd.IDCompany)
}

//---------------------------------------------------------------------------------

type UpdateCompanyUsecase struct {
	repository repository.CompanyRepository
}

func NewUpdateCompanyUsecase(repository repository.CompanyRepository) *UpdateCompanyUsecase {
	return &UpdateCompanyUsecase{repository: repository}
}
func (uc *UpdateCompanyUsecase) Execute(cmd command.UpdateCompanyCommand) error {
	company, err := entity.LoadCompany(cmd.IDCompany, cmd.Name, cmd.CNPJ.String())
	if err != nil {
		return err
	}

	return uc.repository.Update(company)
}

//---------------------------------------------------------------------------------

type GetCompanyUsecase struct {
	repository repository.CompanyRepository
}

func NewGetCompanyUsecase(repository repository.CompanyRepository) *GetCompanyUsecase {
	return &GetCompanyUsecase{repository: repository}
}
func (uc *GetCompanyUsecase) Execute(qry query.GetCompanyWithFilter) ([]*entity.Company, error) {
	return uc.repository.Get(qry)
}

//---------------------------------------------------------------------------------

type GetCompanyByIdUsecase struct {
	repository repository.CompanyRepository
}

func NewGetCompanyByIdUsecase(repository repository.CompanyRepository) *GetCompanyByIdUsecase {
	return &GetCompanyByIdUsecase{repository: repository}
}
func (uc *GetCompanyByIdUsecase) Execute(cmd command.GetCompanyById) (*entity.Company, error) {
	return uc.repository.GetByID(cmd.IDCompany)
}
