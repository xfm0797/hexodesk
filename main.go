package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var iconBytes []byte

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:                    "HexoDesk",
		Width:                    1280,
		Height:                   820,
		MinWidth:                 980,
		MinHeight:                640,
		BackgroundColour:         &options.RGBA{R: 247, G: 249, B: 252, A: 255},
		AssetServer:              &assetserver.Options{Assets: assets},
		OnStartup:                app.startup,
		OnShutdown:               app.shutdown,
		OnBeforeClose:            app.beforeClose,
		Bind:                     []interface{}{app},
		EnableDefaultContextMenu: true,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			BackdropType:         windows.Mica,
		},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarHiddenInset(),
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			About: &mac.AboutInfo{
				Title:   "HexoDesk",
				Message: "Hexo 博客桌面管理器\n让博客管理不再需要命令行",
			},
		},
		Linux: &linux.Options{
			Icon: iconBytes,
		},
	})

	if err != nil {
		// 此时 GUI 尚未启动，错误只能输出到 stderr；正常运行时用户不会看到命令行。
		println("HexoDesk 启动失败:", err.Error())
	}
}
