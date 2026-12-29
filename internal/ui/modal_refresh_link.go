package ui

import (
	"context"
	"strings"
	"time"

	"github.com/vivaui/viva/app"
	vivaui "github.com/vivaui/viva/ui"

	"vivazipline/internal/engine"
)

// RefreshLinkDialogState holds state for updating a time-limited/expired HTTP download URL.
type RefreshLinkDialogState struct {
	Open     bool
	Detached bool
	Applying bool
	DLID     string
	Name     string
	OldURL   string
	NewURL   string
	PageURL  string
	Error    string
}

// OpenRefreshLinkModal opens the Update Link dialog for a resumable/unfinished HTTP download.
func (m *Model) OpenRefreshLinkModal(dl engine.DLView) {
	m.OpenRefreshLinkModalIn(dl, false)
}

// OpenRefreshLinkModalIn opens the Update Link dialog in the main or detached inspector window.
func (m *Model) OpenRefreshLinkModalIn(dl engine.DLView, detached bool) {
	if dl.ID == "" || dl.Torrent != nil || dl.Status == engine.StCompleted {
		return
	}
	st := RefreshLinkDialogState{
		Open:     true,
		Detached: detached,
		DLID:     dl.ID,
		Name:     dl.Name,
		OldURL:   dl.URL,
	}
	if clip, err := app.ClipboardText(); err == nil {
		if parsed, ok := engine.ParseHTTPURL(clip); ok && !engine.IsMagnet(parsed) && parsed != dl.URL {
			st.NewURL = parsed
		}
	}
	m.RefreshLink = st
	if detached && m.InspInvalidator != nil {
		m.InspInvalidator.Invalidate()
	}
}

func (m *Model) pasteRefreshLinkFromClipboard() {
	if clip, err := app.ClipboardText(); err == nil {
		if parsed, ok := engine.ParseHTTPURL(clip); ok && !engine.IsMagnet(parsed) {
			m.RefreshLink.NewURL = parsed
			m.RefreshLink.Error = ""
		}
	}
}

func (m *Model) tryBrowserRefreshLink() {
	if m.Manager == nil || m.RefreshLink.DLID == "" {
		return
	}
	res := m.Manager.RefreshLink(m.RefreshLink.DLID)
	switch res {
	case "auto", "page":
		m.RefreshLink.Open = false
		m.ShowToast(m.T().RefreshLinkBrowserMsg)
	default:
		m.RefreshLink.Error = m.T().RefreshLinkDesc
	}
}

func (m *Model) submitRefreshLink() {
	if m.Manager == nil || m.RefreshLink.Applying || m.RefreshLink.DLID == "" {
		return
	}
	newURL := strings.TrimSpace(m.RefreshLink.NewURL)
	if newURL == "" {
		m.RefreshLink.Error = m.T().AddErrEmptyURL
		return
	}
	id := m.RefreshLink.DLID
	m.RefreshLink.Applying = true
	m.RefreshLink.Error = ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		err := m.Manager.ReplaceDownloadURL(ctx, id, newURL)
		m.Post(func() {
			if m.RefreshLink.DLID != id {
				return
			}
			m.RefreshLink.Applying = false
			if err != nil {
				m.RefreshLink.Error = err.Error()
				return
			}
			m.RefreshLink.Open = false
			m.ShowSuccessToast(m.T().RefreshLinkSuccess)
			m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
		})
	}()
}

func (m *Model) paintRefreshLinkModal() {
	if !m.RefreshLink.Open {
		return
	}
	t := m.T()
	theme := vivaui.PageTheme()

	vivaui.Modal(&m.RefreshLink.Open, t.RefreshLinkTitle, vivaui.ModalSpec{
		Description: t.RefreshLinkDesc,
		Width:       min(float32(540), max(vivaui.PageBounds().Width-32, 340)),
	}, func() {
		vivaui.Column().FillWidth().Gap(10).Children(func() {
			if m.RefreshLink.Name != "" {
				vivaui.Text(m.RefreshLink.Name).FontSize(13).Bold().Ellipsis()
			}
			if m.RefreshLink.OldURL != "" {
				vivaui.Column().FillWidth().Pad(8).Gap(2).Radius(7).Background(theme.Muted.WithAlpha(0.45)).Border(1, theme.Border).Children(func() {
					vivaui.Text(t.RefreshLinkCurrent).FontSize(11).Muted()
					vivaui.Text(m.RefreshLink.OldURL).FontSize(11).Mono().Color(theme.MutedForeground).Ellipsis()
				})
			}
			vivaui.Text(t.RefreshLinkNew).FontSize(12).Bold()
			vivaui.Row().FillWidth().Gap(8).Items(vivaui.Center).Children(func() {
				f := vivaui.TextField(&m.RefreshLink.NewURL, t.RefreshLinkNew, t.RefreshLinkHolder).
					AutoFocus().
					Grow(1)
				if f.Submitted() {
					m.submitRefreshLink()
				}
				if vivaui.Button(t.RefreshLinkPaste).Outline().Small().Disabled(m.RefreshLink.Applying).Clicked() {
					m.pasteRefreshLinkFromClipboard()
				}
			})
			if m.RefreshLink.Error != "" {
				vivaui.Paragraph(m.RefreshLink.Error, 3).FontSize(12).Color(theme.Danger).FillWidth()
			}
		})
	}, func() {
		if vivaui.Button(t.RefreshLinkBrowser).Outline().Small().Disabled(m.RefreshLink.Applying || m.Manager == nil).Clicked() {
			m.tryBrowserRefreshLink()
		}
		vivaui.Spacer()
		if vivaui.Button(t.Cancel).Outline().Disabled(m.RefreshLink.Applying).Clicked() {
			m.RefreshLink.Open = false
			return
		}
		if vivaui.Button(t.RefreshLinkApply).Icon(iconRefresh).ButtonRecipe(softPrimaryButtonRecipe).Loading(m.RefreshLink.Applying).Disabled(m.RefreshLink.Applying).Transition().Clicked() {
			m.submitRefreshLink()
		}
	})
}
