package main

import (
	"fmt"

	companyUC "labor-calculador-4companies/internal/application/usecase/company"
	employeeUC "labor-calculador-4companies/internal/application/usecase/employee"
	receiptUC "labor-calculador-4companies/internal/application/usecase/receipt"
	error_factory "labor-calculador-4companies/internal/domain/error"
	"labor-calculador-4companies/internal/ui/components"
	"labor-calculador-4companies/internal/ui/navigation"
	"labor-calculador-4companies/internal/ui/pages"

	"fyne.io/fyne/v2"
)

var ErrOnOpenMain = error_factory.NewError("erro ao abrir a página inicial")

type uiRouteProviderDeps struct {
	GetCompanies       *companyUC.GetCompanyUsecase
	GetCompanyByID     *companyUC.GetCompanyByIdUsecase
	CreateCompany      *companyUC.CreateCompanyUsecase
	DeleteCompany      *companyUC.DeleteCompanyUsecase
	UpdateCompany      *companyUC.UpdateCompanyUsecase
	GetEmployees       *employeeUC.GetEmployeeUsecase
	GetEmployeeByID    *employeeUC.GetEmployeeByIdUsecase
	CreateEmployee     *employeeUC.CreateEmployeeUsecase
	DeleteEmployee     *employeeUC.DeleteEmployeeUsecase
	UpdateEmployee     *employeeUC.UpdateEmployeeUsecase
	GetReceipts        *receiptUC.GetReceiptUsecase
	DeleteReceipt      *receiptUC.DeleteReceiptUsecase
	Window             fyne.Window
	EditSession        *navigation.EditSession
	Toast              components.ToastPresenter
	CompanyListReload  *components.CompanyListReloadHandle
	EmployeeListReload *components.EmployeeListReloadHandle
}

// uiRouteProvider adapts application routes to page constructors. It receives
// ready use cases and never creates repositories or owns the application shell.
type uiRouteProvider struct {
	deps               uiRouteProviderDeps
	workspaceNavigator navigation.Navigator
	workspaceView      fyne.CanvasObject
}

func newUIRouteProvider(deps uiRouteProviderDeps) *uiRouteProvider {
	return &uiRouteProvider{deps: deps}
}

func (p *uiRouteProvider) RegisterWorkspace(router *navigation.Router) error {
	p.workspaceNavigator = router
	router.SetNavigationGuard(&navigation.UnsavedChangesGuard{
		Session: p.deps.EditSession,
		Parent:  p.deps.Window,
	})

	registrations := []struct {
		route   navigation.RouteID
		factory navigation.PageFactory
	}{
		{navigation.RouteQuickAccess, p.quickAccessPage},
		{navigation.RouteCompanyDetails, p.companyPage},
		{navigation.RouteEmployeeDetails, p.employeePage},
		{navigation.RouteCompanyCreate, p.companyRegistrationPage},
		{navigation.RouteEmployeeCreate, p.employeeRegistrationPage},
		{navigation.RouteCalculationCreate, p.calculationCreationPage},
	}

	for _, registration := range registrations {
		if err := router.Register(registration.route, registration.factory); err != nil {
			return err
		}
	}

	return nil
}

func (p *uiRouteProvider) RegisterRoot(router *navigation.Router, workspaceRouter *navigation.Router) error {
	p.workspaceNavigator = workspaceRouter
	toastHost := components.NewToastHost(workspaceRouter.View())
	p.deps.Toast = toastHost
	p.workspaceView = toastHost.View()

	if err := router.Register(navigation.RouteMain, p.mainPage); err != nil {
		return err
	}
	if err := router.Replace(navigation.RouteMain, nil); err != nil {
		return fmt.Errorf("%w: %w", ErrOnOpenMain, err)
	}

	return nil
}

func (p *uiRouteProvider) mainPage(_ any) (fyne.CanvasObject, error) {
	return pages.NewMainPage(pages.MainPageDeps{
		Companies:         p.deps.GetCompanies,
		CompanyListReload: p.deps.CompanyListReload,
		Navigator:         p.workspaceNavigator,
		WorkspaceView:     p.workspaceView,
	}), nil
}

