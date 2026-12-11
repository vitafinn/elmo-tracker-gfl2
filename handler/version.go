package handler

import (
	"errors"

	"ElmoBeacon/request"
)

// Set with release ldflags.
var Version = "dev"
var ReleaseRepository string

func (a *App) GetVersion() string { return Version }

func (a *App) GetLatestVersion() (string, error) {
	if Version != "" && Version != "dev" && ReleaseRepository != "" {
		if latest := request.GetLatestVersion(ReleaseRepository); latest != "" {
			return latest, nil
		}
	}
	return Version, nil
}

func (a *App) UpdateTo(version string) error {
	return errors.New("automatic updates are disabled; download this edition from its GitHub Releases page")
}
