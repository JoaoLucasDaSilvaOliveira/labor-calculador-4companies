package components

import "fyne.io/fyne/v2/widget"

// DocumentKind identifies the Brazilian document format used by an entry.
type DocumentKind uint8

const (
	DocumentCPF DocumentKind = iota
	DocumentCNPJ
)

// NewCPFEntry creates a single-line entry that keeps CPF presentation
// formatted while the domain receives only its digits on save.
func NewCPFEntry() *widget.Entry {
	return newDocumentEntry(DocumentCPF)
}

// NewCNPJEntry creates a single-line entry that keeps CNPJ presentation
// formatted while the domain receives only its digits on save.
func NewCNPJEntry() *widget.Entry {
	return newDocumentEntry(DocumentCNPJ)
}

func newDocumentEntry(kind DocumentKind) *widget.Entry {
	entry := widget.NewEntry()
	entry.AlwaysShowValidationError = true
	entry.OnChanged = func(value string) {
		formatted := FormatDocument(kind, value)
		if formatted == value {
			return
		}

		entry.SetText(formatted)
		entry.CursorRow = 0
		entry.CursorColumn = len([]rune(formatted))
	}
	return entry
}

func FormatCPF(value string) string {
	return formatDocument(DocumentCPF, value)
}

func FormatCNPJ(value string) string {
	return formatDocument(DocumentCNPJ, value)
}

func FormatDocument(kind DocumentKind, value string) string {
	return formatDocument(kind, value)
}

func formatDocument(kind DocumentKind, value string) string {
	digits := digitsOnly(value)
	maxDigits := 11
	if kind == DocumentCNPJ {
		maxDigits = 14
	}
	if len(digits) > maxDigits {
		digits = digits[:maxDigits]
	}

	if kind == DocumentCPF {
		if len(digits) > 9 {
			return digits[:3] + "." + digits[3:6] + "." + digits[6:9] + "-" + digits[9:]
		}
		if len(digits) > 6 {
			return digits[:3] + "." + digits[3:6] + "." + digits[6:]
		}
		if len(digits) > 3 {
			return digits[:3] + "." + digits[3:]
		}
		return digits
	}

	if len(digits) > 12 {
		return digits[:2] + "." + digits[2:5] + "." + digits[5:8] + "/" + digits[8:12] + "-" + digits[12:]
	}
	if len(digits) > 8 {
		return digits[:2] + "." + digits[2:5] + "." + digits[5:8] + "/" + digits[8:]
	}
	if len(digits) > 5 {
		return digits[:2] + "." + digits[2:5] + "." + digits[5:]
	}
	if len(digits) > 2 {
		return digits[:2] + "." + digits[2:]
	}
	return digits
}

func digitsOnly(value string) string {
	digits := make([]byte, 0, len(value))
	for i := 0; i < len(value); i++ {
		if value[i] >= '0' && value[i] <= '9' {
			digits = append(digits, value[i])
		}
	}
	return string(digits)
}
