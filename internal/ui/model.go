// Package ui is the terminal interface of CatNet, built with Bubble Tea.
package ui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/catnet-io/engine/pkg/results"
)

type screen int

const (
	screenForm screen = iota
	screenResults
	screenDetails
)

type tab int

const (
	tabHosts tab = iota
	tabServices
)

type prompt int

const (
	promptNone prompt = iota
	promptExport
	promptQuit
)

type scanStatus int

const (
	scanNone scanStatus = iota
	scanRunning
	scanStopping
	scanStopped
	scanFailed
	scanDone
)

// Options are the choices made on the command line.
type Options struct {
	Target string // starts the scan at once when not empty
	Ports  string // same syntax as the custom ports field
}

// Model is the state of the interface. The fields of the last scan stay valid after it ends.
type Model struct {
	// Dependencies, replaced in tests.
	scan      scanFunc
	now       func() time.Time
	exportDir string

	theme         theme
	width, height int
	screen        screen
	showHelp      bool
	form          form
	autoStart     bool

	run        *scanRun
	status     scanStatus
	scanTarget string
	scanIPs    []string
	scanPorts  []int
	started    time.Time
	ended      time.Time
	progress   float64
	scanErr    string
	saved      bool // every host of this scan is in an exported file

	hosts        []host // sorted by order
	order        sortOrder
	tab          tab
	selectedIP   string // empty selects the first row
	selectedPort int
	scroll       int // lines hidden at the top of the details
	filter       textinput.Model
	filtering    bool
	prompt       prompt

	notice      string
	noticeError bool
}

// New returns the interface, ready to run.
func New(opts Options) (Model, error) {
	filter := textinput.New()
	filter.Prompt = ""
	filter.Placeholder = "name, address, vendor, service, port:445 or ! for sensitive"
	m := Model{
		scan:      engineScan,
		now:       time.Now,
		exportDir: ".",
		form:      newForm(),
		filter:    filter,
		autoStart: opts.Target != "",
	}
	m.form.target.SetValue(opts.Target)
	m.form.focus(fieldTarget)
	m.setTheme(true)
	if opts.Ports != "" {
		if _, err := parsePorts(opts.Ports); err != nil {
			return m, err
		}
		m.form.choice = portsCustom
		m.form.custom.SetValue(opts.Ports)
	}
	if m.autoStart {
		if _, err := parseTargets(opts.Target); err != nil {
			return m, err
		}
	}
	return m, nil
}

type startMsg struct{}

// Init asks for the terminal background, to choose the colors, and starts the scan given on the
// command line.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor, textinput.Blink}
	if m.autoStart {
		cmds = append(cmds, func() tea.Msg { return startMsg{} })
	}
	return tea.Batch(cmds...)
}

func (m *Model) setTheme(dark bool) {
	m.theme = newTheme(dark)
	m.form.setTheme(m.theme)
	setInputTheme(&m.filter, m.theme)
}

// Update handles one event.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.BackgroundColorMsg:
		m.setTheme(msg.IsDark())
		return m, nil
	case startMsg:
		return m.submitForm()
	case hostMsg, progressMsg, warningMsg, doneMsg, tickMsg:
		return m.updateScan(msg)
	case exportedMsg:
		return m.exported(msg), nil
	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}
	return m.updateInputs(msg)
}

// updateInputs passes pasted text and cursor blinking to the field in use.
func (m Model) updateInputs(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch {
	case m.showHelp:
	case m.screen == screenForm:
		m.form, cmd = m.form.update(msg)
	case m.filtering:
		m.filter, cmd = m.filter.Update(msg)
	}
	return m, cmd
}

// Scan

func (m Model) submitForm() (tea.Model, tea.Cmd) {
	ports, err := m.form.ports()
	if err != nil {
		m.form.err = err.Error()
		return m, m.form.focus(fieldPorts)
	}
	ips, err := parseTargets(m.form.target.Value())
	if err != nil {
		m.form.err = err.Error()
		return m, m.form.focus(fieldTarget)
	}
	m.scanTarget = strings.Join(splitList(m.form.target.Value()), ", ")
	if m.scanTarget == "" || strings.EqualFold(m.scanTarget, autoTarget) {
		var names []string
		for _, n := range m.form.networks {
			names = append(names, n.cidr)
		}
		m.scanTarget = strings.Join(names, ", ")
	}
	m.scanIPs, m.scanPorts = ips, ports
	m.filter.SetValue("")
	m.tab = tabHosts
	m.order = sortAddress
	m.selectedIP, m.selectedPort = "", 0
	return m.beginScan()
}

