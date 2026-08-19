package pages

import (
	"errors"
	"fmt"
	"strings"

	command "labor-calculador-4companies/internal/application/command/company"
	query "labor-calculador-4companies/internal/application/query/employee"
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

type CompanyFinderByID interface {
	Execute(command.GetCompanyById) (*entity.Company, error)
}

type EmployeeFinder interface {
	Execute(query.GetEmployeeWithFilter) ([]*entity.Employee, error)
}

type CompanyUpdater interface {
	Execute(command.UpdateCompanyCommand) error
}

type CompanyDeleter interface {
	Execute(command.DeleteCompanyCommand) error
}

type CompanyPageDeps struct {
	CompanyID          int
	Company            CompanyFinderByID
	Employees          EmployeeFinder
	Updater            CompanyUpdater
	Deleter            CompanyDeleter
	Window             fyne.Window
	Toast              components.ToastPresenter
	Navigator          navigation.Navigator
	Edit               *navigation.EditSession
	ReloadSidebar      func()
	EmployeeListReload *components.EmployeeListReloadHandle
}

// NewCompanyPage composes screen 1.1 using the prototype's exact nesting,
// dimensions and bottom action area.
func NewCompanyPage(deps CompanyPageDeps) fyne.CanvasObject {
	return newAsyncPrototypeContent("Carregando informações da empresa...", func() func() fyne.CanvasObject {
		company, err := deps.Company.Execute(command.GetCompanyById{IDCompany: deps.CompanyID})
		if err != nil {
			return func() fyne.CanvasObject {
				return components.NewRecoverableErrorState("Não foi possível carregar as informações da empresa.", nil)
			}
		}

		employees, err := deps.Employees.Execute(query.GetEmployeeWithFilter{CompanyID: deps.CompanyID})
		if err != nil {
			return func() fyne.CanvasObject {
				return components.NewRecoverableErrorState("Não foi possível carregar os funcionários desta empresa.", nil)
			}
		}

		return func() fyne.CanvasObject {
			details := components.NewCompanyDetailsComponent(company)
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

				confirmDeletion(deps.Window, "Excluir empresa", "A empresa será excluída permanentemente. Deseja continuar?", func() {
					deleting = true
					deleteButton.Disable()
					btnGravar.Disable()
					btnCancelar.Disable()
					toast.Show("Excluindo empresa...", components.ToastInfo)
					go func() {
						deleteErr := deps.Deleter.Execute(command.DeleteCompanyCommand{IDCompany: deps.CompanyID})
						complete := func() {
							if deleteErr != nil {
								deleting = false
								deleteButton.Enable()
								toast.Show(friendlyDeletionError(deleteErr), components.ToastError)
								return
							}

							edit.End()
							toast.Show("A empresa foi removida.", components.ToastSuccess)
							if deps.ReloadSidebar != nil {
								deps.ReloadSidebar()
							}
							resetToQuickAccess(deps.Navigator)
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

				nameText := strings.TrimSpace(details.NameField.Text())
				cnpj, cnpjErr := valueobject.NewCNPJ(details.CNPJField.Text())
				valid := true
				if nameText == "" {
					details.NameField.SetValidationError(fmt.Errorf("%w: informe o nome da empresa", entity.ErrInvalidCompanyName))
					valid = false
				} else {
					details.NameField.SetValidationError(nil)
				}
				if cnpjErr != nil {
					details.CNPJField.SetValidationError(components.FriendlyCNPJValidationError(details.CNPJField.Text(), cnpjErr))
					valid = false
				} else {
					details.CNPJField.SetValidationError(nil)
				}
				if !valid {
					return
				}

				candidate, err := entity.LoadCompany(deps.CompanyID, nameText, cnpj.String())
				if err != nil {
					setCompanyValidationError(details, err)
					return
				}

				commandToSave := command.UpdateCompanyCommand{
					IDCompany: deps.CompanyID,
					Name:      candidate.Name(),
					CNPJ:      cnpj,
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

						details.NameField.SetText(candidate.Name())
						details.CNPJField.SetText(components.FormatCNPJ(candidate.CNPJ()))
						details.CommitEdit()
						editing = false
						saving = false
						edit.End()
						syncPendingChanges()
						toast.Show("Alterações salvas.", components.ToastSuccess)
						if deps.ReloadSidebar != nil {
							deps.ReloadSidebar()
						}
					}
					if fyne.CurrentApp() == nil {
						complete()
						return
					}
					fyne.Do(complete)
				}()
			}

			employeeListComponent := components.NewReloadableEmployeesListComponent(deps.Employees, deps.CompanyID, employees, func(employeeID int) {
				if err := deps.Navigator.Push(
					navigation.RouteEmployeeDetails,
					navigation.EmployeeDetailsParams{EmployeeID: employeeID},
				); err != nil {
					fyne.LogError("Não foi possível abrir o funcionário selecionado.", err)
				}
			})
			if deps.EmployeeListReload != nil {
				deps.EmployeeListReload.Set(employeeListComponent.Reload)
			}

			actions := container.NewVBox(
				uiUtils.VPadding(50),
				container.NewHBox(
					layout.NewSpacer(),
					deleteButton,
					uiUtils.HPadding(10),
					widget.NewButton("NOVO FUNCIONÁRIO", func() {
						if err := deps.Navigator.Push(
							navigation.RouteEmployeeCreate,
							navigation.EmployeeCreateParams{CompanyID: deps.CompanyID},
						); err != nil {
							fyne.LogError("Não foi possível abrir o cadastro de funcionário.", err)
						}
					}),
					uiUtils.HPadding(10),
					btnGravar,
					uiUtils.HPadding(10),
					btnCancelar,
					uiUtils.HPadding(10),
					widget.NewButton("VOLTAR", func() { resetToQuickAccess(deps.Navigator) }),
				),
			)
			employeeListComponentBorder := container.NewBorder(
				uiUtils.VPadding(50),
				actions,
				nil,
				nil,
				employeeListComponent.View(),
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

func setCompanyValidationError(details *components.CompanyDetailsComponent, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, entity.ErrInvalidCompanyName) {
		details.NameField.SetValidationError(err)
		return
	}
	details.CNPJField.SetValidationError(components.FriendlyCNPJValidationError(details.CNPJField.Text(), err))
}

func resetToQuickAccess(navigator navigation.Navigator) {
	if err := navigator.Reset(navigation.RouteQuickAccess, nil); err != nil {
		fyne.LogError("Não foi possível resetar o workspace.", err)
		return
	}
	if err := navigator.Replace(navigation.RouteQuickAccess, nil); err != nil {
		fyne.LogError("Não foi possível abrir o acesso rápido.", err)
	}
}

func pageWithBody(header, body fyne.CanvasObject) fyne.CanvasObject {
	return container.NewPadded(container.NewBorder(header, nil, nil, nil, body))
}

func newPageWithBackAction(content fyne.CanvasObject, navigator navigation.Navigator) fyne.CanvasObject {
	return pageWithBody(
		widget.NewButtonWithIcon("Voltar", theme.NavigateBackIcon(), func() { navigator.Back() }),
		container.NewPadded(content),
	)
}
