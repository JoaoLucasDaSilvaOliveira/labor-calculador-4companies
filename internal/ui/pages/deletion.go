package pages

import (
	"errors"

	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/ui/components"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type noOpToastPresenter struct{}

func (noOpToastPresenter) Show(string, components.ToastKind) {}
func (noOpToastPresenter) Hide()                             {}

func toastOrNoop(presenter components.ToastPresenter) components.ToastPresenter {
	if presenter == nil {
		return noOpToastPresenter{}
	}
	return presenter
}

func confirmDeletion(window fyne.Window, title, message string, onConfirm func()) {
	if window == nil {
		onConfirm()
		return
	}

	dialog.NewCustomConfirm(
		title,
		"Excluir",
		"Cancelar",
		widget.NewLabel(message),
		func(confirmed bool) {
			if confirmed {
				onConfirm()
			}
		},
		window,
	).Show()
}

func friendlyDeletionError(err error) string {
	switch {
	case errors.Is(err, entity.ErrCompanyHasEmployees):
		return "Não é possível excluir esta empresa porque ela possui funcionários. Exclua os funcionários primeiro."
	case errors.Is(err, entity.ErrEmployeeHasReceipts):
		return "Não é possível excluir este funcionário porque ele possui recibos. Exclua os recibos primeiro."
	default:
		return "Não foi possível concluir a exclusão. Tente novamente."
	}
}
