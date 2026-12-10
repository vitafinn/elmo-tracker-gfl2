package handler

import (
	"context"
	"sync"

	"ElmoBeacon/service"
	"ElmoBeacon/util"
)

type App struct {
	ctx           context.Context
	importMu      sync.Mutex
	pendingImport *preparedImport
	importBusy    bool
}

func NewApp() *App {
	return &App{}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) StartCaptureOS(uidMode string) error {
	return service.StartCapture(a.ctx, uidMode)
}

func (a *App) StopCaptureOS() error {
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
