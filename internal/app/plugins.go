package app

import (
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/plugin"
)

// pluginsView lists the plugins, to turn them on and off.
func (a *App) pluginsView() {
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Text("Plugins").Style(title, s.Grow(1))
			withIcon(ui.Button(""), iconFolder, "Open folder").Key("open-plugins").OnClick(a.openPluginFolder)
			withIcon(ui.Button(""), iconReload, "Reload").Key("reload-plugins").OnClick(a.reloadPlugins)
		})
		ui.Text("Plugins are small JavaScript programs. They run in a sandbox and can only do what is listed on them.").
			Style(muted)
		ui.Dynamic(func() {
			a.revision.Get()
			for _, p := range a.plugins.Plugins() {
				a.pluginPanel(p)
			}
		})
	})
}

func (a *App) pluginPanel(p *plugin.Plugin) {
	ui.Row().Style(panel, s.Padding(18, 20), s.Gap(18)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Text(p.Name).Style(heading)
				ui.Text(p.Version).Style(small)
			})
			if p.Description != "" {
				ui.Text(p.Description).Style(muted, s.LineHeight(1.45))
			}
			if p.Err != nil {
				ui.Text(p.Err.Error()).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			}
			ui.Row().Style(s.Gap(6)).Children(func() {
				for _, permission := range p.Permissions {
					ui.Text(permission.Describe()).
						Style(small, s.Padding(2, 8), s.Radius(6), s.Background(s.Palette.SurfaceHover))
				}
			})
		})
		if p.CanEnable() {
			on := ui.NewSignal(p.Enabled)
			ui.Watch(on.Get, func(now, _ bool) {
				if now != p.Enabled {
					a.setPluginEnabled(p.ID, now)
				}
			})
			ui.Switch(on, "").Label("Enable " + p.Name).Key("plugin-" + p.ID)
		}
	})
}

func (a *App) openPluginFolder() {
	if a.report(os.MkdirAll(a.plugins.Dir(), 0o755)) {
		mygo.Shell.OpenPath(a.plugins.Dir())
	}
}
