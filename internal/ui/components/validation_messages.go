package components

import (
	"errors"
	"strings"

	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/valueobject"
)

func FriendlyCNPJValidationError(raw string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, entity.ErrCompanyCNPJAlreadyRegistered) {
		return errors.New("Este CNPJ já está cadastrado. Informe outro CNPJ.")
	}
	if strings.TrimSpace(raw) == "" {
		return errors.New("Informe o CNPJ.")
	}
	if errors.Is(err, valueobject.ErrInvalidCNPJ) {
		return errors.New("CNPJ inválido. Confira os 14 dígitos e os dígitos verificadores.")
	}
	return err
}

func FriendlyCPFValidationError(raw string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(raw) == "" {
		return errors.New("Informe o CPF.")
	}
	if errors.Is(err, valueobject.ErrInvalidCPF) {
		return errors.New("CPF inválido. Confira os 11 dígitos e os dígitos verificadores.")
	}
	return err
}