// beginScan scans the current targets, replacing the previous results.
func (m Model) beginScan() (tea.Model, tea.Cmd) {
	m.cancelScan()
	m.run = startScan(m.scan, m.scanIPs, m.scanPorts)
	m.status = scanRunning
	m.started, m.ended = m.now(), time.Time{}
	m.progress, m.scanErr, m.saved = 0, "", false
	m.hosts = nil
	m.screen = screenResults
	m.notice = ""
	return m, tea.Batch(m.run.next, m.run.tick())
}

func (m Model) scanning() bool {
	return m.status == scanRunning || m.status == scanStopping
}

func (m Model) cancelScan() {
	if m.run != nil {
		m.run.cancel()
	}
}

func (m Model) updateScan(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case hostMsg:
		if msg.run == m.run {
			m.hosts = append(slices.Clone(m.hosts), newHost(msg.host))
			sortHosts(m.hosts, m.order)
			m.saved = false
		}
		return m, msg.run.next
	case progressMsg:
		if msg.run == m.run {
			m.progress = max(m.progress, msg.ratio)
		}
		return m, msg.run.next
	case warningMsg:
		if msg.run == m.run {
			m.say(msg.text)
		}
		return m, msg.run.next
	case tickMsg:
		if msg.run == m.run && m.scanning() {
			return m, m.run.tick()
		}
	case doneMsg:
		if msg.run != m.run {
			break
		}
		m.ended = m.now()
		switch {
		case m.status == scanStopping:
			m.status = scanStopped
		case msg.err != nil:
			m.status = scanFailed
			m.scanErr = printable(msg.err.Error())
		default:
			m.status = scanDone
			m.progress = 1
		}
	}
	return m, nil
}

func (m *Model) say(text string) {
	m.notice, m.noticeError = printable(text), false
}

func (m *Model) sayError(text string) {
	m.notice, m.noticeError = printable(text), true
}

// Selection

func (m Model) visibleHosts() []host {
	query := m.filter.Value()
	if strings.TrimSpace(query) == "" {
		return m.hosts
	}
	var out []host
	for _, h := range m.hosts {
		if h.matches(query) {
			out = append(out, h)
		}
	}
	return out
}

func (m Model) visibleServices() []service {
	return groupServices(m.visibleHosts())
}

func hostIndex(hosts []host, ip string) int {
	return max(0, slices.IndexFunc(hosts, func(h host) bool { return h.ip == ip }))
}

func serviceIndex(services []service, port int) int {
	return max(0, slices.IndexFunc(services, func(s service) bool { return s.port == port }))
}

// move changes the selected row. Selection follows the host or service, not the position, so new
// results do not change it.
func (m *Model) move(delta int) {
	m.scroll = 0
	step := func(index, length int) int { return min(max(index+delta, 0), length-1) }
	if m.tab == tabServices {
		if s := m.visibleServices(); len(s) > 0 {
			m.selectedPort = s[step(serviceIndex(s, m.selectedPort), len(s))].port
		}
		return
	}
	if h := m.visibleHosts(); len(h) > 0 {
		m.selectedIP = h[step(hostIndex(h, m.selectedIP), len(h))].ip
	}
}

// Keys

func (m Model) updateKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := key.String()
	if k == "ctrl+c" {
		return m.quit()
	}
	m.notice = ""
	switch {
	case m.showHelp:
		switch k {
		case "esc", "?", "q":
			m.showHelp = false
			m.scroll = 0
		case "up", "k":
			m.scroll = max(0, m.scroll-1)
		case "down", "j":
			m.scroll = min(m.scroll+1, max(0, len(m.helpLines())-(m.height-4)))
		}
		return m, nil
	case m.prompt != promptNone:
		return m.updatePrompt(k)
	case m.filtering:
		return m.updateFilter(key)
	case k == "?":
		m.showHelp = true
		m.scroll = 0
		return m, nil
	case m.screen == screenForm:
		return m.updateFormKey(key)
	}
	return m.updateResultsKey(k)
}

func (m Model) quit() (tea.Model, tea.Cmd) {
	m.cancelScan()
	return m, tea.Quit
}

func (m Model) updateFormKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "enter":
		return m.submitForm()
	case "esc":
		if m.status == scanNone {
			return m.quit()
		}
		m.form.err = ""
		m.screen = screenResults
		return m, nil
	}
	return m.updateInputs(key)
}

