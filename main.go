package main

import (
	"log"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
	"github.com/theBucky/eggy/internal/apps"
	"github.com/theBucky/eggy/internal/optimize"
	"github.com/theBucky/eggy/internal/packages"
	"github.com/theBucky/eggy/internal/repos"
	"github.com/theBucky/eggy/internal/shell"
)

func main() {
	appService := &apps.Service{}
	shellService := &shell.Service{}

	mygo.BindAs("AppService", appService)
	mygo.BindAs("PackageService", &packages.Service{})
	mygo.BindAs("RepoService", &repos.Service{})
	mygo.BindAs("OptimizeService", &optimize.Service{})
	mygo.BindAs("ShellService", shellService)

	mygo.App.WhenReady(func() { shell.Open(shellService) })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { apps.DiscardWaiting(appService) })

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
