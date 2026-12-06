package uiapp

import (
	"fmt"

	"github.com/vivaui/viva/ui"
)

// PairDialogState holds a pending browser-extension HTTP pairing request.
type PairDialogState struct {
	Open    bool
	ID      string
	Browser string
	Version string
	Origin  string
}

// OpenPairModal displays the pairing confirmation dialog for a browser extension request.
func (m *Model) OpenPairModal(id, browser, version, origin string) {
	if id == "" {
		return
	}
	m.Pair = PairDialogState{
		Open:    true,
		ID:      id,
		Browser: browser,
		Version: version,
		Origin:  origin,
	}
}

func (m *Model) answerPairing(allow bool) {
	id := m.Pair.ID
	m.Pair = PairDialogState{}
	if id != "" && m.Bridge != nil {
		m.Bridge.AnswerPairing(id, allow)
	}
}

func (m *Model) paintPairModal(c ui.C) {
	if !m.Pair.Open {
		return
	}
	t := m.T()
	theme := c.Theme()
	browser := m.Pair.Browser
	if browser == "" {
		browser = t.BrowserPrefix
	}
	ver := m.Pair.Version
	if ver == "" {
		ver = "—"
	}

	ui.Modal(c, &m.Pair.Open, t.PairTitle, ui.ModalSpec{
		Width: min(float32(460), max(c.Bounds().Width-48, 320)),
	}, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			ui.Paragraph(c, fmt.Sprintf(t.PairDescFmt, browser, ver), 4).
				FontSize(13).
				Color(theme.Foreground)
			if m.Pair.Origin != "" {
				ui.Text(c, m.Pair.Origin).
					FontSize(11).
					Mono().
					Color(theme.MutedForeground).
					Ellipsis()
			}
		})
	}, func() {
		if ui.Button(c, t.PairDeny).Outline().Clicked() {
			m.answerPairing(false)
			return
		}
		if ui.Button(c, t.PairAllow).ButtonRecipe(softPrimaryButtonRecipe).Transition().Clicked() {
			m.answerPairing(true)
			return
		}
	})
	if !m.Pair.Open && m.Pair.ID != "" {
		m.answerPairing(false)
	}
}