func (m Model) updateFilter(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "esc":
		m.filter.SetValue("")
		fallthrough
	case "enter":
		m.filtering = false
		m.filter.Blur()
		return m, nil
	case "up", "down":
		m.move(map[string]int{"up": -1, "down": 1}[key.String()])
		return m, nil
	}
	return m.updateInputs(key)
}

func (m Model) updatePrompt(k string) (tea.Model, tea.Cmd) {
	asked := m.prompt
	m.prompt = promptNone
	switch {
	case asked == promptQuit && k == "y":
		return m.quit()
	case asked == promptExport && k == "j":
		return m, m.export("json")
	case asked == promptExport && k == "c":
		return m, m.export("csv")
	}
	return m, nil
}

func (m Model) updateResultsKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "home", "g":
		m.move(-len(m.hosts) - maxPort)
	case "end", "G":
		m.move(len(m.hosts) + maxPort)
	case "pgup", "pgdown":
		page := max(1, m.bodyHeight()-1)
		if k == "pgup" {
			page = -page
		}
		if m.screen == screenDetails {
			m.scroll = min(max(0, m.scroll+page), max(0, len(m.details(m.width-2))-m.bodyHeight()))
		} else {
			m.move(page)
		}
	case "tab", "shift+tab":
		if m.screen == screenResults {
			m.tab = tabServices - m.tab
		}
	case "enter":
		return m.open(), nil
	case "esc":
		return m.back(), nil
	case "x":
		m.stop()
	case "/":
		m.screen = screenResults
		m.filtering = true
		return m, m.filter.Focus()
	case "s":
		if m.tab == tabHosts {
			m.order = (m.order + 1) % sortOrders
			m.hosts = slices.Clone(m.hosts)
			sortHosts(m.hosts, m.order)
			m.say("Sorted by " + m.order.String())
		}
	case "y":
		if h := m.visibleHosts(); m.tab == tabHosts && len(h) > 0 {
			ip := h[hostIndex(h, m.selectedIP)].ip
			m.say("Copied " + ip)
			return m, tea.SetClipboard(ip)
		}
	case "e":
		if len(m.visibleHosts()) > 0 {
			m.prompt = promptExport
		} else {
			m.say("There are no hosts to export")
		}
	case "r":
		if !m.scanning() {
			return m.beginScan()
		}
	case "n":
		m.screen = screenForm
		return m, m.form.focus(fieldTarget)
	case "q":
		if len(m.hosts) > 0 && !m.saved {
			m.prompt = promptQuit
			return m, nil
		}
		return m.quit()
	}
	return m, nil
}

// open shows the details of a host, or the hosts of a service.
func (m Model) open() Model {
	if m.screen == screenDetails || len(m.visibleHosts()) == 0 {
		return m
	}
	if m.tab == tabHosts {
		m.screen = screenDetails
		m.scroll = 0
		return m
	}
	if s := m.visibleServices(); len(s) > 0 {
		m.filter.SetValue(fmt.Sprintf("port:%d", s[serviceIndex(s, m.selectedPort)].port))
		m.tab = tabHosts
	}
	return m
}

// back undoes one step: details, then the filter, then the scan. It never leaves the program.
func (m Model) back() Model {
	switch {
	case m.screen == screenDetails:
		m.screen = screenResults
	case m.filter.Value() != "":
		m.filter.SetValue("")
	default:
		m.stop()
	}
	return m
}

// stop ends the scan and keeps the hosts found so far.
func (m *Model) stop() {
	if m.status == scanRunning {
		m.cancelScan()
		m.status = scanStopping
	}
}

// Export

func (m Model) export(format string) tea.Cmd {
	hosts := m.visibleHosts()
	report := results.NewScanReport()
	report.StartTime = m.started
	report.EndTime = m.ended
	if m.scanning() {
		report.EndTime = m.now()
	}
	report.Total = int(math.Round(m.progress * float64(len(m.scanIPs))))
	report.Alive = len(m.hosts)
	for _, h := range hosts {
		report.Devices = append(report.Devices, h.device())
	}
	return exportCmd(m.exportDir, format, report, m.status != scanDone, m.now(), exportedMsg{
		run: m.run, hosts: len(hosts), all: len(hosts) == len(m.hosts),
	})
}

func (m Model) exported(msg exportedMsg) Model {
	if msg.err != nil {
		m.sayError("Export failed: " + msg.err.Error())
		return m
	}
	// Hosts found while the file was being written are not in it.
	if msg.run == m.run && msg.all && msg.hosts == len(m.hosts) {
		m.saved = true
	}
	m.say(fmt.Sprintf("Exported %s to %s", count(msg.hosts, "host", "hosts"), msg.path))
	return m
}
