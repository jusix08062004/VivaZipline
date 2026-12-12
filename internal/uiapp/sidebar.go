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

	ui.Row(c).Width(m.SidebarSpt.Pos).FillHeight().Children(func() {
		ui.Column(c).
			Grow(1).
			FillHeight().
			Background(chromeSurfaceColor(*theme)).
			Pad(12).
			Gap(10).
			Children(func() {
				ui.Text(c, t.Categories).FontSize(11).Bold().Muted().PadX(10)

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
								MinWidth(26).
								Shrink(0).
								TextCenter().
								Color(badgeFg).
								Background(badgeBg).
								Radius(9).
								PadX(7).
								PadY(2)
						})
						if row.Clicked() {
							m.Category = item.cat
							m.ApplyFilter()
						}
					}
				})

				ui.Divider(c).MarginY(2)

				ui.Text(c, t.QueuesHeader).FontSize(11).Bold().Muted().PadX(10)
				ui.Scroll(c).Grow(1).FillWidth().Gap(4).Children(func() {
					if len(m.Snap.Queues) == 0 {
						ui.Text(c, t.MainQueue).FontSize(12).Muted().PadX(10)
						return
					}
					for _, q := range m.Snap.Queues {
						q := q
						ui.Row(c.Key(q.ID)).
							FillWidth().
							Height(32).
							PadX(10).
							Radius(theme.Metrics.RadiusControl).
							Gap(8).
							Items(ui.Center).
							Children(func() {
								dotCol := theme.MutedForeground
								if q.Running {
									dotCol = theme.Success
								}
								ui.Row(c).Size(8, 8).Shrink(0).Radius(4).Background(dotCol)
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
					browserLabel := t.BrowserPrefix + ": " + statusTxt
					bridgeBtn := ui.Row(c).
						FillWidth().
						Height(34).
						PadX(10).
						Gap(8).
						Radius(theme.Metrics.RadiusControl).
						Background(theme.Background.WithAlpha(0.55)).
						Border(1, theme.Border.WithAlpha(0.75)).
						Items(ui.Center).
						Transition().
						Hover(ui.Look{}.Background(theme.Hover).Border(theme.Primary.WithAlpha(0.55))).
						Pressed(ui.Look{}.Background(theme.Muted)).
						Focus(ui.Look{}.Ring(2, theme.Ring)).
						HitWith(ui.ID(c), browserLabel, gfx.HitOptions{
							Role:   gfx.RoleButton,
							Cursor: gfx.PointerCursorHand,
						}).
						Tooltip(t.ExtGuideTitle)
					bridgeBtn.Children(func() {
						ui.Row(c).Size(8, 8).Shrink(0).Radius(4).Background(dotCol)
						ui.Text(c, browserLabel).FontSize(11).Color(theme.Foreground.WithAlpha(0.86)).Grow(1).Ellipsis()
						ui.Icon(c, iconExternal).Size(13, 13).Shrink(0).Color(theme.MutedForeground)
					})
					if bridgeBtn.Clicked() {
						m.ExtGuideOpen = true
					}
				}

				if upd := m.Snap.Update; upd != nil && upd.Version != "" && upd.Pct >= 100 && upd.State != "failed" {
					updBtn := ui.Button(c, fmt.Sprintf(t.UpdateBadgeFmt, upd.Version)).
						Icon(iconDownload).
						ButtonRecipe(softPrimaryButtonRecipe).
						FillWidth().
						Small().
						Transition()
					if hoverScaleIcon(c, updBtn, 0.14).Clicked() {
						m.UpdateModalOpen = true
					}
				}

				ui.Row(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
					settingsBtn := ui.Button(c, t.Settings).Icon(iconSettings).Outline().Grow(1).Small().Tooltip(t.Settings + shortcutHint(","))
					if hoverRotateIcon(c, settingsBtn, 45).Clicked() {
						m.OpenSettingsModal(0)
					}
					aboutBtn := ui.Button(c, t.AboutTitle).Icon(iconInfo).Outline().Small().IconOnly().Tooltip(t.AboutTitle + " (F1)")
					if hoverScaleIcon(c, aboutBtn, 0.14).Clicked() {
						m.AboutOpen = true
					}
				})
			})
		ui.Row(c).Width(1).FillHeight().Background(theme.Border)
	})
}
