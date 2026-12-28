package uiapp

import (
	"fmt"
	"os"
	"strings"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"vivazipline/internal/bridge"
	"vivazipline/internal/engine"
)

func copyClipboardText(s string) error {
	return app.SetClipboardText(s)
}

func (m *Model) page() {
	t := m.T()
	theme := ui.PageTheme()

	// Global keyboard shortcuts (Cmd on macOS, Ctrl on Windows/Linux)
	if ui.Shortcut(ui.Primary, "n") {
		m.OpenAddModal("", "", "")
	}
	if ui.Shortcut(ui.Primary, ",") {
		m.OpenSettingsModal(0)
	}
	if ui.Shortcut(ui.Primary, "f") {
		m.FocusSearch = true
	}
	if ui.Shortcut(ui.Alt, "t") || ui.Shortcut(ui.Primary|ui.Shift, "t") {
		m.ToggleTheme()
	}
	if ui.Shortcut(ui.Primary, "i") && m.SelectedID != "" {
		m.DetailOpen = !m.DetailOpen
	}
	if ui.Shortcut(ui.Primary, "p") {
		m.ToggleSelectedStartPause()
	}
	if ui.Shortcut(0, "f1") {
		m.OpenAboutModal()
	}

	// Drain any dropped files routed through ui.FileDropState.
	// Use m.Post instead of ui.After because Drop events run through repaint, not AfterPaint.
	if _, paths := m.Drop.Dropped(); len(paths) > 0 {
		m.Post(func() {
			m.handleDroppedFiles(paths)
		})
	}

	root := ui.Stack().Fill().Background(theme.Background).DropFiles(&m.Drop)
	root.Children(func() {
		ui.Column().Fill().Children(func() {
			m.paintTitlebar()

			ui.Row().Grow(1).FillWidth().Clip().Children(func() {
				m.paintSidebar()
				ui.Splitter(&m.SidebarSpt).Mins(sidebarMinW, sidebarWorkspace).Label(t.Categories)

				ui.Column().Grow(1).FillHeight().Clip().Children(func() {
					if m.DetailOpen && m.SelectedID != "" {
						ui.Column().Height(m.DetailSpt.Pos).FillWidth().Children(func() {
							m.paintDownloadWorkspace()
						})
						ui.Splitter(&m.DetailSpt).Mins(detailMinListH, detailMinH).Label(t.Details)
						ui.Key("detail-panel")
						ui.Column().
							Grow(1).
							FillWidth().
							Presence(panelPresence).
							Children(func() {
								m.paintDetailPanel(&m.DetailTab, &m.ChartView, false)
							})
					} else {
						m.paintDownloadWorkspace()
					}
				})
			})
		})

		if m.Drop.Over() {
			ui.Key("drop-overlay")
			ui.Row().
				Absolute().
				Inset(12).
				Radius(12).
				Background(theme.Primary.WithAlpha(0.12)).
				Border(2, theme.Primary).
				Dashed().
				Center().
				Presence(overlayPresence).
				Hit(ui.ID(), t.DropHit).
				Children(func() {
					ui.Column().Center().Gap(6).Children(func() {
						ui.Text(t.DropTitle).FontSize(18).Bold().Color(theme.Primary)
						ui.Text(t.DropSubtitle).FontSize(12).Muted()
					})
				})
		}

		if m.Settings.Open || m.Add.Open || m.AboutOpen || m.UpdateModalOpen || m.ClearConfirmOpen || m.Pair.Open || m.ExtGuideOpen || m.RefreshLink.Open || m.QR.Open {
			scrimCol := gfx.RGBA(15, 23, 42, 0.44)
			if m.Dark {
				scrimCol = gfx.RGBA(4, 7, 14, 0.62)
			}
			ui.Overlay(ui.OverlaySpec{
				Band:   ui.LayerDrag,
				Bounds: ui.PageBounds(),
			}).Children(func() {
				ui.Row().Fill().Background(scrimCol)
			})
		}

		m.paintAddModal()
		m.paintSettingsModal()
		m.paintAboutModal()
		m.paintUpdateModal()
		m.paintClearHistoryModal()
		m.paintPairModal()
		m.paintExtGuideModal()
		m.paintRefreshLinkModal()
		m.paintQRModal()

		ui.Toasts(&m.Toaster)
		if id, ok := m.Toaster.Acted(); ok && id == m.updateToastID {
			ui.After(func() {
				m.BeginUpdateInModal()
			})
		}
	})
}

