package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/pennxiv/multica/server/cmd/multica-tui/api"
)

// ── Main View (single-page) ──────────────────────────────────

func (m Model) View() string {
	if m.loading && m.agents == nil {
		return m.viewLoading()
	}

	var b strings.Builder

	// ── Title bar ──
	title := TitleStyle.Render("✦ Multica Dashboard")
	ts := DimStyle.Render(fmt.Sprintf("  last: %s", m.lastUpdated.Format("15:04:05")))
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, title, ts))
	b.WriteString("\n")

	// Divider
	b.WriteString(dividerLine())
	b.WriteString("\n")

	// Error banner
	if m.err != nil {
		b.WriteString(lipgloss.NewStyle().
			Foreground(clrRed).
			Bold(true).
			Render("⚠ " + m.err.Error() + "\n"))
		b.WriteString(dividerLine())
		b.WriteString("\n")
	}

	// ── Agents ──
	b.WriteString(m.viewAgentOverview())
	b.WriteString("\n")
	b.WriteString(dividerLine())
	b.WriteString("\n")

	// ── Issues ──
	b.WriteString(m.viewIssueQueue())

	// ── Help ──
	b.WriteString("\n")
	b.WriteString(HelpStyle.Render(m.help.View(m.keys)))

	return AppStyle.Render(b.String())
}

func dividerLine() string {
	return DividerStyle.Render(strings.Repeat("─", 100))
}

func (m Model) viewLoading() string {
	return AppStyle.Render(
		lipgloss.JoinVertical(lipgloss.Center,
			"",
			"",
			m.spinner.View()+" Loading...",
		),
	)
}

// ── Table cell helpers (CJK/emoji aware) ─────────────────────

var (
	styleIcon  = lipgloss.NewStyle().Foreground(clrFg).Width(4)
	styleName  = lipgloss.NewStyle().Foreground(clrBlue).Width(16)
	styleStat  = lipgloss.NewStyle().Width(11)
	styleRun   = lipgloss.NewStyle().Width(7)
	styleModel = lipgloss.NewStyle().Foreground(clrMauve).Width(34)
	styleTasks = lipgloss.NewStyle().Width(8)

	styleID     = lipgloss.NewStyle().Foreground(clrYellow).Width(9)
	styleTitle  = lipgloss.NewStyle().Width(48)
	styleStatus = lipgloss.NewStyle().Width(14)
	stylePri    = lipgloss.NewStyle().Width(9)
	styleAssign = lipgloss.NewStyle().Foreground(clrGreen).Width(12)
)

func tableRow(cells ...string) string {
	return "  " + strings.Join(cells, " ")
}

func headerCell(text string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(clrSub).Render(text)
}

// ── Agent Overview ───────────────────────────────────────────

