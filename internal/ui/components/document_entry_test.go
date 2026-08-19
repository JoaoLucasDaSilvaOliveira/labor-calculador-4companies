package components

import (
	"strings"
	"testing"

	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/valueobject"
)

func TestFormatCPF(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "partial", input: "5299822", want: "529.982.2"},
		{name: "complete digits", input: "52998224725", want: "529.982.247-25"},
		{name: "already formatted", input: "529.982.247-25", want: "529.982.247-25"},
		{name: "truncates extra characters", input: "52998224725abc999", want: "529.982.247-25"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := FormatCPF(test.input); got != test.want {
				t.Fatalf("FormatCPF(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestFormatCNPJ(t *testing.T) {
	if got, want := FormatCNPJ("11222333000181"), "11.222.333/0001-81"; got != want {
		t.Fatalf("FormatCNPJ() = %q, want %q", got, want)
	}
	if got, want := FormatCNPJ("11.222.333/0001-81"), "11.222.333/0001-81"; got != want {
		t.Fatalf("FormatCNPJ(formatted) = %q, want %q", got, want)
	}
}

func TestFriendlyDocumentValidationMessagesExplainHowToFix(t *testing.T) {
	cnpjErr := func() error {
		_, err := valueobject.NewCNPJ("11.111.111/1111-11")
		return err
	}()
	message := FriendlyCNPJValidationError("11.111.111/1111-11", cnpjErr).Error()
	if !strings.Contains(message, "CNPJ inválido") || !strings.Contains(message, "14 dígitos") {
		t.Fatalf("CNPJ message = %q, want an actionable explanation", message)
	}

	cpfErr := func() error {
		_, err := valueobject.NewCPF("111.111.111-11")
		return err
	}()
	message = FriendlyCPFValidationError("111.111.111-11", cpfErr).Error()
	if !strings.Contains(message, "CPF inválido") || !strings.Contains(message, "11 dígitos") {
		t.Fatalf("CPF message = %q, want an actionable explanation", message)
	}

	if message := FriendlyCNPJValidationError("11.222.333/0001-81", entity.ErrCompanyCNPJAlreadyRegistered).Error(); !strings.Contains(message, "já está cadastrado") {
		t.Fatalf("duplicate CNPJ message = %q, want a correction hint", message)
	}
}