func (p *uiRouteProvider) quickAccessPage(_ any) (fyne.CanvasObject, error) {
	return pages.NewQuickAccessPage(p.workspaceNavigator), nil
}

func (p *uiRouteProvider) companyPage(params any) (fyne.CanvasObject, error) {
	companyParams, ok := params.(navigation.CompanyDetailsParams)
	if !ok {
		return nil, fmt.Errorf("parâmetros inválidos para a página da empresa")
	}
	if companyParams.CompanyID <= 0 {
		return nil, fmt.Errorf("ID da empresa inválido: %d", companyParams.CompanyID)
	}

	return pages.NewCompanyPage(pages.CompanyPageDeps{
		CompanyID:          companyParams.CompanyID,
		Company:            p.deps.GetCompanyByID,
		Employees:          p.deps.GetEmployees,
		Updater:            p.deps.UpdateCompany,
		Deleter:            p.deps.DeleteCompany,
		Window:             p.deps.Window,
		Toast:              p.deps.Toast,
		Navigator:          p.workspaceNavigator,
		Edit:               p.deps.EditSession,
		EmployeeListReload: p.deps.EmployeeListReload,
		ReloadSidebar: func() {
			if p.deps.CompanyListReload != nil {
				p.deps.CompanyListReload.Reload()
			}
		},
	}), nil
}

func (p *uiRouteProvider) employeePage(params any) (fyne.CanvasObject, error) {
	employeeParams, ok := params.(navigation.EmployeeDetailsParams)
	if !ok {
		return nil, fmt.Errorf("parâmetros inválidos para a página do funcionário")
	}
	if employeeParams.EmployeeID <= 0 {
		return nil, fmt.Errorf("ID do funcionário inválido: %d", employeeParams.EmployeeID)
	}

	return pages.NewEmployeePage(pages.EmployeePageDeps{
		EmployeeID:         employeeParams.EmployeeID,
		Employee:           p.deps.GetEmployeeByID,
		Receipts:           p.deps.GetReceipts,
		Updater:            p.deps.UpdateEmployee,
		Deleter:            p.deps.DeleteEmployee,
		ReceiptDeleter:     p.deps.DeleteReceipt,
		Navigator:          p.workspaceNavigator,
		Company:            p.deps.GetCompanyByID,
		Toast:              p.deps.Toast,
		Window:             p.deps.Window,
		Edit:               p.deps.EditSession,
		EmployeeListReload: p.deps.EmployeeListReload,
	}), nil
}

func (p *uiRouteProvider) companyRegistrationPage(_ any) (fyne.CanvasObject, error) {
	return pages.NewCompanyRegistrationPage(pages.CompanyRegistrationPageDeps{
		Creator:   p.deps.CreateCompany,
		Navigator: p.workspaceNavigator,
		Edit:      p.deps.EditSession,
		Toast:     p.deps.Toast,
		ReloadSidebar: func() {
			if p.deps.CompanyListReload != nil {
				p.deps.CompanyListReload.Reload()
			}
		},
	}), nil
}

func (p *uiRouteProvider) employeeRegistrationPage(params any) (fyne.CanvasObject, error) {
	employeeParams, ok := params.(navigation.EmployeeCreateParams)
	if !ok {
		return nil, fmt.Errorf("parâmetros inválidos para o cadastro de funcionário")
	}
	if employeeParams.CompanyID <= 0 {
		return nil, fmt.Errorf("ID da empresa inválido: %d", employeeParams.CompanyID)
	}

	return pages.NewEmployeeRegistrationPage(pages.EmployeeRegistrationPageDeps{
		Company:            p.deps.GetCompanyByID,
		CompanyID:          employeeParams.CompanyID,
		Creator:            p.deps.CreateEmployee,
		Navigator:          p.workspaceNavigator,
		Edit:               p.deps.EditSession,
		Toast:              p.deps.Toast,
		EmployeeListReload: p.deps.EmployeeListReload,
	}), nil
}

func (p *uiRouteProvider) calculationCreationPage(_ any) (fyne.CanvasObject, error) {
	return pages.NewCalculationCreationPage(p.workspaceNavigator), nil
}
