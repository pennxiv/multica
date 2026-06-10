package main

import "github.com/charmbracelet/lipgloss"

// ── Warm, high-contrast palette (Tokyo Night inspired) ───────

var (
	clrBg       = lipgloss.Color("#1e1e2e") // dark base
	clrBgLight  = lipgloss.Color("#2a2a3c") // selected row bg
	clrSurface  = lipgloss.Color("#252536") // subtle surface
	clrFg       = lipgloss.Color("#cdd6f4") // main text
	clrSub      = lipgloss.Color("#7f8499") // dim/muted
	clrBlue     = lipgloss.Color("#89b4fa") // titles, highlights
	clrGreen    = lipgloss.Color("#a6e3a1") // online, done
	clrYellow   = lipgloss.Color("#f9e2af") // busy, in_progress
	clrCyan     = lipgloss.Color("#94e2d5") // runtime online
	clrRed      = lipgloss.Color("#f38ba8") // offline, cancelled
	clrPeach    = lipgloss.Color("#fab387") // queued, warning
	clrMauve    = lipgloss.Color("#cba6f7") // accent
	clrBorder   = lipgloss.Color("#363850") // subtle border
	clrWhite    = lipgloss.Color("#ffffff")
)

// ── Styles ───────────────────────────────────────────────────

var (
	AppStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Background(clrBg)

	TitleStyle = lipgloss.NewStyle().
			Foreground(clrBlue).
			Bold(true).
			Padding(0, 1)

	SectionStyle = lipgloss.NewStyle().
			Foreground(clrFg).
			Bold(true).
			MarginTop(1).
			Padding(0, 1)

	// Section divider line
	DividerStyle = lipgloss.NewStyle().
			Foreground(clrBorder).
			Padding(0, 1)

	// ── Status labels ──

	StatusOnline   = lipgloss.NewStyle().Foreground(clrGreen).SetString("● ON")
	StatusOffline  = lipgloss.NewStyle().Foreground(clrRed).SetString("○ OFF")
	StatusIdle     = lipgloss.NewStyle().Foreground(clrGreen).SetString("● idle")
	StatusBusy     = lipgloss.NewStyle().Foreground(clrYellow).SetString("● busy")
	StatusPaused   = lipgloss.NewStyle().Foreground(clrSub).SetString("◐ paused")
	StatusQueued   = lipgloss.NewStyle().Foreground(clrPeach).SetString("◉ queued")

	StatusTodo       = lipgloss.NewStyle().Foreground(clrSub).SetString("○ todo")
	StatusInProg     = lipgloss.NewStyle().Foreground(clrYellow).SetString("● in_progress")
	StatusDone       = lipgloss.NewStyle().Foreground(clrGreen).SetString("✓ done")
	StatusCancelled  = lipgloss.NewStyle().Foreground(clrRed).SetString("✗ cancelled")

	// ── Rows ──

	RowStyle = lipgloss.NewStyle().
			Foreground(clrFg)

	SelectedRowStyle = lipgloss.NewStyle().
				Foreground(clrBlue).
				Background(clrBgLight)

	DimStyle = lipgloss.NewStyle().
			Foreground(clrSub)

	HelpStyle = lipgloss.NewStyle().
			Foreground(clrSub).
			PaddingTop(1)
)

// ── Table cell helpers (handle CJK/emoji widths) ─────────────

func cell(text string, width int, style lipgloss.Style) string {
	return style.Width(width).Render(text)
}

func cellCol(text string, width int) string {
	return lipgloss.NewStyle().Foreground(clrSub).Width(width).Render(text)
}

// ── Status helpers ───────────────────────────────────────────

func agentStatusStyle(status string) string {
	switch status {
	case "idle":
		return StatusIdle.String()
	case "busy", "working":
		return StatusBusy.String()
	case "paused":
		return StatusPaused.String()
	default:
		return lipgloss.NewStyle().Foreground(clrSub).SetString(status).String()
	}
}

func issueStatusStyle(status string) string {
	switch status {
	case "todo", "backlog":
		return StatusTodo.String()
	case "in_progress":
		return StatusInProg.String()
	case "done":
		return StatusDone.String()
	case "cancelled", "canceled":
		return StatusCancelled.String()
	default:
		return DimStyle.Render(status)
	}
}

func runtimeStatusStyle(status string) string {
	if status == "online" {
		return StatusOnline.String()
	}
	return StatusOffline.String()
}
