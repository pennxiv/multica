package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/pennxiv/multica/server/cmd/multica-tui/api"
)

// ── Messages ─────────────────────────────────────────────────

type tickMsg time.Time
type sysTickMsg time.Time

type sysStatsMsg struct {
	stats   systemStats
	jiffies cpuJiffies
}

// cpuJiffies holds raw /proc/stat CPU counters for delta computation
type cpuJiffies struct {
	user, nice, system, idle, iowait, irq, softirq, steal uint64
}

type systemStats struct {
	cpuPercent  float64
	memPercent  float64
	memUsedMB   uint64
	memTotalMB  uint64
	diskPercent float64
	loadAvg     [3]float64
}

type dataLoadedMsg struct {
	agents         []api.Agent
	issues         []api.Issue
	runtimes       []api.Runtime
	dashboard      []api.DashboardAgentRunTime
	agentTasks     map[string][]api.Task
	sysStats       systemStats
	newCpuJiffies  cpuJiffies
	err            error
}

type errMsg struct{ error }

// ── Model ────────────────────────────────────────────────────

type Model struct {
	client  *api.Client
	help    help.Model
	spinner spinner.Model
	termWidth int  // terminal width in chars

	loading  bool
	err      error
	cursor   int

	agents    []api.Agent
	issues    []api.Issue
	runtimes  []api.Runtime
	dashboard []api.DashboardAgentRunTime
	agentTasks map[string][]api.Task

	sysStats      systemStats
	prevCpuIdle   uint64
	prevCpuTotal  uint64

	showDetail   bool
	detailIssue  *api.Issue

	// Key bindings
	keys keyMap

	// last successful fetch time
	lastUpdated time.Time
}

type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Enter   key.Binding
	Escape  key.Binding
	Refresh key.Binding
	Quit    key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Quit, k.Refresh, k.Up, k.Down}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down},
		{k.Enter, k.Escape, k.Refresh},
		{k.Quit},
	}
}

func NewModel() *Model {
	token := os.Getenv("MULTICA_TOKEN")
	baseURL := os.Getenv("MULTICA_API_URL")
	wsID := os.Getenv("MULTICA_WORKSPACE_ID")
	if baseURL == "" {
		baseURL = "http://172.20.3.43:8080"
	}
	if wsID == "" {
		wsID = "25c422ca-babf-4b73-bd38-872007769138"
	}
	// Fallback: read from multica config
	if token == "" {
		if data, err := os.ReadFile(os.ExpandEnv("$HOME/.multica/config.json")); err == nil {
			var cfg struct {
				AuthToken   string `json:"token"`
				ServerURL   string `json:"server_url"`
				WorkspaceID string `json:"workspace_id"`
			}
			if json.Unmarshal(data, &cfg) == nil {
				if token == "" { token = cfg.AuthToken }
				if baseURL == "" { baseURL = cfg.ServerURL }
				if wsID == "" { wsID = cfg.WorkspaceID }
			}
		}
	}

	s := spinner.New()
	s.Style = lipgloss.NewStyle().Foreground(clrBrCyan).Bold(true)
	s.Spinner = spinner.Dot

	return &Model{
		client:    api.New(baseURL, token, wsID),
		help:      help.New(),
		spinner:   s,
		termWidth: 100,
		loading:   true,
		keys: keyMap{
			Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
			Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
			Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "detail")),
			Escape:  key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
			Refresh: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
			Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		},
	}
}

// ── Init ─────────────────────────────────────────────────────

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, fetchData(m.client), tick(), fetchSysStats(), sysTick())
}

// ── System Stats ─────────────────────────────────────────────

func readCpuJiffies() cpuJiffies {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuJiffies{}
	}
	var j cpuJiffies
	line := ""
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "cpu ") {
			line = l
			break
		}
	}
	if line == "" {
		return cpuJiffies{}
	}
	fmt.Sscanf(line, "cpu %d %d %d %d %d %d %d %d",
		&j.user, &j.nice, &j.system, &j.idle, &j.iowait, &j.irq, &j.softirq, &j.steal)
	return j
}

