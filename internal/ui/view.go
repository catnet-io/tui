package ui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	minWidth  = 50
	minHeight = 14
	// From this width the details stay beside the list.
	splitWidth = 100

	addressWidth = 17
	markWidth    = 2
)

// View draws the screen.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = "CatNet"
	return v
}

func (m Model) render() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	if m.width < minWidth || m.height < minHeight {
		return fmt.Sprintf("Make the terminal larger.\nNeeds %dx%d, has %dx%d.", minWidth, minHeight, m.width, m.height)
	}
	var top, body []string
	switch {
	case m.showHelp:
		top = []string{m.titleBar("Help"), m.rule()}
		body = m.helpLines()
		if room := m.height - len(top) - 2; len(body) > room {
			body = clip(body[min(m.scroll, len(body)-room):], room, m.theme)
		}
	case m.screen == screenForm:
		top = []string{m.titleBar("New scan"), m.rule()}
		body = m.form.view(m.theme, m.width)
		if len(body) > m.height-len(top)-2 {
			body = slices.DeleteFunc(body, func(line string) bool { return line == "" })
		}
	default:
		top = []string{m.titleBar(m.scanSummary()), m.progressLine(), m.tabLine(), m.filterLine()}
		body = m.body()
	}
	// The last two lines are the message and the keys. Everything else gives way to them.
	room := m.height - len(top) - 2
	body = body[:min(len(body), room)]
	lines := append(top, body...)
	for len(lines) < m.height-2 {
		lines = append(lines, "")
	}
	lines = append(lines, m.messageLine(), m.keyLine())
	for i := range lines {
		lines[i] = fit(lines[i], m.width)
	}
	return strings.Join(lines, "\n")
}

// Header

func (m Model) titleBar(subject string) string {
	left := " " + m.theme.accent.Render("CatNet") + "  " + subject
	if m.screen == screenForm || m.showHelp {
		return left
	}
	return spread(left, "  "+m.statusText()+" ", m.width)
}

func (m Model) scanSummary() string {
	return m.scanTarget + m.theme.muted.Render("  "+count(len(m.scanPorts), "port", "ports")+" per host")
}

func (m Model) statusText() string {
	end := m.ended
	if m.scanning() {
		end = m.now()
	}
	elapsed := formatDuration(end.Sub(m.started))
	percent := fmt.Sprintf("%d%%", int(math.Floor(m.progress*100)))
	switch m.status {
	case scanRunning:
		return m.theme.strong.Render("Scanning "+percent) + m.theme.muted.Render("  "+elapsed)
	case scanStopping:
		return m.theme.strong.Render("Stopping")
	case scanStopped:
		return m.theme.strong.Render("Stopped at "+percent) + m.theme.muted.Render("  "+elapsed)
	case scanFailed:
		return m.theme.danger.Render("Scan failed at " + percent)
	}
	return m.theme.strong.Render("Done") + m.theme.muted.Render("  "+elapsed)
}

func (m Model) rule() string {
	return m.theme.line.Render(strings.Repeat("─", m.width))
}

// progressLine is the rule under the title. During a scan it fills up.
func (m Model) progressLine() string {
	if !m.scanning() {
		return m.rule()
	}
	done := int(m.progress * float64(m.width))
	return m.theme.accent.Render(strings.Repeat("━", done)) +
		m.theme.line.Render(strings.Repeat("─", m.width-done))
}

func (m Model) tabLine() string {
	t := m.theme
	name := func(label string, n int, tb tab) string {
		text := fmt.Sprintf("%s %d", label, n)
		if m.tab == tb {
			return t.accent.Underline(true).Render(text)
		}
		return t.muted.Render(text)
	}
	left := " " + name("Hosts", len(m.visibleHosts()), tabHosts) + "   " +
		name("Services", len(m.visibleServices()), tabServices)

	open, sensitive := 0, 0
	for _, h := range m.visibleHosts() {
		open += len(h.ports)
		sensitive += h.sensitive
	}
	right := t.muted.Render(count(open, "open port", "open ports"))
	if sensitive > 0 {
		right += "   " + t.warn.Bold(true).Render(fmt.Sprintf("! %d sensitive", sensitive))
	}
	return spread(left, right+" ", m.width)
}

func (m Model) filterLine() string {
	if !m.filtering && m.filter.Value() == "" {
		return ""
	}
	t := m.theme
	right := t.muted.Render(fmt.Sprintf("  %d of %s ", len(m.visibleHosts()), count(len(m.hosts), "host", "hosts")))
	label := t.muted.Render(" Filter ")
	if m.filtering {
		label = t.accent.Render(" Filter ")
	}
	m.filter.SetWidth(max(1, m.width-lipgloss.Width(label)-lipgloss.Width(right)-1))
	return spread(label+m.filter.View(), right, m.width)
}

// Body

