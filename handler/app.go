package handler

import (
	"context"
	"errors"
	"sync"

	"ElmoBeacon/service"
	"ElmoBeacon/util"
)

type App struct {
	ctx            context.Context
	importMu       sync.Mutex
	pendingImport  *preparedImport
	pendingHistory *preparedHistory
	importBusy     bool
	importCancel   context.CancelFunc
}

func NewApp() *App {
	return &App{}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) StartCaptureOS(uidMode string) error {
	return a.startImportCapture(uidMode, false)
}

func (a *App) StartNewAccountCaptureOS(uidMode string) error {
	return a.startImportCapture(uidMode, true)
}

func (a *App) startImportCapture(uidMode string, newAccount bool) error {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.importBusy {
		return errImportReviewChanged
	}
	a.pendingImport = nil
	return service.StartCapture(a.ctx, uidMode, newAccount)
}

func (a *App) HasSavedConnection() (bool, error) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	hasConnection, err := service.HasSavedConnection()
	if err != nil {
		return false, errSavedConnectionUnavailable
	}
	return hasConnection, nil
}

func (a *App) ForgetSavedConnection() error {
	return a.forgetSavedConnection(service.ForgetSavedConnection)
}

func (a *App) forgetSavedConnection(forget func() error) error {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.importBusy || a.pendingImport != nil {
		return errSavedConnectionBusy
	}
	if err := forget(); errors.Is(err, service.ErrSavedConnectionBusy) {
		return errSavedConnectionBusy
	} else if err != nil {
		return errSavedConnectionUnavailable
	}
	return nil
}

func (a *App) StopCaptureOS() error {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	a.pendingImport = nil
	if a.importCancel != nil {
		a.importCancel()
	}
	return service.StopCapture()
}

func (a *App) PrepareCaptureCertificate() (util.CaptureCertificate, error) {
	return util.PrepareCaptureCertificate()
}

func (a *App) InstallCaptureCertificate(thumbprint string) error {
	return util.InstallReviewedCertificate(thumbprint)
}

func (a *App) FocusCertificatePrompt() bool { return util.FocusCertificatePrompt() }

func (a *App) GetCaptureSecurityStatus() (service.CaptureSecurityStatus, error) {
	return service.GetCaptureSecurityStatus()
}

func (a *App) RemoveCaptureCertificate(thumbprint string) error {
	return service.RemoveCaptureCertificate(thumbprint)
}
