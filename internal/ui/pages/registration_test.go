package pages

import (
	"strings"
	"testing"

	"labor-calculador-4companies/internal/domain/valueobject"
	"labor-calculador-4companies/internal/ui/components"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestSetFieldValidationDisplaysActionableMessage(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	entry := widget.NewEntry()
	validation := newValidationLabel()
	raw := "11.111.111/1111-11"
	_, err := valueobject.NewCNPJ(raw)
	if err == nil {
		t.Fatal("expected invalid CNPJ")
	}

	setFieldValidation(entry, validation, components.FriendlyCNPJValidationError(raw, err))

	if !validation.Visible() {
		t.Fatal("validation message is hidden")
	}
	if !strings.Contains(validation.Text, "14 dígitos") {
		t.Fatalf("validation message = %q, want correction guidance", validation.Text)
	}

	setFieldValidation(entry, validation, nil)
	if validation.Visible() {
		t.Fatal("validation message remains visible after clearing")
	}
}
