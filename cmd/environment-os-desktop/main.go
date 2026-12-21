package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	a := NewApp()

	err := wails.Run(&options.App{
		Title:         "Environment OS",
		Width:         1100,
		Height:        660,
		MinWidth:      620,
		MinHeight:     460,
		DisableResize: false,
		Frameless:     false,
		AssetServer:   &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{
			R: 245,
			G: 247,
			B: 244,
			A: 255,
		},
		OnStartup:  a.startup,
		OnShutdown: a.shutdown,
		OnDomReady: func(ctx context.Context) {
			screens, screenErr := wailsruntime.ScreenGetAll(ctx)

			if screenErr == nil && len(screens) > 0 {
				screen := screens[0]

				for _, candidate := range screens {
					if candidate.IsCurrent {
						screen = candidate
						break
					}

					if candidate.IsPrimary {
						screen = candidate
					}
				}

				if screen.Size.Width > 0 && screen.Size.Height > 0 {
					width := screen.Size.Width - 64
					height := screen.Size.Height - 120

					if width > 1200 {
						width = 1200
					}
					if width < 620 {
						width = 620
					}
					if height > 820 {
						height = 820
					}
					if height < 460 {
						height = 460
					}

					wailsruntime.WindowSetSize(ctx, width, height)
				}
			}

			wailsruntime.WindowCenter(ctx)
		},
		Bind: []interface{}{a},
	})

	if err != nil {
		log.Fatal(err)
	}
}
