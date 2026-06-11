package main

import (
	"fmt"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/pennxiv/multica/server/cmd/multica-tui/api"
)

var ansiRx = regexp.MustCompile(`\033\[[\d;]+m`)

// stripANSI removes ANSI escape sequences for accurate width calculation
func stripANSI(s string) string { return ansiRx.ReplaceAllString(s, "") }

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		// Variation selectors and combining marks are zero-width
		if r >= 0xFE00 && r <= 0xFE0F { continue }
		if r >= 0x0300 && r <= 0x036F { continue }
		if unicode.Is(unicode.Mn, r) { continue }
		if r > 0x2FFF {
			w += 2
		} else {
			w++
		}
	}
	return w
}

// col pads text to fixed visual width, ignoring ANSI escape codes
func col(text string, width int) string {
	plain := stripANSI(text)
	w := displayWidth(plain)
	if w >= width {
		return text
	}
	return text + strings.Repeat(" ", width-w)
}

// ── Main View ────────────────────────────────────────────────

func (m Model) View() string {
	if m.loading && m.agents == nil {
		return m.viewLoading()
	}

	termW := m.termWidth
	if termW < 80 {
		termW = 100
	}

	var b strings.Builder

	// ASCII art title "MULTICA" in cyan
	multicaArt := `  __  __ _    _ _   _______ _____ _____          
 |  \/  | |  | | | |__   __|_   _/ ____|   /\    
 | \  / | |  | | |    | |    | || |       /  \   
 | |\/| | |  | | |    | |    | || |      / /\ \  
 | |  | | |__| | |____| |   _| || |____ / ____ \ 
 |_|  |_|\____/|______|_|  |_____\_____/_/    \_\
                                                   `
	b.WriteString(TitleStyle.Render(multicaArt))
	ts := DimStyle.Render(fmt.Sprintf("  last: %s • goroutines: %d", m.lastUpdated.Format("15:04:05"), runtime.NumGoroutine()))
	b.WriteString(ts)
	b.WriteString("\n")
	b.WriteString(dividerLine(termW))
	b.WriteString("\n")

	if m.err != nil {
		b.WriteString(lipgloss.NewStyle().Foreground(clrBrRed).Bold(true).Render("⚠ " + m.err.Error() + "\n"))
		b.WriteString(dividerLine(termW))
		b.WriteString("\n")
	}

	if m.showDetail && m.detailIssue != nil {
		b.WriteString(m.viewIssueDetail(*m.detailIssue, termW))
	} else {
		b.WriteString(m.viewAgentOverview(termW))
		b.WriteString("\n")
		b.WriteString(dividerLine(termW))
		b.WriteString("\n")
		b.WriteString(m.viewIssueQueue(termW))
		b.WriteString("\n")
		b.WriteString(dividerLine(termW))
		b.WriteString("\n")
		b.WriteString(m.viewSystemStats(termW))
	}
	b.WriteString("\n")
	b.WriteString(HelpStyle.Render(m.help.View(m.keys)))

	return AppStyle.Render(b.String())
}

func dividerLine(w int) string {
	return DividerStyle.Render(strings.Repeat("─", max(w-4, 80)))
}

func (m Model) viewLoading() string {
	return AppStyle.Render(lipgloss.JoinVertical(lipgloss.Center, "", "", m.spinner.View()+" Loading..."))
}

// ── Agent Overview ───────────────────────────────────────────

