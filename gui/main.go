package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title: "NetTune",
		// 注意：本机 Xft.dpi=132（缩放 1.375），Wails 的尺寸单位是 CSS px。
		// 原先 1024x768 在 HiDPI 下 CSS 视口只有 ~745px，导航会被挤压。
		Width:     1180,
		Height:    820,
		MinWidth:  660,
		MinHeight: 480,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Linux: &linux.Options{
			// 窗口图标（最小化/任务栏），与桌面菜单的 nettune.png 同源
			Icon: appIcon,
			// 与 .desktop 文件名一致，窗口才能正确归组到桌面图标
			ProgramName: "nettune-gui",
			// 保持与未设置 Linux 选项时一致的保守渲染策略（软件渲染，兼容性最好）
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
