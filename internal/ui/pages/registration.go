package pages

import (
	"errors"
	"fmt"
	"strings"

	companyCommand "labor-calculador-4companies/internal/application/command/company"
	employeeCommand "labor-calculador-4companies/internal/application/command/employee"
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

type CompanyCreator interface {
	Execute(companyCommand.CreateCompanyCommand) (*entity.Company, error)
}

type EmployeeCreator interface {
	Execute(employeeCommand.CreateEmployeeCommand) (*entity.Employee, error)
}

type CompanyRegistrationPageDeps struct {
	Creator       CompanyCreator
	Navigator     navigation.Navigator
	Edit          *navigation.EditSession
	Toast         components.ToastPresenter
	ReloadSidebar func()
}

type EmployeeRegistrationPageDeps struct {
	Company            CompanyFinderByID
	CompanyID          int
	Creator            EmployeeCreator
	Navigator          navigation.Navigator
	Edit               *navigation.EditSession
	Toast              components.ToastPresenter
	EmployeeListReload *components.EmployeeListReloadHandle
}

func NewCompanyRegistrationPage(deps CompanyRegistrationPageDeps) fyne.CanvasObject {
	return newCompanyRegistrationForm(deps)
}

func NewEmployeeRegistrationPage(deps EmployeeRegistrationPageDeps) fyne.CanvasObject {
	if deps.CompanyID <= 0 {
		return components.NewRecoverableErrorState("Não foi possível identificar a empresa do cadastro.", func() {
			deps.Navigator.Back()
		})
	}

	return newAsyncPrototypeContent("Carregando a empresa...", func() func() fyne.CanvasObject {
		if deps.Company == nil {
			return func() fyne.CanvasObject {
				return components.NewRecoverableErrorState("Não foi possível carregar a empresa do cadastro.", func() {
					deps.Navigator.Back()
				})
			}
		}

		company, err := deps.Company.Execute(companyCommand.GetCompanyById{IDCompany: deps.CompanyID})
		if err != nil || company == nil {
			return func() fyne.CanvasObject {
				return components.NewRecoverableErrorState("Não foi possível carregar a empresa do cadastro.", func() {
					deps.Navigator.Back()
				})
			}
		}

		return func() fyne.CanvasObject {
			return newEmployeeRegistrationForm(deps, company)
		}
	})
}

func newCompanyRegistrationForm(deps CompanyRegistrationPageDeps) fyne.CanvasObject {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Nome da empresa")
	cnpjEntry := components.NewCNPJEntry()
	cnpjEntry.SetPlaceHolder("00.000.000/0000-00")
	nameValidation := newValidationLabel()
	cnpjValidation := newValidationLabel()
	toast := toastOrNoop(deps.Toast)

	saveButton := widget.NewButton("GRAVAR", nil)
	backButton := widget.NewButtonWithIcon("VOLTAR", theme.NavigateBackIcon(), func() {
		deps.Navigator.Back()
	})
	edit := registrationEditSession(deps.Edit)
	saving := false
	saveGeneration := 0

	reset := func() {
		saveGeneration++
		nameEntry.SetText("")
		cnpjEntry.SetText("")
		setFieldValidation(nameEntry, nameValidation, nil)
		setFieldValidation(cnpjEntry, cnpjValidation, nil)
		saving = false
		edit.End()
		saveButton.Disable()
		toast.Hide()
	}
	syncDirty := func() {
		if strings.TrimSpace(nameEntry.Text) != "" || strings.TrimSpace(cnpjEntry.Text) != "" {
			edit.Begin(reset)
			saveButton.Enable()
			return
		}
		if !saving {
			edit.End()
			saveButton.Disable()
		}
	}
	watchEntry(nameEntry, syncDirty)
	watchEntry(cnpjEntry, syncDirty)
	saveButton.Disable()

	saveButton.OnTapped = func() {
		if saving {
			return
		}

		name := strings.TrimSpace(nameEntry.Text)
		cnpj, cnpjErr := valueobject.NewCNPJ(cnpjEntry.Text)
		valid := true
		if name == "" {
			setFieldValidation(nameEntry, nameValidation, fmt.Errorf("%w: informe o nome da empresa", entity.ErrInvalidCompanyName))
			valid = false
		} else {
			setFieldValidation(nameEntry, nameValidation, nil)
		}
		if cnpjErr != nil {
			setFieldValidation(cnpjEntry, cnpjValidation, components.FriendlyCNPJValidationError(cnpjEntry.Text, cnpjErr))
			valid = false
		} else {
			setFieldValidation(cnpjEntry, cnpjValidation, nil)
		}
		if !valid || deps.Creator == nil {
			if deps.Creator == nil {
				toast.Show("Não foi possível salvar: serviço de cadastro indisponível.", components.ToastError)
			}
			return
		}

		generation := saveGeneration
		saving = true
		saveButton.Disable()
		backButton.Disable()
		toast.Show("Salvando empresa...", components.ToastInfo)
		go func() {
			created, err := deps.Creator.Execute(companyCommand.CreateCompanyCommand{Name: name, CNPJ: cnpj})
			complete := func() {
				if generation != saveGeneration {
					return
				}
				if err != nil || created == nil || created.GetId() <= 0 {
					saving = false
					backButton.Enable()
					saveButton.Enable()
					setCompanyRegistrationError(nameEntry, nameValidation, cnpjEntry, cnpjValidation, err)
					if err == nil {
						toast.Show("O cadastro foi salvo, mas não foi possível identificar a empresa criada.", components.ToastError)
					} else {
						toast.Show("Não foi possível cadastrar a empresa. Corrija os dados e tente novamente.", components.ToastError)
					}
					return
				}

				edit.End()
				saving = false
				toast.Show("Empresa cadastrada com sucesso.", components.ToastSuccess)
				if deps.ReloadSidebar != nil {
					deps.ReloadSidebar()
				}
				if navErr := deps.Navigator.Replace(
					navigation.RouteCompanyDetails,
					navigation.CompanyDetailsParams{CompanyID: created.GetId()},
				); navErr != nil {
					backButton.Enable()
					toast.Show("Empresa cadastrada, mas não foi possível abrir seus detalhes.", components.ToastError)
				}
			}
			if fyne.CurrentApp() == nil {
				complete()
				return
			}
			fyne.Do(complete)
		}()
	}

	form := container.NewVBox(
		formField("NOME", nameEntry, nameValidation),
		uiUtils.VPadding(16),
		formField("CNPJ", cnpjEntry, cnpjValidation),
	)
	actions := container.NewHBox(layout.NewSpacer(), saveButton, uiUtils.HPadding(10), backButton)
	return registrationPage("Cadastrar empresa", "Informe os dados da empresa para começar a organizar os cálculos.", form, actions)
}

func newEmployeeRegistrationForm(deps EmployeeRegistrationPageDeps, company *entity.Company) fyne.CanvasObject {
	firstNameEntry := widget.NewEntry()
	firstNameEntry.SetPlaceHolder("Primeiro nome")
	lastNameEntry := widget.NewEntry()
	lastNameEntry.SetPlaceHolder("Sobrenome")
	cpfEntry := components.NewCPFEntry()
	cpfEntry.SetPlaceHolder("000.000.000-00")
	firstNameValidation := newValidationLabel()
	lastNameValidation := newValidationLabel()
	cpfValidation := newValidationLabel()
	toast := toastOrNoop(deps.Toast)

	saveButton := widget.NewButton("GRAVAR", nil)
	backButton := widget.NewButtonWithIcon("VOLTAR", theme.NavigateBackIcon(), func() {
		deps.Navigator.Back()
	})
	edit := registrationEditSession(deps.Edit)
	saving := false
	saveGeneration := 0

	reset := func() {
		saveGeneration++
		firstNameEntry.SetText("")
		lastNameEntry.SetText("")
		cpfEntry.SetText("")
		setFieldValidation(firstNameEntry, firstNameValidation, nil)
		setFieldValidation(lastNameEntry, lastNameValidation, nil)
		setFieldValidation(cpfEntry, cpfValidation, nil)
		saving = false
		edit.End()
		saveButton.Disable()
		toast.Hide()
	}
	syncDirty := func() {
		if strings.TrimSpace(firstNameEntry.Text) != "" || strings.TrimSpace(lastNameEntry.Text) != "" || strings.TrimSpace(cpfEntry.Text) != "" {
			edit.Begin(reset)
			saveButton.Enable()
			return
		}
		if !saving {
			edit.End()
			saveButton.Disable()
		}
	}
	watchEntry(firstNameEntry, syncDirty)
	watchEntry(lastNameEntry, syncDirty)
	watchEntry(cpfEntry, syncDirty)
	saveButton.Disable()

	saveButton.OnTapped = func() {
		if saving {
			return
		}

		firstName := strings.TrimSpace(firstNameEntry.Text)
		lastName := strings.TrimSpace(lastNameEntry.Text)
		cpf, cpfErr := valueobject.NewCPF(cpfEntry.Text)
		valid := true
		if firstName == "" {
			setFieldValidation(firstNameEntry, firstNameValidation, fmt.Errorf("%w: informe o primeiro nome", entity.ErrInvalidEmployeeFirstName))
			valid = false
		} else {
			setFieldValidation(firstNameEntry, firstNameValidation, nil)
		}
		if lastName == "" {
			setFieldValidation(lastNameEntry, lastNameValidation, fmt.Errorf("%w: informe o sobrenome", entity.ErrInvalidEmployeeLastName))
			valid = false
		} else {
			setFieldValidation(lastNameEntry, lastNameValidation, nil)
		}
		if cpfErr != nil {
			setFieldValidation(cpfEntry, cpfValidation, components.FriendlyCPFValidationError(cpfEntry.Text, cpfErr))
			valid = false
		} else {
			setFieldValidation(cpfEntry, cpfValidation, nil)
		}
		if !valid || deps.Creator == nil {
			if deps.Creator == nil {
				toast.Show("Não foi possível salvar: serviço de cadastro indisponível.", components.ToastError)
			}
			return
		}

		generation := saveGeneration
		saving = true
		saveButton.Disable()
		backButton.Disable()
		toast.Show("Salvando funcionário...", components.ToastInfo)
		go func() {
			created, err := deps.Creator.Execute(employeeCommand.CreateEmployeeCommand{
				CompanyID: deps.CompanyID,
				FirstName: firstName,
				LastName:  lastName,
				CPF:       cpf,
			})
			complete := func() {
				if generation != saveGeneration {
					return
				}
				if err != nil || created == nil || created.GetId() <= 0 {
					saving = false
					backButton.Enable()
					saveButton.Enable()
					setEmployeeRegistrationError(firstNameEntry, firstNameValidation, lastNameEntry, lastNameValidation, cpfEntry, cpfValidation, err)
					if err == nil {
						toast.Show("O cadastro foi salvo, mas não foi possível identificar o funcionário criado.", components.ToastError)
					} else {
						toast.Show("Não foi possível cadastrar o funcionário. Corrija os dados e tente novamente.", components.ToastError)
					}
					return
				}

				edit.End()
				saving = false
				toast.Show("Funcionário cadastrado com sucesso.", components.ToastSuccess)
				if deps.EmployeeListReload != nil {
					deps.EmployeeListReload.Reload()
				}
				if navErr := deps.Navigator.Replace(
					navigation.RouteEmployeeDetails,
					navigation.EmployeeDetailsParams{EmployeeID: created.GetId()},
				); navErr != nil {
					backButton.Enable()
					toast.Show("Funcionário cadastrado, mas não foi possível abrir seus detalhes.", components.ToastError)
				}
			}
			if fyne.CurrentApp() == nil {
				complete()
				return
			}
			fyne.Do(complete)
		}()
	}

	form := container.NewVBox(
		widget.NewLabelWithStyle("EMPRESA", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(company.Name()),
		uiUtils.VPadding(16),
		formField("PRIMEIRO NOME", firstNameEntry, firstNameValidation),
		uiUtils.VPadding(16),
		formField("SOBRENOME", lastNameEntry, lastNameValidation),
		uiUtils.VPadding(16),
		formField("CPF", cpfEntry, cpfValidation),
	)
	actions := container.NewHBox(layout.NewSpacer(), saveButton, uiUtils.HPadding(10), backButton)
	return registrationPage("Cadastrar funcionário", "Informe os dados básicos do funcionário associado à empresa selecionada.", form, actions)
}

func registrationPage(titleText, descriptionText string, form fyne.CanvasObject, actions fyne.CanvasObject) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(titleText, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	description := widget.NewLabel(descriptionText)
	description.Wrapping = fyne.TextWrapWord
	header := container.NewVBox(title, description, widget.NewSeparator())
	body := container.NewScroll(form)
	content := container.NewBorder(header, actions, nil, nil, body)
	return container.NewPadded(content)
}

func formField(label string, field fyne.CanvasObject, validation *widget.Label) fyne.CanvasObject {
	return container.NewVBox(widget.NewLabelWithStyle(label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), field, validation)
}

func newValidationLabel() *widget.Label {
	label := widget.NewLabel("")
	label.Wrapping = fyne.TextWrapWord
	label.Importance = widget.DangerImportance
	label.Hide()
	return label
}

func setFieldValidation(entry *widget.Entry, label *widget.Label, err error) {
	entry.SetValidationError(err)
	if err == nil {
		label.SetText("")
		label.Hide()
		return
	}
	label.SetText(err.Error())
	label.Show()
}

func registrationEditSession(session *navigation.EditSession) *navigation.EditSession {
	if session == nil {
		return &navigation.EditSession{}
	}
	return session
}

func watchEntry(entry *widget.Entry, onChanged func()) {
	previous := entry.OnChanged
	entry.OnChanged = func(value string) {
		if previous != nil {
			previous(value)
		}
		onChanged()
	}
}

func setCompanyRegistrationError(nameEntry *widget.Entry, nameValidation *widget.Label, cnpjEntry *widget.Entry, cnpjValidation *widget.Label, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, entity.ErrInvalidCompanyName) {
		setFieldValidation(nameEntry, nameValidation, err)
		return
	}
	setFieldValidation(cnpjEntry, cnpjValidation, components.FriendlyCNPJValidationError(cnpjEntry.Text, err))
}

func setEmployeeRegistrationError(firstNameEntry *widget.Entry, firstNameValidation *widget.Label, lastNameEntry *widget.Entry, lastNameValidation *widget.Label, cpfEntry *widget.Entry, cpfValidation *widget.Label, err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, entity.ErrInvalidEmployeeFirstName):
		setFieldValidation(firstNameEntry, firstNameValidation, err)
	case errors.Is(err, entity.ErrInvalidEmployeeLastName):
		setFieldValidation(lastNameEntry, lastNameValidation, err)
	case errors.Is(err, entity.ErrInvalidEmployeeCompanyID):
		setFieldValidation(firstNameEntry, firstNameValidation, err)
	default:
		setFieldValidation(cpfEntry, cpfValidation, components.FriendlyCPFValidationError(cpfEntry.Text, err))
	}
}
