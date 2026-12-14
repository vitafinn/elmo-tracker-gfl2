package main

import (
	"ElmoBeacon/db"
	"ElmoBeacon/handler"
	"ElmoBeacon/logger"
	"ElmoBeacon/service"
	"context"
	"embed"
	"github.com/rs/zerolog/log"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"os"
	"path/filepath"
)

//go:embed all:frontend/dist
var assets embed.FS

// Wails runs this entry point when generating TypeScript bindings. Its helper
// executable lives in a shared temporary folder and must never open player data.
var generatingBindings bool

func main() {
	if !generatingBindings {
		logger.InitLogger()
		db.InitDB()
		defer db.Engine.Close()
	}
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		log.Panic().Err(err).Msg("Could not get user config dir")
	}
	// Create an instance of the app structure
	app := handler.NewApp()

	// Create application with options
	err = wails.Run(&options.App{
		Title:     "Elmo Tracker",
		Width:     1280,
		Height:    800,
		Frameless: true,
		MinWidth:  960,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.Startup,
		OnShutdown: func(ctx context.Context) {
			if err := service.StopCapture(); err != nil {
				log.Error().Err(err).Msg("Could not restore proxy settings on exit")
			}
		},
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewUserDataPath: filepath.Join(userConfigDir, "MccWiki", "ElmoBeacon"),
		},
	})

	if err != nil {
		log.Panic().Err(err).Msg("Could not start app")
	}
}