func readLoadAvg() [3]float64 {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return [3]float64{}
	}
	var la [3]float64
	fmt.Sscanf(string(data), "%f %f %f", &la[0], &la[1], &la[2])
	return la
}

func readMemStats() (pct float64, usedMB, totalMB uint64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0
	}
	var total, avail uint64
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "MemTotal:") {
			fmt.Sscanf(l, "MemTotal: %d kB", &total)
		} else if strings.HasPrefix(l, "MemAvailable:") {
			fmt.Sscanf(l, "MemAvailable: %d kB", &avail)
		}
	}
	if total == 0 {
		return 0, 0, 0
	}
	used := total - avail
	return float64(used) * 100.0 / float64(total), used / 1024, total / 1024
}

func readDiskPercent() float64 {
	var st syscall.Statfs_t
	err := syscall.Statfs("/", &st)
	if err != nil {
		return 0
	}
	total := st.Blocks * uint64(st.Bsize)
	free := st.Bfree * uint64(st.Bsize)
	if total == 0 {
		return 0
	}
	return float64(total-free) * 100.0 / float64(total)
}

func collectSystemStats() (systemStats, cpuJiffies) {
	memPct, memUsed, memTotal := readMemStats()
	return systemStats{
			cpuPercent:  0, // computed from delta in Update
			memPercent:  memPct,
			memUsedMB:   memUsed,
			memTotalMB:  memTotal,
			diskPercent: readDiskPercent(),
			loadAvg:     readLoadAvg(),
		},
		readCpuJiffies()
}

// ── Fetch ────────────────────────────────────────────────────

func fetchData(c *api.Client) tea.Cmd {
	return func() tea.Msg {
		agents, err := c.ListAgents()
		if err != nil {
			return errMsg{err}
		}
		issues, err := c.ListIssues()
		if err != nil {
			return errMsg{err}
		}
		runtimes, err := c.ListAgentRuntimes()
		if err != nil {
			return errMsg{err}
		}
		dash, err := c.GetDashboardAgentRunTime()
		if err != nil {
			// non-fatal
		}

		// Fetch tasks for busy agents
		agentTasks := make(map[string][]api.Task)
		for _, a := range agents {
			if a.Status == "busy" || a.Status == "working" {
				tasks, err := c.GetAgentTasks(a.ID)
				if err == nil && len(tasks) > 0 {
					agentTasks[a.ID] = tasks
				}
			}
		}

		ss, cj := collectSystemStats()
		return dataLoadedMsg{
			agents:        agents,
			issues:        issues,
			runtimes:      runtimes,
			dashboard:     dash,
			agentTasks:    agentTasks,
			sysStats:      ss,
			newCpuJiffies: cj,
		}
	}
}

func tick() tea.Cmd {
	return tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func sysTick() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return sysTickMsg(t)
	})
}

func fetchSysStats() tea.Cmd {
	return func() tea.Msg {
		ss, cj := collectSystemStats()
		return sysStatsMsg{stats: ss, jiffies: cj}
	}
}

func computeCpuDelta(prevIdle, prevTotal uint64, cur cpuJiffies) float64 {
	if prevTotal == 0 {
		return 0
	}
	curTotal := cur.user + cur.nice + cur.system + cur.idle + cur.iowait + cur.irq + cur.softirq + cur.steal
	if curTotal <= prevTotal {
		return 0
	}
	totalDelta := curTotal - prevTotal
	idleDelta := cur.idle - prevIdle
	return float64(totalDelta-idleDelta) * 100.0 / float64(totalDelta)
}