func (m Model) viewAgentOverview(termW int) string {
	if len(m.agents) == 0 {
		return DimStyle.Render("  No agents found.")
	}

	runtimeMap := make(map[string]string)
	for _, r := range m.runtimes {
		runtimeMap[r.ID] = r.Status
	}

	// Responsive column widths
	nameW := 16
	modelW := 34
	extra := termW - 86 // remaining space after fixed columns + spaces
	if extra > 0 {
		nameExtra := extra * 3 / 10
		modelExtra := extra * 7 / 10
		nameW += nameExtra
		modelW += modelExtra
		if nameW > 30 {
			nameW = 30
			modelW = termW - 86 + (nameExtra - (nameW - 16)) // pass freed space to model
		}
		if modelW > 60 {
			modelW = 60
		}
	}

	var lines []string
	lines = append(lines, SectionStyle.Render(fmt.Sprintf("🧑‍💻 Agents  (%d)", len(m.agents))))

	hdr := fmt.Sprintf("  %s %s %s %s %s %s",
		col("Icon", 4), col("Name", nameW), col("Status", 10), col("Run", 7), col("Model", modelW), "Tasks")
	lines = append(lines, hdr)
	lines = append(lines, "")

	for _, a := range m.agents {
		icon := col(agentIcon(a.Name), 4)
		// Truncate name if too long for the column
		n := a.Name
		if len([]rune(n)) > nameW-2 {
			n = string([]rune(n)[:nameW-5]) + "..."
		}
		name := col(n, nameW)
		stat := col(agentStatusStyle(a.Status), 10)
		run := col(runtimeStatusStyle(runtimeMap[a.RuntimeID]), 7)

		md := a.Model
		if len([]rune(md)) > modelW {
			md = string([]rune(md)[:modelW-2]) + ".."
		}
		model := col(md, modelW)

		taskCount := ""
		if tasks, ok := m.agentTasks[a.ID]; ok && len(tasks) > 0 {
			running := 0
			for _, t := range tasks {
				if t.Status == "in_progress" || t.Status == "running" {
					running++
				}
			}
			if running > 0 {
				taskCount = lipgloss.NewStyle().Foreground(clrBrYellow).Bold(true).Render(fmt.Sprintf("🏃%d", running))
			} else {
				taskCount = DimStyle.Render(fmt.Sprintf("%d tasks", len(tasks)))
			}
		}

		lines = append(lines, fmt.Sprintf("  %s %s %s %s %s %s", icon, name, stat, run, model, taskCount))
	}

	lines = append(lines, "")
	lines = append(lines, SectionStyle.Render(fmt.Sprintf("⚡ Runtimes  (%d)", len(m.runtimes))))
	for _, r := range m.runtimes {
		lines = append(lines, fmt.Sprintf("    %s  %s", runtimeStatusStyle(r.Status), r.Name))
	}

	return strings.Join(lines, "\n")
}

// ── Issue Queue ──────────────────────────────────────────────

func (m Model) viewIssueQueue(termW int) string {
	sorted := m.activeIssues()
	if len(sorted) == 0 {
		return DimStyle.Render("  No active issues. 🎉")
	}

	// Responsive title width
	titleW := 48
	extra := termW - 92
	if extra > 0 {
		titleW += extra
		if titleW > 80 {
			titleW = 80
		}
	}

	var lines []string
	lines = append(lines, SectionStyle.Render(fmt.Sprintf("📋 Issues  (%d)", len(sorted))))

	hdr := fmt.Sprintf("  %s %s %s %s %s",
		col("  ID", 9), col("Title", titleW), col("Status", 14), col("Priority", 9), col("Assignee", 12))
	lines = append(lines, hdr)
	lines = append(lines, "")

	for i, issue := range sorted {
		cursor := " "
		if i == m.cursor {
			cursor = "▸"
		}
		id := issue.Identifier
		if id == "" {
			id = fmt.Sprintf("#%d", issue.Number)
		}

		row := fmt.Sprintf("  %s %s %s %s %s",
			col(cursor+id, 9),
			col(truncate(issue.Title, titleW-3), titleW),
			col(issueStatusStyle(issue.Status), 14),
			col(priorityColor(issue.Priority), 9),
			col(m.agentName(issue.AssigneeID), 12))

		if i == m.cursor {
			lines = append(lines, SelectedRowStyle.Render(row))
		} else {
			lines = append(lines, row)
		}

		if i == m.cursor {
			for _, tasks := range m.agentTasks {
				for _, t := range tasks {
					if t.IssueID == issue.ID && (t.Status == "in_progress" || t.Status == "running" || t.Status == "queued") {
						d := fmt.Sprintf("      %s %s [%s] attempt=%d",
							taskKindIcon(t.Kind), DimStyle.Render(t.ID[:12]),
							issueStatusStyle(t.Status), t.Attempt)
						if t.StartedAt != nil {
							start, _ := time.Parse(time.RFC3339, *t.StartedAt)
							d += DimStyle.Render(fmt.Sprintf("  %s ago", time.Since(start).Round(time.Second)))
						}
						lines = append(lines, "  "+d)
					}
				}
			}
		}
	}

	return strings.Join(lines, "\n")
}

func truncate(s string, max int) string {
	if len([]rune(s)) > max {
		return string([]rune(s)[:max-3]) + "..."
	}
	return s
}

// ── System Stats ──────────────────────────────────────────────

func (m Model) viewSystemStats(termW int) string {
	s := m.sysStats

	barW := termW - 40
	if barW < 20 {
		barW = 20
	}
	if barW > 100 {
		barW = 100
	}

	var lines []string
	lines = append(lines, SectionStyle.Render(fmt.Sprintf("💻 System  (n100)")))

	// CPU bar
	cpuBar := progressBar(s.cpuPercent, barW)
	cpuLabel := fmt.Sprintf("CPU %s %5.1f%%", cpuBar, s.cpuPercent)
	lines = append(lines, "  "+cpuLabel)

	// MEM bar
	memBar := progressBar(s.memPercent, barW)
	memLabel := fmt.Sprintf("MEM %s %5.1f%%  (%dM/%dM)", memBar, s.memPercent, s.memUsedMB, s.memTotalMB)
	lines = append(lines, "  "+memLabel)

	// DSK bar
	diskBar := progressBar(s.diskPercent, barW)
	diskLabel := fmt.Sprintf("DSK %s %5.1f%%", diskBar, s.diskPercent)
	lines = append(lines, "  "+diskLabel)

	// Load average
	loadClr := clrGray
	if s.loadAvg[0] > 2.0 {
		loadClr = clrBrYellow
	}
	if s.loadAvg[0] > 4.0 {
		loadClr = clrBrRed
	}
	loadStr := lipgloss.NewStyle().Foreground(loadClr).Render(
		fmt.Sprintf("LOAD  %.2f  %.2f  %.2f", s.loadAvg[0], s.loadAvg[1], s.loadAvg[2]))
	lines = append(lines, "  "+loadStr)

	return strings.Join(lines, "\n")
}

