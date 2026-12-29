package ui

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	vivaui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/hovercard"
	"github.com/vivaui/viva/ui/metriccard"
)

func (m *Model) paintSidebar() {
	t := m.T()
	theme := vivaui.PageTheme()
	canvas := vivaui.Canvas()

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

	vivaui.Row().Width(m.SidebarSpt.Pos).FillHeight().Children(func() {
		vivaui.Column().
			Grow(1).
			FillHeight().
			Background(chromeSurfaceColor(*theme)).
			Pad(12).
			Gap(10).
			Children(func() {
				vivaui.Text(t.Categories).FontSize(11).Bold().Muted().PadX(10)

				vivaui.Column().Gap(3).FillWidth().Children(func() {
					for _, item := range categories {
						active := m.Category == item.cat
						rowID := vivaui.ID()
						selBlend := float32(0)
						if active {
							selBlend = 1
						}
						if canvas != nil {
							selBlend = canvas.Animate(rowID, animSlotSelect, selBlend, motionSnap)
						}

						bg := vivaui.Color{}.Mix(theme.Accent, selBlend)
						fg := theme.Foreground.Mix(theme.AccentForeground, selBlend)
						iconCol := theme.MutedForeground.Mix(theme.Primary, selBlend)
						badgeBg := theme.Muted.Mix(theme.Primary, selBlend)
						badgeFg := theme.MutedForeground.Mix(theme.PrimaryForeground, selBlend)

						row := vivaui.Row().
							FillWidth().
							Height(34).
							Radius(theme.Metrics.RadiusControl).
							PadX(10).
							Gap(8).
							Items(vivaui.Center).
							Background(bg).
							Transition().
							Hover(vivaui.Look{}.Background(theme.Hover)).
							Pressed(vivaui.Look{}.Background(theme.Muted)).
							Focus(vivaui.Look{}.Ring(2, theme.Ring)).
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
							vivaui.Icon(item.icon).Size(15, 15).Color(iconCol).IconTransform(gfx.IconTransform{Scale: hoverIconScale})
							vivaui.Text(item.label).FontSize(13).Color(fg).Grow(1).Ellipsis()
							vivaui.Text(fmt.Sprintf("%d", m.Counts[item.cat])).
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

				vivaui.Divider().MarginY(2)

				vivaui.Row().FillWidth().Height(20).PadX(10).Items(vivaui.Center).Children(func() {
					vivaui.Text(t.QueuesHeader).FontSize(11).Bold().Muted().Grow(1)
					if len(m.Snap.Queues) > 0 && m.Manager != nil {
						allBtn := vivaui.Button(t.QueueStartAll).Icon(iconPlay).Ghost().XSmall().IconOnly().Height(20).Tooltip(t.QueueStartAll)
						if hoverScaleIcon(allBtn, 0.14).Clicked() {
							go m.Manager.StartAllQueues()
						}
					}
				})
				vivaui.Scroll().Grow(1).FillWidth().Gap(4).Children(func() {
					if len(m.Snap.Queues) == 0 {
						vivaui.Text(t.MainQueue).FontSize(12).Muted().PadX(10)
						return
					}
					for _, q := range m.Snap.Queues {
						q := q
						vivaui.Key(q.ID)
						vivaui.Row().
							FillWidth().
							Height(32).
							PadX(10).
							Radius(theme.Metrics.RadiusControl).
							Gap(8).
							Items(vivaui.Center).
							Children(func() {
								dotCol := theme.MutedForeground
								if q.Running {
									dotCol = theme.Success
								}
								vivaui.Row().Size(8, 8).Shrink(0).Radius(4).Background(dotCol)
								vivaui.Text(m.localizedQueueName(q.ID, q.Name)).FontSize(12).Grow(1).Ellipsis()
								btnLbl := t.QueueStart
								btnIcon := iconPlay
								if q.Running {
									btnLbl = t.QueueStop
									btnIcon = iconPause
								}
								qBtn := vivaui.Button(btnLbl).Icon(btnIcon).Ghost().XSmall()
								if hoverScaleIcon(qBtn, 0.14).Clicked() && m.Manager != nil {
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

				vivaui.Divider().MarginY(2)

				qShow := m.Snap.Quota.Show
				if vivaui.PageBounds().Height >= 640 && (m.Snap.Plan.In || m.Snap.Plan.Metered || m.Snap.Profile.ID != "" || (qShow != nil && qShow.Limit > 0)) {
					m.MetricsCard = metriccard.New().
						Title(t.ProfileHeader).
						Value(func() string {
							if m.Snap.Profile.Name != "" {
								return m.Snap.Profile.Name
							}
							return t.ProfileAuto
						}()).
						Icon(iconActivity).
						Description(func() string {
							switch {
							case qShow != nil && qShow.Over && qShow.Limit > 0:
								return fmt.Sprintf(t.QuotaUsedFmt, formatBytes(qShow.Used, t), formatBytes(qShow.Limit, t))
							case m.Snap.Plan.In:
								return t.PlanFreeHoursActive
							case m.Snap.Plan.Metered:
								return t.PlanMeteredLabel
							default:
								return m.TotalSpeedStr
							}
						}())
					if m.Snap.Plan.In {
						m.MetricsCard = m.MetricsCard.Up().Trend("FREE")
					} else if (qShow != nil && qShow.Over && !qShow.CarryOn) || m.Snap.Plan.Metered {
						m.MetricsCard = m.MetricsCard.Down()
					}
					metriccard.View("Network profile summary", m.MetricsCard).FillWidth()
					if qShow != nil && qShow.Over && !qShow.CarryOn && qShow.ID != "" && m.Manager != nil {
						qid := qShow.ID
						if vivaui.Button(t.QuotaCarryOn).Outline().XSmall().FillWidth().Clicked() {
							m.carryOnQuota(qid)
						}
					}
				}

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
					bridgeBtn := vivaui.Row().
						FillWidth().
						Height(34).
						PadX(10).
						Gap(8).
						Radius(theme.Metrics.RadiusControl).
						Background(theme.Background.WithAlpha(0.55)).
						Border(1, theme.Border.WithAlpha(0.75)).
						Items(vivaui.Center).
						Transition().
						Hover(vivaui.Look{}.Background(theme.Hover).Border(theme.Primary.WithAlpha(0.55))).
						Pressed(vivaui.Look{}.Background(theme.Muted)).
						Focus(vivaui.Look{}.Ring(2, theme.Ring)).
						HitWith(vivaui.ID(), browserLabel, gfx.HitOptions{
							Role:   gfx.RoleButton,
							Cursor: gfx.PointerCursorHand,
						}).
						Tooltip(t.ExtGuideTitle)
					bridgeBtn.Children(func() {
						vivaui.Row().Size(8, 8).Shrink(0).Radius(4).Background(dotCol)
						vivaui.Text(browserLabel).FontSize(11).Color(theme.Foreground.WithAlpha(0.86)).Grow(1).Ellipsis()
						vivaui.Icon(iconExternal).Size(13, 13).Shrink(0).Color(theme.MutedForeground)
					})
					if bridgeBtn.Clicked() {
						m.ExtGuideOpen = true
					}
					hovercard.View("Browser bridge info", &hovercard.Card{
						Anchor:      bridgeBtn,
						Title:       t.BrowserBridgeStatus,
						Description: statusTxt,
						Body: func() {
							vivaui.Wrap(t.BridgeHoverDesc).FontSize(11).Muted().Width(240)
						},
					})
				}

				if upd := m.Snap.Update; upd != nil && upd.Version != "" && upd.Pct >= 100 && upd.State != "failed" {
					updBtn := vivaui.Button(fmt.Sprintf(t.UpdateBadgeFmt, upd.Version)).
						Icon(iconDownload).
						ButtonRecipe(softPrimaryButtonRecipe).
						FillWidth().
						Small().
						Transition()
					if hoverScaleIcon(updBtn, 0.14).Clicked() {
						m.UpdateModalOpen = true
					}
				}

				vivaui.Row().FillWidth().Gap(6).Items(vivaui.Center).Children(func() {
					settingsBtn := vivaui.Button(t.Settings).Icon(iconSettings).Outline().Grow(1).Small().Tooltip(t.Settings + shortcutHint(","))
					if hoverRotateIcon(settingsBtn, 45).Clicked() {
						m.OpenSettingsModal(0)
					}
					grabBtn := vivaui.Button(t.GrabSiteTitle).Icon(iconGlobe).Outline().Small().IconOnly().Tooltip(t.GrabSiteTitle)
					if hoverScaleIcon(grabBtn, 0.14).Clicked() {
						m.OpenGrabModal("")
					}
					aboutBtn := vivaui.Button(t.AboutTitle).Icon(iconInfo).Outline().Small().IconOnly().Tooltip(t.AboutTitle + " (F1)")
					if hoverScaleIcon(aboutBtn, 0.14).Clicked() {
						m.OpenAboutModal()
					}
				})
			})
		vivaui.Row().Width(1).FillHeight().Background(theme.Border)
	})
}
