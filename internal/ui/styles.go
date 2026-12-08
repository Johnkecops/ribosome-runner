package ui

import "github.com/charmbracelet/lipgloss"

// Theme holds all Lip Gloss styles for the terminal interface.
type Theme struct {
	NoColor bool

	Frame          lipgloss.Style
	Title          lipgloss.Style
	Subtitle       lipgloss.Style
	HUDLabel       lipgloss.Style
	HUDValue       lipgloss.Style
	Combo          lipgloss.Style
	HeartFull      lipgloss.Style
	HeartEmpty     lipgloss.Style
	ActiveBox      lipgloss.Style
	PastBox        lipgloss.Style
	FutureBox      lipgloss.Style
	HighlightBadge lipgloss.Style
	Cursor         lipgloss.Style
	ChoiceBox      lipgloss.Style
	ChoiceKey      lipgloss.Style
	Peptide        lipgloss.Style
	PeptideStart   lipgloss.Style
	PeptideStop    lipgloss.Style
	FeedbackOK     lipgloss.Style
	FeedbackErr    lipgloss.Style
	FeedbackInfo   lipgloss.Style
	TimerHigh      lipgloss.Style
	TimerMid       lipgloss.Style
	TimerLow       lipgloss.Style
	TimerTrack     lipgloss.Style
	MenuSelected   lipgloss.Style
	MenuItem       lipgloss.Style
	Footer         lipgloss.Style
	Dim            lipgloss.Style

	BaseA lipgloss.Style
	BaseT lipgloss.Style
	BaseU lipgloss.Style
	BaseC lipgloss.Style
	BaseG lipgloss.Style
}

// NewTheme returns a styled Theme, honoring noColor accessibility mode.
func NewTheme(noColor bool) Theme {
	if noColor {
		plain := lipgloss.NewStyle()
		bold := lipgloss.NewStyle().Bold(true)
		return Theme{
			NoColor:        true,
			Frame:          lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1),
			Title:          bold,
			Subtitle:       plain,
			HUDLabel:       plain,
			HUDValue:       bold,
			Combo:          bold,
			HeartFull:      bold,
			HeartEmpty:     plain,
			ActiveBox:      lipgloss.NewStyle().Border(lipgloss.DoubleBorder()).Bold(true).Padding(0, 1),
			PastBox:        lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 1),
			FutureBox:      lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 1),
			HighlightBadge: bold,
			Cursor:         bold,
			ChoiceBox:      lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1),
			ChoiceKey:      bold,
			Peptide:        plain,
			PeptideStart:   bold,
			PeptideStop:    bold,
			FeedbackOK:     bold,
			FeedbackErr:    bold,
			FeedbackInfo:   plain,
			TimerHigh:      bold,
			TimerMid:       bold,
			TimerLow:       bold,
			TimerTrack:     plain,
			MenuSelected:   bold.Reverse(true).Padding(0, 1),
			MenuItem:       plain.Padding(0, 1),
			Footer:         plain,
			Dim:            plain,
			BaseA:          bold,
			BaseT:          bold,
			BaseU:          bold,
			BaseC:          bold,
			BaseG:          bold,
		}
	}

	return Theme{
		NoColor: false,
		Frame: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 1),
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86")),
		Subtitle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")),
		HUDLabel: lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")),
		HUDValue: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("255")),
		Combo: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("220")),
		HeartFull: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("203")),
		HeartEmpty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("239")),
		ActiveBox: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color("220")).
			Bold(true).
			Padding(0, 1),
		PastBox: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			Foreground(lipgloss.Color("245")).
			Padding(0, 1),
		FutureBox: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1),
		HighlightBadge: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("118")),
		Cursor: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("220")),
		ChoiceBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("75")).
			Padding(0, 1),
		ChoiceKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("220")),
		Peptide: lipgloss.NewStyle().
			Foreground(lipgloss.Color("159")),
		PeptideStart: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("118")),
		PeptideStop: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("203")),
		FeedbackOK: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("118")),
		FeedbackErr: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("203")),
		FeedbackInfo: lipgloss.NewStyle().
			Foreground(lipgloss.Color("81")),
		TimerHigh: lipgloss.NewStyle().
			Foreground(lipgloss.Color("118")),
		TimerMid: lipgloss.NewStyle().
			Foreground(lipgloss.Color("220")),
		TimerLow: lipgloss.NewStyle().
			Foreground(lipgloss.Color("203")),
		TimerTrack: lipgloss.NewStyle().
			Foreground(lipgloss.Color("238")),
		MenuSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("16")).
			Background(lipgloss.Color("86")).
			Padding(0, 1),
		MenuItem: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Padding(0, 1),
		Footer: lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")),
		Dim: lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")),

		BaseA: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("82")),  // Green
		BaseT: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214")), // Orange
		BaseU: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("51")),  // Cyan
		BaseC: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75")),  // Blue
		BaseG: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")), // Magenta
	}
}

// RenderBase returns a color-coded single nucleotide character.
func (t Theme) RenderBase(b byte) string {
	switch b {
	case 'A':
		return t.BaseA.Render("A")
	case 'T':
		return t.BaseT.Render("T")
	case 'U':
		return t.BaseU.Render("U")
	case 'C':
		return t.BaseC.Render("C")
	case 'G':
		return t.BaseG.Render("G")
	case 0, '_':
		return t.Dim.Render("_")
	default:
		return string(b)
	}
}