func (m Model) viewAgentOverview() string {
	if len(m.agents) == 0 {
		return DimStyle.Render("  No agents found.")
	}

	runtimeMap := make(map[string]string)
	for _, r := range m.runtimes {
		runtimeMap[r.ID] = r.Status
	}

	var lines []string
	lines = append(lines, SectionStyle.Render(fmt.Sprintf("🧑‍💻 Agents  (%d)", len(m.agents))))

	// Header row
	hdr := []string{
		headerCell("Icon"),
		headerCell("Name"),
		headerCell("Status"),
		headerCell("Run"),
		headerCell("Model"),
		headerCell("Tasks"),
	}
	lines = append(lines, tableRow(hdr...))
	lines = append(lines, "")

	for _, a := range m.agents {
		icon := styleIcon.Render(agentIcon(a.Name))
		name := styleName.Render(a.Name)
		stat := styleStat.Render(agentStatusStyle(a.Status))
		run := styleRun.Render(runtimeStatusStyle(runtimeMap[a.RuntimeID]))

		md := a.Model
		if len([]rune(md)) > 34 {
			md = string([]rune(md)[:32]) + ".."
		}
		model := styleModel.Render(md)

		taskCount := ""
		if tasks, ok := m.agentTasks[a.ID]; ok && len(tasks) > 0 {
			running := 0
			for _, t := range tasks {
				if t.Status == "in_progress" || t.Status == "running" {
					running++
				}
			}
			if running > 0 {
				taskCount = lipgloss.NewStyle().Foreground(clrYellow).Render(fmt.Sprintf("🏃%d", running))
			} else {
				taskCount = DimStyle.Render(fmt.Sprintf("%d tasks", len(tasks)))
			}
		}
		tasksCell := styleTasks.Render(taskCount)

		row := tableRow(icon, name, stat, run, model, tasksCell)
		lines = append(lines, "  "+RowStyle.Render(row))
	}

	// Runtime summary
	lines = append(lines, "")
	lines = append(lines, SectionStyle.Render(fmt.Sprintf("⚡ Runtimes  (%d)", len(m.runtimes))))
	for _, r := range m.runtimes {
		rs := runtimeStatusStyle(r.Status)
		lines = append(lines, fmt.Sprintf("    %s  %s", rs, r.Name))
	}

	return strings.Join(lines, "\n")
}

// ── Issue Queue ──────────────────────────────────────────────

func (m Model) viewIssueQueue() string {
	// Filter: only active issues
	var active []api.Issue
	for _, issue := range m.issues {
		s := issue.Status
		if s == "todo" || s == "in_progress" || s == "backlog" || s == "queued" || s == "assigned" {
			active = append(active, issue)
		}
	}

	// Sort: in_progress first
	sorted := make([]api.Issue, len(active))
	copy(sorted, active)
	sort.SliceStable(sorted, func(i, j int) bool {
		return issuePriority(sorted[i].Status) < issuePriority(sorted[j].Status)
	})

	if len(sorted) == 0 {
		return DimStyle.Render("  No active issues. 🎉")
	}

	var lines []string
	lines = append(lines, SectionStyle.Render(fmt.Sprintf("📋 Issues  (%d)", len(sorted))))

	hdr := []string{
		" " + headerCell("ID"),
		headerCell("Title"),
		headerCell("Status"),
		headerCell("Priority"),
		headerCell("Assignee"),
	}
	lines = append(lines, tableRow(hdr...))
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
		idCell := styleID.Render(cursor + id)

		title := issue.Title
		if len([]rune(title)) > 45 {
			title = string([]rune(title)[:42]) + "..."
		}
		titleCell := styleTitle.Render(title)

		statusCell := styleStatus.Render(issueStatusStyle(issue.Status))
		priCell := stylePri.Render(priorityColor(issue.Priority))
		assignee := m.agentName(issue.AssigneeID)
		assignCell := styleAssign.Render(assignee)

		row := tableRow(idCell, titleCell, statusCell, priCell, assignCell)

		if i == m.cursor {
			lines = append(lines, "  "+SelectedRowStyle.Render(row))
		} else {
			lines = append(lines, "  "+row)
		}

		// Task detail on selected
		if i == m.cursor {
			for _, tasks := range m.agentTasks {
				for _, t := range tasks {
					if t.IssueID == issue.ID && (t.Status == "in_progress" || t.Status == "running" || t.Status == "queued") {
						detail := fmt.Sprintf("      %s %s [%s] attempt=%d",
							taskKindIcon(t.Kind), DimStyle.Render(t.ID[:12]),
							issueStatusStyle(t.Status), t.Attempt)
						if t.StartedAt != nil {
							start, _ := time.Parse(time.RFC3339, *t.StartedAt)
							detail += DimStyle.Render(fmt.Sprintf("  %s ago", time.Since(start).Round(time.Second)))
						}
						lines = append(lines, "  "+detail)
					}
				}
			}
		}
	}

	return strings.Join(lines, "\n")
}

// ── Helpers ──────────────────────────────────────────────────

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