func (m Model) bodyHeight() int {
	return max(1, m.height-6)
}

func (m Model) body() []string {
	height := m.bodyHeight()
	if len(m.visibleHosts()) == 0 {
		return m.emptyLines()
	}
	if m.screen == screenDetails {
		lines := m.details(m.width - 2)
		start := min(m.scroll, max(0, len(lines)-height))
		return indentLines(clip(lines[start:], height, m.theme))
	}
	if m.width < splitWidth {
		return m.list(m.width, height)
	}
	listWidth := m.width * 62 / 100
	list := m.list(listWidth, height)
	side := clip(m.details(m.width-listWidth-3), height, m.theme)
	out := make([]string, height)
	for i := range out {
		var l, r string
		if i < len(list) {
			l = list[i]
		}
		if i < len(side) {
			r = side[i]
		}
		out[i] = fit(l, listWidth) + " " + m.theme.line.Render("│") + " " + r
	}
	return out
}

func (m Model) emptyLines() []string {
	t := m.theme
	var title, hint string
	switch {
	case len(m.hosts) > 0:
		title = "No host matches the filter."
		hint = "Press esc to clear it."
	case m.scanning():
		title = "Looking for hosts"
		hint = "They appear here as they answer."
	case m.status == scanDone:
		title = fmt.Sprintf("No host answered in %s.", count(len(m.scanIPs), "address", "addresses"))
		hint = "Check the target and your connection to that network. A firewall can also hide hosts."
	default:
		title = "No host was found before the scan ended."
		hint = "Press r to scan again."
	}
	lines := []string{"", t.strong.Render(title)}
	for _, line := range strings.Split(lipgloss.Wrap(hint, m.width-4, ""), "\n") {
		lines = append(lines, t.muted.Render(line))
	}
	return indentLines(lines)
}

func (m Model) list(width, height int) []string {
	if m.tab == tabServices {
		return m.serviceList(width, height)
	}
	return m.hostList(width, height)
}

// window returns the part of a list of length rows that keeps the selected row near the middle.
func window(selected, length, rows int) (start, end int) {
	start = min(max(0, selected-rows/2), max(0, length-rows))
	return start, min(length, start+rows)
}

func (m Model) hostList(width, height int) []string {
	t := m.theme
	hosts := m.visibleHosts()
	rest := width - 1 - markWidth - addressWidth
	nameWidth, vendorWidth := min(28, rest*4/10), 0
	if width >= 90 {
		vendorWidth = 18
	}

	head := func(label string, order sortOrder) segment {
		if m.order == order && order != sortAddress {
			return segment{label + " ▾", t.strong}
		}
		return segment{label, t.muted}
	}
	pad := func(s segment, w int) segment {
		s.text = fit(s.text, w)
		return s
	}
	mark := segment{fit("", markWidth), t.text}
	if m.order == sortSensitive {
		mark = segment{fit("▾", markWidth), t.strong}
	}
	lines := []string{t.row(width, false, mark,
		segment{fit("Address", addressWidth), t.muted},
		pad(head("Name", sortName), nameWidth),
		pad(segment{"Vendor", t.muted}, vendorWidth),
		head("Open ports", sortPorts))}

	selected := hostIndex(hosts, m.selectedIP)
	start, end := window(selected, len(hosts), height-1)
	for i := start; i < end; i++ {
		h := hosts[i]
		segments := []segment{
			{fit(sensitiveMark(h.sensitive > 0), markWidth), t.warn.Bold(true)},
			{fit(h.ip, addressWidth), t.text},
			{fit(cell(h.name, nameWidth), nameWidth), t.text},
			{fit(cell(h.vendor, vendorWidth), vendorWidth), t.muted},
		}
		segments = append(segments, m.portSegments(h.ports, rest-nameWidth-vendorWidth)...)
		lines = append(lines, t.row(width, i == selected, segments...))
	}
	return lines
}

// cell leaves one space between a cut value and the next column.
func cell(s string, width int) string {
	return fit(s, width-1)
}

func sensitiveMark(sensitive bool) string {
	if sensitive {
		return "!"
	}
	return ""
}

// portSegments lists as many services as fit in width and counts the others. Sensitive ones come
// first, so that they are the last to be left out.
func (m Model) portSegments(ports []int, width int) []segment {
	t := m.theme
	if len(ports) == 0 {
		return []segment{{"none", t.muted}}
	}
	ports = slices.SortedStableFunc(slices.Values(ports), func(a, b int) int {
		return compareBool(!isSensitive(a), !isSensitive(b))
	})
	var out []segment
	for i, p := range ports {
		text, more := portLabel(p), ""
		if i > 0 {
			text = "  " + text
		}
		if left := len(ports) - i - 1; left > 0 {
			more = fmt.Sprintf("  +%d", left)
		}
		if lipgloss.Width(text+more) > width {
			return append(out, segment{fmt.Sprintf("  +%d", len(ports)-i), t.muted})
		}
		width -= lipgloss.Width(text)
		style := t.text
		if isSensitive(p) {
			style = t.warn
		}
		out = append(out, segment{text, style})
	}
	return out
}

