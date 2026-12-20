package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	a := NewApp()
	err := wails.Run(&options.App{Title: "Environment OS", Width: 1440, Height: 920, MinWidth: 860, MinHeight: 620, AssetServer: &assetserver.Options{Assets: assets}, BackgroundColour: &options.RGBA{R: 13, G: 15, B: 19, A: 255}, OnStartup: a.startup, OnShutdown: a.shutdown, Bind: []interface{}{a}})
	if err != nil {
		log.Fatal(err)
	}
}
