package uiapp

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func (m *Model) paintSidebar(c ui.C) {
	t := m.T()
	theme := c.Theme()
	canvas := c.Canvas()

	categories := []struct {
		cat   NavCategory
		label string
		icon  gfx.Icon
	}{
		{CatAll, t.CatAll, iconDownload},
		{CatActive, t.CatActive, iconActivity},
		{CatCompleted, t.CatCompleted, iconCheckCircle},
		{CatQueues, t.CatQueues, iconClock},
		{CatTorrents, t.CatTorrents, iconLayers},
		{CatVideo, t.CatVideo, iconFilm},
	}

	ui.Column(c).
		Width(m.SidebarSpt.Pos).
		FillHeight().
		Background(theme.Card).
		Pad(12).
		Gap(10).
		Children(func() {
			ui.Text(c, t.Categories).FontSize(11).Bold().Muted().PadX(4)

			ui.Column(c).Gap(3).FillWidth().Children(func() {
				for _, item := range categories {
					active := m.Category == item.cat
					rowID := ui.ID(c)
					selBlend := float32(0)
					if active {
						selBlend = 1
					}
					if canvas != nil {
						selBlend = canvas.Animate(rowID, animSlotSelect, selBlend, motionSnap)
					}

					bg := ui.Color{}.Mix(theme.Accent, selBlend)
					fg := theme.Foreground.Mix(theme.AccentForeground, selBlend)
					iconCol := theme.MutedForeground.Mix(theme.Primary, selBlend)
					badgeBg := theme.Muted.Mix(theme.Primary, selBlend)
					badgeFg := theme.MutedForeground.Mix(theme.PrimaryForeground, selBlend)

					row := ui.Row(c).
						FillWidth().
						Height(34).
						Radius(theme.Metrics.RadiusControl).
						PadX(10).
						Gap(8).
						Items(ui.Center).
						Background(bg).
						Transition().
						Hover(ui.Look{}.Background(theme.Hover)).
						Pressed(ui.Look{}.Background(theme.Muted)).
						Focus(ui.Look{}.Ring(2, theme.Ring)).
						HitWith(rowID, item.label, gfx.HitOptions{Selected: active, Cursor: gfx.PointerCursorHand})

					hoverIconScale := float32(1)
					if canvas != nil {
						var hv float32
						if row.State().Hovered {
							hv = 1
						}
						hoverIconScale = 1 + canvas.Animate(rowID, animSlotHover, hv, motionSnap)*0.14
					}

					row.Children(func() {
						ui.Icon(c, item.icon).Size(15, 15).Color(iconCol).IconTransform(gfx.IconTransform{Scale: hoverIconScale})
						ui.Text(c, item.label).FontSize(13).Color(fg).Grow(1).Ellipsis()
						ui.Text(c, fmt.Sprintf("%d", m.Counts[item.cat])).
							FontSize(11).
							Mono().
							MinWidth(24).
							TextCenter().
							Color(badgeFg).
							Background(badgeBg).
							Radius(9).
							PadX(6).
							PadY(1)
					})
					if row.Clicked() {
						m.Category = item.cat
						m.ApplyFilter()
					}
				}
			})

			ui.Divider(c).MarginY(2)

			ui.Text(c, t.QueuesHeader).FontSize(11).Bold().Muted().PadX(4)
			ui.Scroll(c).Grow(1).FillWidth().Gap(4).Children(func() {
				if len(m.Snap.Queues) == 0 {
					ui.Text(c, t.MainQueue).FontSize(12).Muted().PadX(6)
					return
				}
				for _, q := range m.Snap.Queues {
					q := q
					ui.Row(c.Key(q.ID)).
						FillWidth().
						Height(30).
						PadX(8).
						Radius(theme.Metrics.RadiusControl).
						Gap(8).
						Items(ui.Center).
						Children(func() {
							dotCol := theme.MutedForeground
							if q.Running {
								dotCol = theme.Success
							}
							ui.Row(c).Size(8, 8).Radius(4).Background(dotCol)
							ui.Text(c, m.localizedQueueName(q.ID, q.Name)).FontSize(12).Grow(1).Ellipsis()
							btnLbl := t.QueueStart
							btnIcon := iconPlay
							if q.Running {
								btnLbl = t.QueueStop
								btnIcon = iconPause
							}
							qBtn := ui.Button(c, btnLbl).Icon(btnIcon).Ghost().XSmall()
							if hoverScaleIcon(c, qBtn, 0.14).Clicked() && m.Manager != nil {
								go func() {
									if q.Running {
										m.Manager.StopQueue(q.ID)
									} else {
										m.Manager.StartQueue(q.ID, false)
									}
								}()
							}
						})
				}
			})

			ui.Divider(c).MarginY(2)

			if m.Bridge != nil || m.BridgeStatus != "" {
				statusTxt, statusKind := m.bridgeIndicatorState()
				dotCol := theme.MutedForeground // gray when disconnected
				switch statusKind {
				case bridgeStateConnected:
					dotCol = theme.Success
				case bridgeStateWarning:
					dotCol = theme.Danger
				}
				ui.Row(c).Gap(6).Items(ui.Center).PadX(4).Children(func() {
					ui.Row(c).Size(7, 7).Radius(4).Background(dotCol)
					ui.Text(c, t.BrowserPrefix+": "+statusTxt).FontSize(11).Muted().Grow(1).Ellipsis()
				})
			}

			if m.Snap.Update != nil && m.Snap.Update.Version != "" {
				updBtn := ui.Button(c, fmt.Sprintf(t.UpdateBadgeFmt, m.Snap.Update.Version)).
					Icon(iconDownload).
					ButtonRecipe(softPrimaryButtonRecipe).
					FillWidth().
					Small().
					Transition()
				if hoverScaleIcon(c, updBtn, 0.14).Clicked() {
					m.AboutOpen = true
				}
			}

			ui.Row(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
				settingsBtn := ui.Button(c, t.Settings).Icon(iconSettings).Outline().Grow(1).Small().Tooltip(shortcutLabel(","))
				if hoverRotateIcon(c, settingsBtn, 45).Clicked() {
					m.OpenSettingsModal(0)
				}
				aboutBtn := ui.Button(c, t.AboutTitle).Icon(iconInfo).Outline().Small().IconOnly().Tooltip(t.AboutTitle + " (F1)")
				if hoverScaleIcon(c, aboutBtn, 0.14).Clicked() {
					m.AboutOpen = true
				}
			})
		})
}