// NewMainConfig builds the Viva v0.7.1 app.Config for the main window (also used by app.NewDriver in tests).
func NewMainConfig(m *Model) app.Config {
	baseCfg := app.Config{
		Title:          "VivaZipline Download Manager",
		Class:          "dev.vivazipline.app",
		Icon:           m.AppWindowIcon(),
		Width:          1160,
		Height:         740,
		MinWidth:       820,
		MinHeight:      500,
		WindowMode:     app.WindowCustomTitlebar,
		TitlebarHeight: titlebarHeight,
		Invalidator:    m.Invalidator,
		OnWake:         m.OnWake,
	}

	baseCfg.WindowControls = func() app.WindowControlsStyle {
		t := m.Theme()
		return app.WindowControlsStyle{
			Foreground:      t.Foreground,
			Hover:           t.Hover,
			Close:           t.Danger,
			CloseForeground: t.DangerForeground,
		}
	}

	// Fallback handler for OS drops or tests that send paths without prior over/hover events
	baseCfg.OnFileDrop = func(e gfx.FileDropEvent) gfx.EventResult {
		if e.Phase == gfx.FileDropDrop && len(e.Paths) > 0 {
			m.handleDroppedFiles(e.Paths)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}

	page := ui.NewPage(ui.PageConfig{
		View:        m.page,
		Theme:       &m.ThemeVal,
		Invalidator: m.Invalidator,
	})
	return desktop.Configure(page, baseCfg)
}

func (m *Model) handleDroppedFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	defer func() {
		if m.Invalidator != nil {
			m.Invalidator.Invalidate()
		}
	}()
	for _, p := range paths {
		low := strings.ToLower(p)
		if strings.HasSuffix(low, ".torrent") && m.Manager != nil {
			if err := m.OpenLocalTorrentFile(p); err != nil {
				m.ShowErrorToast(".torrent: " + err.Error())
				continue
			}
			return
		}
		if strings.HasSuffix(low, ".txt") || strings.HasSuffix(low, ".url") || strings.HasSuffix(low, ".lst") {
			if data, err := os.ReadFile(p); err == nil {
				added := 0
				var firstURL string
				for _, line := range strings.Split(string(data), "\n") {
					line = strings.TrimSpace(line)
					if strings.HasPrefix(line, "URL=") {
						line = strings.TrimPrefix(line, "URL=")
					}
					if parsed, ok := engine.ParseHTTPURL(line); ok {
						if firstURL == "" {
							firstURL = parsed
						}
						if m.Manager != nil && added > 0 {
							m.Manager.Add(engine.AddReq{URL: parsed, Start: true})
						}
						added++
					}
				}
				if added == 1 && firstURL != "" {
					m.OpenAddModal(firstURL, "", "")
					return
				} else if added > 1 && firstURL != "" && m.Manager != nil {
					m.Manager.Add(engine.AddReq{URL: firstURL, Start: true})
					m.ShowSuccessToast(fmt.Sprintf("%d", added))
					return
				}
			}
		}
	}
}