func (m Model) serviceList(width, height int) []string {
	const portWidth, nameWidth, hostsWidth = 7, 18, 7
	t := m.theme
	services := m.visibleServices()
	if len(services) == 0 {
		return []string{"", " " + t.strong.Render(" No open port was found on these hosts.")}
	}
	lines := []string{t.row(width, false,
		segment{fit("", markWidth) + fit("Port", portWidth) + fit("Service", nameWidth) + fit("Hosts", hostsWidth) + "Addresses", t.muted})}
	selected := serviceIndex(services, m.selectedPort)
	start, end := window(selected, len(services), height-1)
	for i := start; i < end; i++ {
		s := services[i]
		style := t.text
		if isSensitive(s.port) {
			style = t.warn
		}
		var addresses []string
		for _, h := range s.hosts {
			addresses = append(addresses, h.ip)
		}
		lines = append(lines, t.row(width, i == selected,
			segment{fit(sensitiveMark(isSensitive(s.port)), markWidth), t.warn.Bold(true)},
			segment{fit(fmt.Sprint(s.port), portWidth), style},
			segment{fit(serviceTitle(s.port), nameWidth), style},
			segment{fit(fmt.Sprint(len(s.hosts)), hostsWidth), t.text},
			segment{strings.Join(addresses, "  "), t.muted}))
	}
	return lines
}

func serviceTitle(port int) string {
	if name := serviceName(port); name != "" {
		return name
	}
	return "unknown"
}

// Details

func (m Model) details(width int) []string {
	if m.tab == tabServices {
		if s := m.visibleServices(); len(s) > 0 {
			return m.serviceDetails(s[serviceIndex(s, m.selectedPort)], width)
		}
		return nil
	}
	hosts := m.visibleHosts()
	if len(hosts) == 0 {
		return nil
	}
	return m.hostDetails(hosts[hostIndex(hosts, m.selectedIP)], width)
}

func (m Model) hostDetails(h host, width int) []string {
	t := m.theme
	lines := []string{t.strong.Render(h.ip)}
	for _, f := range []struct{ label, value string }{
		{"Name", h.name}, {"MAC", h.mac}, {"Vendor", h.vendor},
	} {
		value := f.value
		if value == "" {
			value = t.muted.Render("unknown")
		}
		lines = append(lines, t.muted.Render(fit(f.label, 8))+value)
	}
	lines = append(lines, "", t.strong.Render("Open ports")+
		t.muted.Render(fmt.Sprintf("  %d of %d tested", len(h.ports), len(m.scanPorts))))

	// Services with the same reason share one explanation.
	for i, p := range h.ports {
		style := t.text
		if isSensitive(p) {
			style = t.warn
		}
		lines = append(lines, t.warn.Bold(true).Render(fit(sensitiveMark(isSensitive(p)), markWidth))+
			style.Render(fit(fmt.Sprint(p), 7)+serviceTitle(p)))
		reason := sensitivePorts[p]
		if reason != "" && (i+1 == len(h.ports) || sensitivePorts[h.ports[i+1]] != reason) {
			lines = append(lines, m.wrapMuted(reason, width, markWidth)...)
		}
	}
	if h.sensitive > 0 {
		lines = append(lines, "")
		lines = append(lines, m.wrapMuted(sensitiveNote, width, 0)...)
	}
	return lines
}

const sensitiveNote = "! marks a service worth checking. It does not mean that it is vulnerable."

func (m Model) serviceDetails(s service, width int) []string {
	t := m.theme
	lines := []string{t.strong.Render(serviceTitle(s.port)) + t.muted.Render(fmt.Sprintf("  TCP %d", s.port))}
	if reason := sensitivePorts[s.port]; reason != "" {
		lines[0] = t.warn.Bold(true).Render("! "+serviceTitle(s.port)) + t.muted.Render(fmt.Sprintf("  TCP %d", s.port))
		lines = append(lines, m.wrapMuted(reason, width, 0)...)
	}
	lines = append(lines, "", t.strong.Render("Open on "+count(len(s.hosts), "host", "hosts")))
	for _, h := range s.hosts {
		lines = append(lines, fit(h.ip, addressWidth)+t.muted.Render(h.name))
	}
	return lines
}

func (m Model) wrapMuted(text string, width, indent int) []string {
	var lines []string
	for _, line := range strings.Split(lipgloss.Wrap(text, max(10, width-indent), ""), "\n") {
		lines = append(lines, strings.Repeat(" ", indent)+m.theme.muted.Render(line))
	}
	return lines
}

