//go:build !windows

package uiapp

import "github.com/vivaui/viva/app"

func initPlatformNotifications() {}

func sendPlatformNotification(a *app.Application, m *Model, title, body, fullPath string, showActions bool) {
	onActivate := func() {
		openOrRevealCompletedDownload(fullPath, "open", func() {
			m.Post(func() {
				if m.MainWindow != nil {
					m.MainWindow.Show()
				}
			})
		})
	}
	if a != nil {
		_, _ = a.ShowNotification(app.Notification{Title: title, Body: body}, app.NotificationEvents{
			OnActivate: onActivate,
		})
		return
	}
	_ = app.SendNotification(app.Notification{Title: title, Body: body})
}

func sendUpdateNotification(a *app.Application, m *Model, title, body string) {
	if a != nil {
		_, _ = a.ShowNotification(app.Notification{Title: title, Body: body}, app.NotificationEvents{
			OnActivate: func() {
				m.Post(func() {
					if m.MainWindow != nil {
						m.MainWindow.Show()
					}
					m.BeginUpdateInModal()
				})
			},
		})
	}
}
