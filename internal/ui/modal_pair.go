package ui

import (
	"fmt"

	vivaui "github.com/vivaui/viva/ui"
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

func (m *Model) paintPairModal() {
	if !m.Pair.Open {
		return
	}
	t := m.T()
	theme := vivaui.PageTheme()
	browser := m.Pair.Browser
	if browser == "" {
		browser = t.BrowserPrefix
	}
	ver := m.Pair.Version
	if ver == "" {
		ver = "—"
	}

	vivaui.Modal(&m.Pair.Open, t.PairTitle, vivaui.ModalSpec{
		Width: min(float32(460), max(vivaui.PageBounds().Width-48, 320)),
	}, func() {
		vivaui.Column().FillWidth().Gap(10).Children(func() {
			vivaui.Paragraph(fmt.Sprintf(t.PairDescFmt, browser, ver), 4).
				FontSize(13).
				Color(theme.Foreground)
			if m.Pair.Origin != "" {
				vivaui.Text(m.Pair.Origin).
					FontSize(11).
					Mono().
					Color(theme.MutedForeground).
					Ellipsis()
			}
		})
	}, func() {
		if vivaui.Button(t.PairDeny).Outline().Clicked() {
			m.answerPairing(false)
			return
		}
		if vivaui.Button(t.PairAllow).ButtonRecipe(softPrimaryButtonRecipe).Transition().Clicked() {
			m.answerPairing(true)
			return
		}
	})
	if !m.Pair.Open && m.Pair.ID != "" {
		m.answerPairing(false)
	}
}