// ── Update ───────────────────────────────────────────────────

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.help.Width = msg.Width
		AppStyle = AppStyle.Width(msg.Width - 4)
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Refresh):
			m.loading = true
			m.err = nil
			return m, tea.Batch(fetchData(m.client), m.spinner.Tick)
		case key.Matches(msg, m.keys.Escape):
			if m.showDetail {
				m.showDetail = false
				m.detailIssue = nil
			}
		case key.Matches(msg, m.keys.Up):
			if m.showDetail {
				break
			}
			m.cursor--
			m.clampCursor()
		case key.Matches(msg, m.keys.Down):
			if m.showDetail {
				break
			}
			m.cursor++
			m.clampCursor()
		case key.Matches(msg, m.keys.Enter):
			if m.showDetail {
				m.showDetail = false
				m.detailIssue = nil
			} else {
				issues := m.activeIssues()
				if len(issues) > m.cursor && m.cursor >= 0 {
					m.detailIssue = &issues[m.cursor]
					m.showDetail = true
				}
			}
		}

	case errMsg:
		m.loading = false
		m.err = msg.error
		return m, tick()

	case dataLoadedMsg:
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			m.agents = msg.agents
			m.issues = msg.issues
			m.runtimes = msg.runtimes
			m.dashboard = msg.dashboard
			m.agentTasks = msg.agentTasks

			// CPU % from jiffies delta (piggyback on Multica fetch)
			s := msg.sysStats
			if m.prevCpuTotal > 0 {
				s.cpuPercent = computeCpuDelta(m.prevCpuIdle, m.prevCpuTotal, msg.newCpuJiffies)
			}
			m.prevCpuIdle = msg.newCpuJiffies.idle
			m.prevCpuTotal = msg.newCpuJiffies.user + msg.newCpuJiffies.nice + msg.newCpuJiffies.system +
				msg.newCpuJiffies.idle + msg.newCpuJiffies.iowait + msg.newCpuJiffies.irq +
				msg.newCpuJiffies.softirq + msg.newCpuJiffies.steal
			m.sysStats = s
			m.lastUpdated = time.Now()
		}
		return m, tick()

	case sysTickMsg:
		return m, fetchSysStats()

	case sysStatsMsg:
		s := msg.stats
		if m.prevCpuTotal > 0 {
			s.cpuPercent = computeCpuDelta(m.prevCpuIdle, m.prevCpuTotal, msg.jiffies)
		}
		m.prevCpuIdle = msg.jiffies.idle
		m.prevCpuTotal = msg.jiffies.user + msg.jiffies.nice + msg.jiffies.system +
			msg.jiffies.idle + msg.jiffies.iowait + msg.jiffies.irq +
			msg.jiffies.softirq + msg.jiffies.steal
		m.sysStats = s
		return m, nil

	case tickMsg:
		m.loading = true
		return m, fetchData(m.client)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) clampCursor() {
	limit := max(0, len(m.activeIssues())-1)
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor > limit {
		m.cursor = limit
	}
}

// activeIssues returns sorted list of non-done/cancelled issues
func (m Model) activeIssues() []api.Issue {
	var active []api.Issue
	for _, issue := range m.issues {
		s := issue.Status
		if s == "todo" || s == "in_progress" || s == "backlog" || s == "queued" || s == "assigned" {
			active = append(active, issue)
		}
	}
	sorted := make([]api.Issue, len(active))
	copy(sorted, active)
	sort.SliceStable(sorted, func(i, j int) bool {
		return issuePriority(sorted[i].Status) < issuePriority(sorted[j].Status)
	})
	return sorted
}

// ── Rendering helpers ────────────────────────────────────────

func agentIcon(name string) string {
	switch name {
	case "Rana":     return "🐸"
	case "Tom":      return "🐱"
	case "crayon":   return "🖍"
	case "Mr. Chicken": return "🐔"
	default: return "🤖"
	}
}

func priorityColor(p string) string {
	switch p {
	case "urgent", "critical":  return lipgloss.NewStyle().Foreground(clrBrRed).Render("⬆ " + p)
	case "high":               return lipgloss.NewStyle().Foreground(clrYellow).Render("↑ " + p)
	case "medium":             return lipgloss.NewStyle().Foreground(clrBrYellow).Render("→ " + p)
	case "low":                return lipgloss.NewStyle().Foreground(clrGray).Render("↓ " + p)
	default:                   return lipgloss.NewStyle().Foreground(clrGray).Render(p)
	}
}

func shortModel(s string) string {
	if len(s) > 36 {
		return s[:34] + ".."
	}
	return s
}

func taskKindIcon(kind string) string {
	switch kind {
	case "code", "implement": return "💻"
	case "review":            return "👀"
	case "debug", "fix":      return "🔧"
	case "research":          return "🔍"
	case "test":              return "🧪"
	default:                  return "⚡"
	}
}