// Run launches the Viva application event loop, main window, native tray icon, and engine hooks.
func Run(mgr *engine.Manager, br *bridge.Server, startHidden bool) error {
	// Register Viva's OS Keychain / Credential Manager secret backend for proxy & site credentials.
	engine.SetSecretBackend(engine.SecretBackend{
		Store:  app.StoreSecret,
		Load:   app.LoadSecret,
		Delete: app.DeleteSecret,
	})

	model := NewModel(mgr, br)

	return app.RunApplication(func(a *app.Application) error {
		initPlatformNotifications()
		model.App = a

		cfg := NewMainConfig(model)
		var mainWin *app.Window
		var trayItem *app.StatusItem

		cfg.OnCloseRequest = func(allow func()) {
			if mgr != nil && mgr.SettingsSnapshot().Tray && trayItem != nil {
				mainWin.Hide()
				return
			}
			allow()
		}
		origOnClosed := cfg.OnClosed
		cfg.OnClosed = func() {
			if origOnClosed != nil {
				origOnClosed()
			}
			model.releaseSleepGuard()
			if mgr != nil {
				mgr.Shutdown()
			}
			a.Quit()
		}

		var releaseShowGuard func()
		if startHidden {
			releaseShowGuard = suppressInitialWindowShow()
		}
		win, err := a.OpenWindow(cfg, new(gfx.Canvas))
		if err != nil {
			if releaseShowGuard != nil {
				releaseShowGuard()
			}
			return err
		}
		mainWin = win
		model.MainWindow = win
		_ = win.SetIcon(model.AppWindowIcon())
		if startHidden {
			win.Hide()
			if releaseShowGuard != nil {
				releaseShowGuard()
			}
		}

		// Native system tray / menu bar status item
		if item, err := a.AddStatusItem(app.StatusItemConfig{
			Tooltip: "VivaZipline Download Manager",
			Icon:    makeTrayIconForPreset(model.IconID, model.Dark),
			OnClick: func(app.StatusClick) {
				win.Show()
			},
			Menu: func() []app.MenuItem {
				t := model.T()
				running := 0
				resumable := 0
				autoOn := model.EffectiveAutostart()
				if mgr != nil {
					running = len(mgr.AllRunningIDs())
					resumable = len(mgr.AllResumableIDs())
				}
				return []app.MenuItem{
					{
						ID:       "tray-pause-all",
						Title:    t.TrayPauseAll,
						Disabled: running == 0,
						OnSelect: func() {
							if mgr != nil {
								go mgr.PauseAll()
							}
						},
					},
					{
						ID:       "tray-resume-all",
						Title:    t.TrayResumeAll,
						Disabled: resumable == 0,
						OnSelect: func() {
							if mgr != nil {
								go mgr.ResumeAll()
							}
						},
					},
					{
						ID:      "tray-autostart",
						Title:   t.SettingsAutostart,
						Checked: autoOn,
						OnSelect: func() {
							_ = model.ToggleAutostart()
						},
					},
					{Separator: true},
					{
						ID:    "tray-show",
						Title: t.TrayShow,
						OnSelect: func() {
							win.Show()
						},
					},
					{
						ID:    "tray-quit",
						Title: t.TrayQuit,
						OnSelect: func() {
							model.releaseSleepGuard()
							if mgr != nil {
								mgr.Shutdown()
							}
							a.Quit()
						},
					},
				}
			},
		}); err == nil {
			trayItem = item
			model.TrayItem = item
			model.lastTrayTip = model.trayTooltipText()
			item.SetTooltip(model.lastTrayTip)
		}

		engine.SetUIHooks(engine.UIHooks{
			BringToFront: func() {
				win.Show()
				model.Post(func() {
					win.Show()
				})
			},
			Notify: func(title, text string, _ bool) {
				sendPlatformNotification(a, model, title, text, "", false)
			},
			NotifyDone: func(name string) {
				sendPlatformNotification(a, model, model.T().NotifyDoneTitle, name, "", false)
			},
			NotifyDoneFile: func(name, fullPath string) {
				sendPlatformNotification(a, model, model.T().NotifyDoneTitle, name, fullPath, true)
			},
			OnChange: func() {
				model.NotifyEngineChange()
			},
			OnCommand: func(cmd string) {
				model.Post(func() {
					win.Show()
					switch cmd {
					case "add":
						model.OpenAddModal("", "", "")
					case "browser":
						model.OpenSettingsModal(2)
					}
				})
			},
			Quit: func() {
				model.Post(func() {
					model.releaseSleepGuard()
					if mgr != nil {
						mgr.Shutdown()
					}
					a.Quit()
				})
			},
		})
		if model.Invalidator != nil {
			model.Invalidator.Invalidate()
		}

		return nil
	})
}