// clip keeps height lines and says how many are missing.
func clip(lines []string, height int, t theme) []string {
	if len(lines) <= height {
		return lines
	}
	out := append([]string{}, lines[:height-1]...)
	return append(out, t.muted.Render(fmt.Sprintf("%d more lines", len(lines)-height+1)))
}

func indentLines(lines []string) []string {
	for i := range lines {
		lines[i] = "  " + lines[i]
	}
	return lines
}

// Footer

func (m Model) messageLine() string {
	t := m.theme
	switch {
	case m.showHelp:
		return ""
	case m.screen == screenForm:
		return t.danger.Render(" " + m.form.err)
	case m.prompt == promptQuit:
		return t.strong.Render(fmt.Sprintf(" Quit without exporting %s?", count(len(m.hosts), "host", "hosts")))
	case m.prompt == promptExport:
		shown, all := len(m.visibleHosts()), len(m.hosts)
		if shown < all {
			return t.strong.Render(fmt.Sprintf(" Export the %d filtered of %d hosts as", shown, all))
		}
		return t.strong.Render(fmt.Sprintf(" Export %s as", count(all, "host", "hosts")))
	case m.notice != "" && m.noticeError:
		return t.danger.Render(" " + m.notice)
	case m.notice != "":
		return " " + m.notice
	case m.scanErr != "":
		return t.danger.Render(" The scan failed: " + m.scanErr)
	}
	return ""
}

type hint struct{ key, action string }

func (m Model) hints() []hint {
	help := hint{"?", "help"}
	switch {
	case m.showHelp:
		return []hint{{"esc", "close"}, {"↑/↓", "scroll"}}
	case m.prompt == promptQuit:
		return []hint{{"y", "quit"}, {"any other key", "stay"}}
	case m.prompt == promptExport:
		return []hint{{"j", "JSON"}, {"c", "CSV"}, {"any other key", "cancel"}}
	case m.filtering:
		return []hint{{"enter", "apply"}, {"esc", "clear"}}
	case m.screen == screenForm:
		hints := []hint{{"enter", "scan"}, {"tab", "next field"}}
		if m.form.field == fieldPorts {
			hints = append(hints, hint{"←/→", "choose ports"})
		}
		leave := "quit"
		if m.status != scanNone {
			leave = "back to results"
		}
		return append(hints, hint{"esc", leave}, help)
	case m.screen == screenDetails:
		return []hint{help, {"esc", "back"}, {"↑/↓", "other host"}, {"y", "copy address"}, {"e", "export"}}
	}
	// Most useful first: the last ones are left out when they do not fit.
	hints := []hint{help, {"q", "quit"}}
	if m.status == scanRunning {
		hints = append(hints, hint{"x", "stop"})
	}
	other := "services"
	if m.tab == tabServices {
		other = "hosts"
	}
	hints = append(hints, hint{"tab", other}, hint{"/", "filter"}, hint{"enter", "open"}, hint{"e", "export"})
	if !m.scanning() {
		hints = append(hints, hint{"r", "scan again"}, hint{"n", "new scan"})
	}
	if m.tab == tabHosts {
		hints = append(hints, hint{"s", "sort"}, hint{"y", "copy address"})
	}
	return hints
}

func (m Model) keyLine() string {
	line := ""
	for _, h := range m.hints() {
		next := line + " " + m.theme.accent.Render(h.key) + " " + m.theme.muted.Render(h.action) + "  "
		if lipgloss.Width(next) > m.width {
			break
		}
		line = next
	}
	return line
}

func (m Model) helpLines() []string {
	t := m.theme
	groups := []struct {
		title string
		keys  []hint
	}{
		{"Look around", []hint{
			{"↑/↓ or k/j", "move in the list"},
			{"tab", "switch between hosts and services"},
			{"enter", "open a host, or the hosts of a service"},
			{"/", "filter by name, address, vendor or service"},
			{"s", "sort by address, name, open ports or sensitive services"},
			{"esc", "go back, clear the filter or stop the scan"},
		}},
		{"Act", []hint{
			{"x", "stop the scan and keep the results"},
			{"r", "scan again, replacing the results"},
			{"n", "new scan"},
			{"e", "export the listed hosts to JSON or CSV"},
			{"y", "copy the address, if the terminal allows it"},
			{"q", "quit"},
		}},
	}
	var lines []string
	for _, g := range groups {
		lines = append(lines, "", "  "+t.strong.Render(g.title))
		for _, k := range g.keys {
			lines = append(lines, "  "+t.accent.Render(fit(k.key, 12))+k.action)
		}
	}
	lines = append(lines, "")
	return append(lines, indentLines(m.wrapMuted(sensitiveNote, m.width-4, 0))...)
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func formatDuration(d time.Duration) string {
	if d < 10*time.Second {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return d.Round(time.Second).String()
}