func progressBar(pct float64, width int) string {
	filled := int(pct * float64(width) / 100.0)
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	var fillClr lipgloss.Color
	switch {
	case pct < 50:
		fillClr = clrBrGreen
	case pct < 80:
		fillClr = clrBrYellow
	default:
		fillClr = clrBrRed
	}

	fillStr := strings.Repeat("█", filled)
	emptyStr := strings.Repeat("░", width-filled)
	return lipgloss.NewStyle().Foreground(fillClr).Render(fillStr) +
		lipgloss.NewStyle().Foreground(clrGray).Render(emptyStr)
}

// ── Issue Detail ──────────────────────────────────────────────

func (m Model) tasksForIssue(issueID string) []api.Task {
	var result []api.Task
	for _, tasks := range m.agentTasks {
		for _, t := range tasks {
			if t.IssueID == issueID {
				result = append(result, t)
			}
		}
	}
	return result
}

func (m Model) viewIssueDetail(issue api.Issue, termW int) string {
	if termW < 60 {
		termW = 60
	}

	var b strings.Builder

	// Header: back button + issue identifier
	back := lipgloss.NewStyle().Foreground(clrGray).Render("← esc back")
	title := SectionStyle.Render(fmt.Sprintf("📋 %s", issue.Identifier))
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Left, back, "  ", title))
	b.WriteString("\n")
	b.WriteString(dividerLine(termW))
	b.WriteString("\n\n")

	// Issue title (big, bold, cyan)
	b.WriteString(lipgloss.NewStyle().Foreground(clrBrCyan).Bold(true).Render(issue.Title))
	b.WriteString("\n\n")

	// Metadata: Status | Priority | Assignee
	meta := fmt.Sprintf("  %s  %s  %s",
		col("Status: "+issueStatusStyle(issue.Status), 22),
		col("Priority: "+priorityColor(issue.Priority), 22),
		col("Assignee: "+m.agentName(issue.AssigneeID), 22))
	b.WriteString(DimStyle.Render(meta))
	b.WriteString("\n\n")
	b.WriteString(dividerLine(termW))
	b.WriteString("\n\n")

	// Tasks
	tasks := m.tasksForIssue(issue.ID)
	if len(tasks) == 0 {
		b.WriteString(DimStyle.Render("  No tasks for this issue.\n"))
	} else {
		taskHdr := lipgloss.NewStyle().Foreground(clrBrWhite).Bold(true).Render(fmt.Sprintf("📦 Tasks  (%d)", len(tasks)))
		b.WriteString(taskHdr)
		b.WriteString("\n")
		for _, t := range tasks {
			icon := taskKindIcon(t.Kind)
			tID := DimStyle.Render(t.ID[:12])
			tStat := issueStatusStyle(t.Status)
			attempt := ""
			if t.Attempt > 1 {
				attempt = DimStyle.Render(fmt.Sprintf(" attempt=%d", t.Attempt))
			}
			since := ""
			if t.StartedAt != nil {
				start, err := time.Parse(time.RFC3339, *t.StartedAt)
				if err == nil {
					since = DimStyle.Render(fmt.Sprintf("  %s ago", time.Since(start).Round(time.Second)))
				}
			}
			agentName := ""
			if t.AgentID != "" {
				agentName = " → " + m.agentName(t.AgentID)
			}
			b.WriteString(fmt.Sprintf("    %s %s [%s]%s%s%s\n", icon, tID, tStat, attempt, since, agentName))
		}
	}

	return AppStyle.Render(b.String())
}

func (m Model) agentName(assigneeID string) string {
	for _, a := range m.agents {
		if a.ID == assigneeID {
			return a.Name
		}
	}
	if len(assigneeID) > 8 {
		return assigneeID[:8]
	}
	return assigneeID
}

func issuePriority(status string) int {
	switch status {
	case "in_progress":
		return 0
	case "todo", "backlog":
		return 1
	case "done":
		return 3
	case "cancelled", "canceled":
		return 4
	default:
		return 2
	}
}
