package main

import "github.com/charmbracelet/lipgloss"

// ── ANSI 16-color palette (works on ALL terminals) ───────────
// Numbers 0-15: standard ANSI colors, no hex codes needed.

var (
	clrBlack   = lipgloss.Color("0")
	clrRed     = lipgloss.Color("1")
	clrGreen   = lipgloss.Color("2")
	clrYellow  = lipgloss.Color("3")
	clrBlue    = lipgloss.Color("4")
	clrMagenta = lipgloss.Color("5")
	clrCyan    = lipgloss.Color("6")
	clrWhite   = lipgloss.Color("7")
	clrGray    = lipgloss.Color("8")     // bright black
	clrBrRed   = lipgloss.Color("9")     // bright red
	clrBrGreen = lipgloss.Color("10")    // bright green
	clrBrYellow= lipgloss.Color("11")    // bright yellow
	clrBrBlue  = lipgloss.Color("12")    // bright blue
	clrBrMag   = lipgloss.Color("13")    // bright magenta
	clrBrCyan  = lipgloss.Color("14")    // bright cyan
	clrBrWhite = lipgloss.Color("15")    // bright white
)

// ── Styles ───────────────────────────────────────────────────

var (
	AppStyle = lipgloss.NewStyle().Padding(1, 2).Background(clrBlack)

	TitleStyle = lipgloss.NewStyle().
			Foreground(clrBrCyan).
			Bold(true).
			Padding(0, 1)

	SectionStyle = lipgloss.NewStyle().
			Foreground(clrBrWhite).
			Bold(true).
			MarginTop(1).
			Padding(0, 1)

	DividerStyle = lipgloss.NewStyle().
			Foreground(clrGray).
			Padding(0, 1)

	// ── Status labels ──

	StatusOnline   = lipgloss.NewStyle().Foreground(clrBrGreen).SetString("● ON")
	StatusOffline  = lipgloss.NewStyle().Foreground(clrBrRed).SetString("○ OFF")
	StatusIdle     = lipgloss.NewStyle().Foreground(clrGreen).SetString("● idle")
	StatusBusy     = lipgloss.NewStyle().Foreground(clrBrYellow).SetString("● busy")
	StatusPaused   = lipgloss.NewStyle().Foreground(clrGray).SetString("◐ paused")
	StatusQueued   = lipgloss.NewStyle().Foreground(clrYellow).SetString("◉ queued")

	StatusTodo       = lipgloss.NewStyle().Foreground(clrGray).SetString("○ todo")
	StatusInProg     = lipgloss.NewStyle().Foreground(clrBrYellow).SetString("● in_progress")
	StatusDone       = lipgloss.NewStyle().Foreground(clrBrGreen).SetString("✓ done")
	StatusCancelled  = lipgloss.NewStyle().Foreground(clrBrRed).SetString("✗ cancelled")

	RowStyle         = lipgloss.NewStyle().Foreground(clrBrWhite)
	SelectedRowStyle = lipgloss.NewStyle().Foreground(clrBrYellow).Bold(true)
	DimStyle         = lipgloss.NewStyle().Foreground(clrGray)
	HelpStyle        = lipgloss.NewStyle().Foreground(clrGray).PaddingTop(1)

	// ── Table cells ──

	CellIcon   = lipgloss.NewStyle().Foreground(clrWhite).Width(4)
	CellName   = lipgloss.NewStyle().Foreground(clrBrCyan).Width(16)
	CellStat   = lipgloss.NewStyle().Width(11)
	CellRun    = lipgloss.NewStyle().Width(7)
	CellModel  = lipgloss.NewStyle().Foreground(clrBrMag).Width(34)
	CellTasks  = lipgloss.NewStyle().Width(8)

	CellID     = lipgloss.NewStyle().Foreground(clrBrYellow).Width(9)
	CellTitle  = lipgloss.NewStyle().Width(48)
	CellStatus = lipgloss.NewStyle().Width(14)
	CellPri    = lipgloss.NewStyle().Width(9)
	CellAssign = lipgloss.NewStyle().Foreground(clrBrGreen).Width(12)

	ColHeader  = lipgloss.NewStyle().Bold(true).Foreground(clrGray)
)

func colHeader(text string, width int) string {
	return ColHeader.Width(width).Render(text)
}

func agentStatusStyle(status string) string {
	switch status {
	case "idle":
		return StatusIdle.String()
	case "busy", "working":
		return StatusBusy.String()
	case "paused":
		return StatusPaused.String()
	default:
		return lipgloss.NewStyle().Foreground(clrGray).SetString(status).String()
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
