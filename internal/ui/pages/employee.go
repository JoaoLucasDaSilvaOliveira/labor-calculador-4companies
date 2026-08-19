package pages

import (
	"errors"
	"fmt"
	"strings"

	companyCommand "labor-calculador-4companies/internal/application/command/company"
	command "labor-calculador-4companies/internal/application/command/employee"
	receiptCommand "labor-calculador-4companies/internal/application/command/receipt"
	receiptQuery "labor-calculador-4companies/internal/application/query/receipt"
	"labor-calculador-4companies/internal/domain/entity"
	"labor-calculador-4companies/internal/domain/valueobject"
	"labor-calculador-4companies/internal/ui/components"
	"labor-calculador-4companies/internal/ui/navigation"
	uiUtils "labor-calculador-4companies/internal/ui/utils"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type EmployeeFinderByID interface {
	Execute(command.GetEmployeeById) (*entity.Employee, error)
}

type ReceiptFinder interface {
	Execute(receiptQuery.GetReceiptWithFilter) ([]*entity.Receipt, error)
}

type EmployeeUpdater interface {
	Execute(command.UpdateEmployeeCommand) error
}

type EmployeeDeleter interface {
	Execute(command.DeleteEmployeeCommand) error
}

type ReceiptDeleter interface {
	Execute(receiptCommand.DeleteReceiptCommand) error
}

type EmployeePageDeps struct {
	EmployeeID         int
	Employee           EmployeeFinderByID
	Receipts           ReceiptFinder
	Updater            EmployeeUpdater
	Deleter            EmployeeDeleter
	ReceiptDeleter     ReceiptDeleter
	Navigator          navigation.Navigator
	Company            CompanyFinderByID
	Window             fyne.Window
	Toast              components.ToastPresenter
	Edit               *navigation.EditSession
	EmployeeListReload *components.EmployeeListReloadHandle
}

// NewEmployeePage composes screen 1.2 using the prototype's exact nesting,
// dimensions, receipt actions and bottom action area.
func NewEmployeePage(deps EmployeePageDeps) fyne.CanvasObject {
	return newAsyncPrototypeContent("Carregando informações do funcionário...", func() func() fyne.CanvasObject {
		employee, err := deps.Employee.Execute(command.GetEmployeeById{IDEmployee: deps.EmployeeID})
		if err != nil {
			return func() fyne.CanvasObject {
				return components.NewRecoverableErrorState("Não foi possível carregar as informações do funcionário.", nil)
			}
		}

		receipts, err := deps.Receipts.Execute(receiptQuery.GetReceiptWithFilter{IDEmployee: deps.EmployeeID})
		if err != nil {
			return func() fyne.CanvasObject {
				return components.NewRecoverableErrorState("Não foi possível carregar os recibos deste funcionário.", nil)
			}
		}

		companyName := ""
		if deps.Company != nil {
			company, companyErr := deps.Company.Execute(companyCommand.GetCompanyById{IDCompany: employee.CompanyID()})
			if companyErr != nil {
				return func() fyne.CanvasObject {
					return components.NewRecoverableErrorState("Não foi possível carregar a empresa do funcionário.", nil)
				}
			}
			companyName = strings.ToUpper(company.Name())
		}

		return func() fyne.CanvasObject {
			details := components.NewEmployeeDetailsComponent(employee, companyName)
			edit := deps.Edit
			if edit == nil {
				edit = &navigation.EditSession{}
			}

			btnGravar := widget.NewButton("GRAVAR", nil)
			btnCancelar := widget.NewButton("CANCELAR", nil)
			deleteButton := widget.NewButtonWithIcon("EXCLUIR", theme.DeleteIcon(), nil)
			btnGravar.Disable()
			btnCancelar.Disable()
			toast := toastOrNoop(deps.Toast)

			editing := false
			saving := false
			deleting := false
			saveGeneration := 0

			cancelEdit := func() {
				saveGeneration++
				details.CancelEdit()
				editing = false
				saving = false
				edit.End()
				btnGravar.Disable()
				btnCancelar.Disable()
				toast.Hide()
			}

			syncPendingChanges := func() {
				if details.HasChanges() {
					deleteButton.Disable()
					edit.Begin(cancelEdit)
					btnGravar.Enable()
					btnCancelar.Enable()
					return
				}

				edit.End()
				if !saving && !deleting {
					deleteButton.Enable()
				}
				btnGravar.Disable()
				btnCancelar.Disable()
			}

			beginEdit := func(target *components.InlineEditableField) {
				if saving {
					return
				}

				details.BeginEdit(target)
				editing = true
				toast.Hide()
				syncPendingChanges()
			}
			details.SetOnActivate(beginEdit)
			details.SetOnChanged(func(*components.InlineEditableField) {
				syncPendingChanges()
			})
			btnCancelar.OnTapped = cancelEdit
			deleteButton.OnTapped = func() {
				if deleting || saving || edit.Active() || deps.Deleter == nil {
					return
				}

				confirmDeletion(deps.Window, "Excluir funcionário", "O funcionário será excluído permanentemente. Deseja continuar?", func() {
					deleting = true
					deleteButton.Disable()
					btnGravar.Disable()
					btnCancelar.Disable()
					toast.Show("Excluindo funcionário...", components.ToastInfo)
					go func() {
						deleteErr := deps.Deleter.Execute(command.DeleteEmployeeCommand{IDEmployee: deps.EmployeeID})
						complete := func() {
							if deleteErr != nil {
								deleting = false
								deleteButton.Enable()
								toast.Show(friendlyDeletionError(deleteErr), components.ToastError)
								return
							}

							edit.End()
							toast.Show("O funcionário foi removido.", components.ToastSuccess)
							if deps.EmployeeListReload != nil {
								deps.EmployeeListReload.Reload()
							}
							deps.Navigator.Back()
						}
						if fyne.CurrentApp() == nil {
							complete()
							return
						}
						fyne.Do(complete)
					}()
				})
			}

			btnGravar.OnTapped = func() {
				if !editing || saving || deps.Updater == nil || !details.HasChanges() {
					return
				}

				firstName := strings.TrimSpace(details.FirstNameField.Text())
				lastName := strings.TrimSpace(details.LastNameField.Text())
				cpf, cpfErr := valueobject.NewCPF(details.CPFField.Text())
				valid := true
				if firstName == "" {
					details.FirstNameField.SetValidationError(fmt.Errorf("%w: informe o primeiro nome", entity.ErrInvalidEmployeeFirstName))
					valid = false
				} else {
					details.FirstNameField.SetValidationError(nil)
				}
				if lastName == "" {
					details.LastNameField.SetValidationError(fmt.Errorf("%w: informe o sobrenome", entity.ErrInvalidEmployeeLastName))
					valid = false
				} else {
					details.LastNameField.SetValidationError(nil)
				}
				if cpfErr != nil {
					details.CPFField.SetValidationError(components.FriendlyCPFValidationError(details.CPFField.Text(), cpfErr))
					valid = false
				} else {
					details.CPFField.SetValidationError(nil)
				}
				if !valid {
					return
				}

				candidate, err := entity.LoadEmployee(
					deps.EmployeeID,
					employee.CompanyID(),
					firstName,
					lastName,
					cpf.String(),
				)
				if err != nil {
					setEmployeeValidationError(details, err)
					return
				}

				commandToSave := command.UpdateEmployeeCommand{
					IDEmployee: deps.EmployeeID,
					CompanyID:  candidate.CompanyID(),
					FirstName:  candidate.FirstName(),
					LastName:   candidate.LastName(),
					CPF:        cpf,
				}
				generation := saveGeneration
				saving = true
				btnGravar.Disable()
				btnCancelar.Disable()
				toast.Show("Salvando alterações...", components.ToastInfo)

				go func() {
					saveErr := deps.Updater.Execute(commandToSave)
					complete := func() {
						if generation != saveGeneration {
							return
						}
						if saveErr != nil {
							saving = false
							btnGravar.Enable()
							btnCancelar.Enable()
							toast.Show("Não foi possível salvar as alterações. Tente novamente.", components.ToastError)
							return
						}

						details.FirstNameField.SetText(candidate.FirstName())
						details.LastNameField.SetText(candidate.LastName())
						details.CPFField.SetText(components.FormatCPF(candidate.CPF()))
						details.CommitEdit()
						editing = false
						saving = false
						edit.End()
						syncPendingChanges()
						toast.Show("Alterações salvas.", components.ToastSuccess)
					}
					if fyne.CurrentApp() == nil {
						complete()
						return
					}
					fyne.Do(complete)
				}()
			}

			var receiptListComponent *components.ReloadableReceiptsList
			receiptListComponent = components.NewReloadableReceiptsListComponent(
				deps.Receipts,
				deps.EmployeeID,
				receipts,
				nil,
				nil,
				func(receiptID int) {
					if deps.ReceiptDeleter == nil {
						return
					}
					confirmDeletion(deps.Window, "Excluir recibo", "O recibo será excluído permanentemente. Deseja continuar?", func() {
						go func() {
							deleteErr := deps.ReceiptDeleter.Execute(receiptCommand.DeleteReceiptCommand{IDReceipt: receiptID})
							complete := func() {
								if deleteErr != nil {
									toast.Show("Não foi possível excluir o recibo. Tente novamente.", components.ToastError)
									return
								}
								toast.Show("Recibo excluído com sucesso.", components.ToastSuccess)
								receiptListComponent.Reload()
							}
							if fyne.CurrentApp() == nil {
								complete()
								return
							}
							fyne.Do(complete)
						}()
					})
				},
			)
			actions := container.NewVBox(
				uiUtils.VPadding(50),
				container.NewHBox(
					layout.NewSpacer(),
					widget.NewButton("NOVO RECIBO", nil),
					uiUtils.HPadding(10),
					deleteButton,
					uiUtils.HPadding(10),
					btnGravar,
					uiUtils.HPadding(10),
					btnCancelar,
					uiUtils.HPadding(10),
					widget.NewButton("VOLTAR", func() { deps.Navigator.Back() }),
				),
			)
			employeeListComponentBorder := container.NewBorder(
				uiUtils.VPadding(50),
				actions,
				nil,
				nil,
				receiptListComponent.View(),
			)

			insideBorder := container.NewBorder(details.View, nil, nil, nil, employeeListComponentBorder)
			insideBorderWithPadding := container.NewBorder(
				uiUtils.VPadding(10),
				uiUtils.VPadding(10),
				uiUtils.HPadding(10),
				uiUtils.HPadding(10),
				insideBorder,
			)

			return insideBorderWithPadding
		}
	})
}

func setEmployeeValidationError(details *components.EmployeeDetailsComponent, err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, entity.ErrInvalidEmployeeFirstName):
		details.FirstNameField.SetValidationError(err)
	case errors.Is(err, entity.ErrInvalidEmployeeLastName):
		details.LastNameField.SetValidationError(err)
	default:
		details.CPFField.SetValidationError(components.FriendlyCPFValidationError(details.CPFField.Text(), err))
	}
}
