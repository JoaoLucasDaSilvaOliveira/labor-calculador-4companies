package entity

import (
	"fmt"
	error_factory "labor-calculador-4companies/internal/domain/error"
	"labor-calculador-4companies/internal/domain/valueobject"
	"strings"
)

var (
	ErrInvalidEmployeeSequencialID = error_factory.NewError("id sequencial do funcionário inválido")
	ErrInvalidEmployeeCompanyID    = error_factory.NewError("empresa do funcionário inválida")
	ErrInvalidEmployeeFirstName    = error_factory.NewError("primeiro nome do funcionário inválido")
	ErrInvalidEmployeeLastName     = error_factory.NewError("sobrenome do funcionário inválido")
	ErrEmployeeHasReceipts         = error_factory.NewError("funcionário possui recibos")
)

type Employee struct {
	id        int
	companyID int
	firstName string
	lastName  string
	cpf       valueobject.CPF
}

func NewEmployee(companyID int, firstName string, lastName string, cpf string) (*Employee, error) {
	employee := &Employee{}
	if companyID <= 0 {
		return nil, fmt.Errorf("%w: %d", ErrInvalidEmployeeCompanyID, companyID)
	}
	employee.companyID = companyID

	if err := employee.SetFirstName(firstName); err != nil {
		return nil, err
	}

	if err := employee.SetLastName(lastName); err != nil {
		return nil, err
	}

	if err := employee.SetCPF(cpf); err != nil {
		return nil, err
	}

	return employee, nil
}

func LoadEmployee(sequencialID int, companyID int, firstName string, lastName string, cpf string) (*Employee, error) {
	employee, err := NewEmployee(companyID, firstName, lastName, cpf)
	if err != nil {
		return nil, err
	}

	if err := employee.SetId(sequencialID); err != nil {
		return nil, err
	}

	return employee, nil
}

func (e *Employee) GetId() int {
	return e.id
}

func (e *Employee) SequencialID() int {
	return e.id
}

func (e *Employee) SetId(sequencialID int) error {
	if sequencialID <= 0 {
		return fmt.Errorf("%w: %d", ErrInvalidEmployeeSequencialID, sequencialID)
	}

	e.id = sequencialID
	return nil
}

func (e *Employee) CompanyID() int {
	return e.companyID
}

func (e *Employee) SetCompanyID(companyID int) {
	e.companyID = companyID
}

func (e *Employee) FirstName() string {
	return e.firstName
}

func (e *Employee) SetFirstName(firstName string) error {
	firstName = strings.TrimSpace(firstName)

	if firstName == "" {
		return fmt.Errorf("%w: %s", ErrInvalidEmployeeFirstName, firstName)
	}

	e.firstName = firstName
	return nil
}

func (e *Employee) LastName() string {
	return e.lastName
}

func (e *Employee) SetLastName(lastName string) error {
	lastName = strings.TrimSpace(lastName)

	if lastName == "" {
		return fmt.Errorf("%w: %s", ErrInvalidEmployeeLastName, lastName)
	}

	e.lastName = lastName
	return nil
}

func (e *Employee) CPF() string {
	return e.cpf.String()
}

func (e *Employee) SetCPF(cpf string) error {
	validCPF, err := valueobject.NewCPF(cpf)
	if err != nil {
		return err
	}

	e.cpf = validCPF
	return nil
}
