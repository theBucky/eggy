package shell

import "github.com/egoist/mygo"

func installMenu(window *mygo.Window) {
	run := func(command MenuCommand) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			window.Show()
			MenuCommands.Broadcast(command)
		}
	}

	view := []*mygo.MenuItem{
		{Label: "Check for Upgrades", Accelerator: "Cmd+R", Click: run(Refresh)},
		mygo.Separator(),
		{Role: mygo.RoleToggleFullScreen},
	}

	if mygo.IsDev() {
		view = append(view,
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleForceReload},
			&mygo.MenuItem{Role: mygo.RoleToggleDevTools},
		)
	}

	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			mygo.Separator(),
			{Label: "Settings…", Accelerator: "Cmd+,", Click: run(Settings)},
			mygo.Separator(),
			{Role: mygo.RoleServices},
			mygo.Separator(),
			{Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleFileMenu},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu, Submenu: view},
		{Role: mygo.RoleWindowMenu},
	}))
}

// AppKit adds Services to the default web view menu.
func installContextMenu(window *mygo.Window) {
	menu := mygo.NewMenu([]*mygo.MenuItem{{Role: mygo.RoleCopy}})

	window.Page().OnContextMenu(func(e *mygo.ContextMenuEvent) {
		e.PreventDefault()

		if e.SelectionText != "" {
			go menu.Popup(window)
		}
	})
}
