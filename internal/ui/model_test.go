package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/catnet-io/engine/pkg/results"
)

func TestScanShowsHostsWhileItRuns(t *testing.T) {
	m := newTestModel(t, fakeScan(lab, true, nil))
	m = press(typeText(m, "192.0.2.0/24"), "enter")
	m = pump(m, func(m Model) bool { return m.progress > 0 })
	if len(m.hosts) != len(lab) {
		t.Fatalf("got %d hosts, want %d: hosts that did not answer must be left out", len(m.hosts), len(lab))
	}
	wantText(t, m, "Scanning 50%", "192.0.2.0/24", "Hosts 4", "7 open ports", "! 3 sensitive", "139 NetBIOS")

	m = press(m, "x")
	wantText(t, m, "Stopping")
	m = finish(m)
	wantText(t, m, "Stopped at 50%", "Hosts 4")
	if m.scanErr != "" {
		t.Errorf("stopping is not an error, got %q", m.scanErr)
	}
}

func TestScanEndings(t *testing.T) {
	m := scanned(t)
	wantText(t, m, "Done")
	if m.progress != 1 {
		t.Errorf("progress = %v, want 1", m.progress)
	}

	m = newTestModel(t, fakeScan(nil, false, nil))
	wantText(t, finish(press(typeText(m, "192.0.2.1"), "enter")), "No host answered in 1 address.")

	m = newTestModel(t, fakeScan(nil, false, errors.New("network is down")))
	wantText(t, finish(press(typeText(m, "192.0.2.1"), "enter")), "Scan failed", "The scan failed: network is down")
}

func TestInvalidInputDoesNotStartAScan(t *testing.T) {
	for _, tt := range []struct{ target, want string }{
		{"192.0.2.300", `"192.0.2.300": invalid IP format`},
		{"192.0.2.0/40", `"192.0.2.0/40": invalid CIDR`},
		{"10.0.0.0/8", `"10.0.0.0/8": range too large`},
		{"192.0.2.9-1", "start IP is greater"},
	} {
		m := press(typeText(newTestModel(t, nil), tt.target), "enter")
		if m.screen != screenForm || m.run != nil {
			t.Errorf("%s: a scan started", tt.target)
		}
		wantText(t, m, tt.want)
	}

	m := press(newTestModel(t, nil), "tab", "right", "right")
	wantText(t, m, "● Custom")
	m = press(typeText(m, "0"), "enter")
	if m.run != nil {
		t.Error("a scan started with an invalid port")
	}
	wantText(t, m, `"0" is not a port`)
}

func TestFormChoosesPorts(t *testing.T) {
	m := press(newTestModel(t, fakeScan(nil, false, nil)), "tab")
	wantText(t, m, "● Quick", "22, 80, 139, 443, 445, 3389")
	m = press(m, "right")
	wantText(t, m, "● Common")
	if ports, _ := m.form.ports(); len(ports) != len(commonPorts) {
		t.Errorf("got %d ports", len(ports))
	}
	m = typeText(press(m, "right"), "80,22")
	// At the start of the text, the left arrow leaves the custom choice.
	left := press(m, "left", "left", "left", "left", "left", "left")
	wantText(t, left, "● Common")

	m = press(m, "enter")
	if fmt.Sprint(m.scanPorts) != "[22 80]" {
		t.Errorf("ports = %v", m.scanPorts)
	}
	finish(m)
}

func TestSelectionFollowsTheHost(t *testing.T) {
	m := press(scanned(t), "down")
	if m.selectedIP != "192.0.2.9" {
		t.Fatalf("selected %q, want the second address in numeric order", m.selectedIP)
	}
	m = send(m, hostMsg{m.run, results.HostResult{IP: "192.0.2.4", Alive: true}})
	if m.selectedIP != "192.0.2.9" {
		t.Errorf("a new host moved the selection to %q", m.selectedIP)
	}
	m = press(m, "end")
	if m.selectedIP != "192.0.2.100" {
		t.Errorf("end selected %q", m.selectedIP)
	}
	m = press(m, "pgup", "home")
	if m.selectedIP != "192.0.2.3" {
		t.Errorf("home selected %q", m.selectedIP)
	}
}

func TestMessagesOfAReplacedScanAreIgnored(t *testing.T) {
	m := scanned(t)
	old := m.run
	m = press(m, "r")
	m = send(m, hostMsg{old, lab[0]})
	m = send(m, progressMsg{old, 0.9})
	m = send(m, warningMsg{old, "old"})
	m = send(m, doneMsg{old, nil})
	if len(m.hosts) != 0 || m.progress != 0 || m.notice != "" || m.status != scanRunning {
		t.Errorf("the old scan changed the new one: %d hosts, progress %v", len(m.hosts), m.progress)
	}
	finish(m)
}

func TestFilter(t *testing.T) {
	m := press(typeText(press(scanned(t), "/"), "nas"), "enter")
	wantText(t, m, "Hosts 1", "1 of 4 hosts", "nas.lab")
	if strings.Contains(screenText(m), "web.lab") {
		t.Error("a host that does not match is on the screen")
	}
	m = press(m, "esc")
	wantText(t, m, "Hosts 4")
	m = typeText(press(m, "/"), "nothing")
	wantText(t, m, "No host matches the filter.")
	if m = press(m, "esc"); m.filtering || len(m.visibleHosts()) != 4 {
		t.Error("esc did not clear the filter")
	}
	// Letters that are shortcuts elsewhere are text here, and arrows still move.
	m = press(typeText(press(m, "/"), "q"), "backspace", "down", "up")
	if m.prompt != promptNone || m.selectedIP != "192.0.2.3" {
		t.Errorf("prompt %v, selected %q", m.prompt, m.selectedIP)
	}
}

func TestServices(t *testing.T) {
	m := press(scanned(t), "tab")
	wantText(t, m, "Services 6", "Open on 1 host", "Windows file sharing")
	m = press(m, "end")
	wantText(t, m, "TCP 443")
	m = press(m, "home", "down", "enter")
	if m.tab != tabHosts || m.filter.Value() != "port:445" {
		t.Errorf("tab %v, filter %q", m.tab, m.filter.Value())
	}

	m = press(newTestModel(t, fakeScan(lab[2:3], false, nil)), "1", "9", "2", ".", "0", ".", "2", ".", "1", "enter")
	wantText(t, press(finish(m), "tab", "down", "enter"), "No open port was found")
}

func TestDetails(t *testing.T) {
	m := send(scanned(t), tea.WindowSizeMsg{Width: 80, Height: 24})
	if strings.Contains(screenText(m), "MAC") {
		t.Error("the details take space from a narrow list")
	}
	m = press(m, "enter")
	wantText(t, m, "192.0.2.3", "Synology", "3 of 6 tested", "does not mean that it is vulnerable")
	m = send(m, tea.WindowSizeMsg{Width: 60, Height: 14})
	wantText(t, m, "more lines")
	wantText(t, press(m, "pgdown", "pgdown"), "does not mean")
	if m = press(m, "pgdown", "pgup"); m.scroll != 0 {
		t.Errorf("scroll = %d", m.scroll)
	}
	wantText(t, press(m, "down"), "db.lab")
	if m = press(m, "enter", "esc"); m.screen != screenResults {
		t.Error("esc did not close the details")
	}
}

func TestSortKeyAndCopy(t *testing.T) {
	m := press(scanned(t), "s", "s", "s")
	wantText(t, m, "Sorted by sensitive services")
	if m.hosts[0].ip != "192.0.2.3" {
		t.Errorf("first host is %s", m.hosts[0].ip)
	}
	next, cmd := m.Update(keyMsg("y"))
	if cmd == nil {
		t.Fatal("nothing was copied")
	}
	wantText(t, next.(Model), "Copied 192.0.2.3")
}

func TestExport(t *testing.T) {
	m := press(scanned(t), "e")
	wantText(t, m, "Export 4 hosts as")
	next, cmd := m.Update(keyMsg("j"))
	m = send(next.(Model), cmd())
	path := filepath.Join(m.exportDir, "catnet-20260102-030405.json")
	wantText(t, m, "Exported 4 hosts to")

	data, err := fs.ReadFile(os.DirFS(m.exportDir), filepath.Base(path))
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("other users can read the export: %v, %v", info.Mode(), err)
	}
	var report results.ScanReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Total != 254 || report.Alive != 4 || len(report.Devices) != 4 || report.Devices[0].Vendor != "Synology" {
		t.Errorf("unexpected report: %+v", report)
	}

	if strings.Contains(string(data), "incomplete") {
		t.Error("a finished scan was exported as incomplete")
	}
	if data, err := exportJSON(&report, true); err != nil || !strings.Contains(string(data), `"incomplete": true`) {
		t.Errorf("an unfinished scan is not marked: %s, %v", data, err)
	}

	// A second export does not replace the first, and holds only the filtered hosts.
	m = press(typeText(press(m, "/"), "web"), "enter", "e")
	wantText(t, m, "Export the 1 filtered of 4 hosts as")
	_, cmd = m.Update(keyMsg("j"))
	if got := cmd().(exportedMsg); !strings.HasSuffix(got.path, "-2.json") || got.hosts != 1 || got.all {
		t.Errorf("unexpected export: %+v", got)
	}
	_, cmd = m.Update(keyMsg("c"))
	if got := cmd().(exportedMsg); !strings.HasSuffix(got.path, ".csv") || got.err != nil {
		t.Errorf("unexpected export: %+v", got)
	}

	m.exportDir = filepath.Join(m.exportDir, "missing")
	next, cmd = m.Update(keyMsg("j"))
	wantText(t, send(next.(Model), cmd()), "Export failed")

	empty := finish(press(typeText(newTestModel(t, fakeScan(nil, false, nil)), "192.0.2.1"), "enter"))
	wantText(t, press(empty, "e"), "There are no hosts to export")
}

func TestQuitAsksBeforeLosingResults(t *testing.T) {
	m := press(scanned(t), "q")
	wantText(t, m, "Quit without exporting 4 hosts?")
	if stay := press(m, "n"); stay.prompt != promptNone {
		t.Error("the question stayed open")
	}
	if _, cmd := m.Update(keyMsg("y")); !isQuit(cmd) {
		t.Error("y did not quit")
	}
	m = press(m, "n")
	m = send(m, exportedMsg{run: m.run, hosts: 4, all: true})
	if _, cmd := m.Update(keyMsg("q")); !isQuit(cmd) {
		t.Error("q asked again after the export")
	}
	if _, cmd := press(scanned(t), "?").Update(keyMsg("ctrl+c")); !isQuit(cmd) {
		t.Error("ctrl+c did not quit")
	}
	if _, cmd := newTestModel(t, nil).Update(keyMsg("esc")); !isQuit(cmd) {
		t.Error("esc did not leave an empty form")
	}
}

func TestNewScanKeepsResultsUntilItStarts(t *testing.T) {
	m := press(scanned(t), "n")
	wantText(t, m, "New scan", "back to results")
	m = press(m, "esc")
	wantText(t, m, "Hosts 4")
}

func TestHelp(t *testing.T) {
	m := press(newTestModel(t, nil), "?")
	wantText(t, m, "Look around", "scan again")
	m = send(m, tea.WindowSizeMsg{Width: 60, Height: 14})
	wantText(t, press(m, strings.Split(strings.Repeat("j", 30), "")...), "! marks a service")
	if m = press(m, "k", "?"); m.showHelp {
		t.Error("help stayed open")
	}
}

func TestStartFromTheCommandLine(t *testing.T) {
	m, err := New(Options{Target: "192.0.2.0/30", Ports: "80,22"})
	if err != nil {
		t.Fatal(err)
	}
	m.scan = fakeScan(lab, false, nil)
	if m.Init() == nil {
		t.Fatal("no initial command")
	}
	m = finish(send(send(m, startMsg{}), tea.WindowSizeMsg{Width: 100, Height: 30}))
	wantText(t, m, "192.0.2.0/30", "2 ports per host", "Hosts 4")

	for _, opts := range []Options{{Target: "nope"}, {Ports: "x"}} {
		if _, err := New(opts); err == nil {
			t.Errorf("%+v was accepted", opts)
		}
	}
}

func TestLocalNetworksNameTheScan(t *testing.T) {
	m := newTestModel(t, fakeScan(nil, false, nil))
	m.scanTarget = "previous"
	m.form.target.SetValue("auto")
	next, _ := m.submitForm()
	if m = next.(Model); m.run == nil {
		t.Skip("this computer has no network to scan")
	}
	finish(m)
	if m.scanTarget != "192.0.2.0/24" {
		t.Errorf("target = %q", m.scanTarget)
	}
}

func TestTickAndTheme(t *testing.T) {
	m := newTestModel(t, fakeScan(nil, true, nil))
	m = press(typeText(m, "192.0.2.1"), "enter")
	if _, cmd := m.Update(tickMsg{m.run}); cmd == nil {
		t.Error("the clock stopped during the scan")
	}
	m = finish(press(m, "esc"))
	if _, cmd := m.Update(tickMsg{m.run}); cmd != nil {
		t.Error("the clock runs after the scan")
	}
	light := send(m, tea.BackgroundColorMsg{Color: lipgloss.Color("#ffffff")})
	if light.theme.accent.GetForeground() == m.theme.accent.GetForeground() {
		t.Error("the colors did not change on a light background")
	}
}

// Every screen must fill the terminal exactly: a longer line would wrap and break the layout.
func TestScreensFitTheTerminal(t *testing.T) {
	var many []results.HostResult
	for i := 1; i <= 80; i++ {
		many = append(many, results.HostResult{
			IP: fmt.Sprintf("192.168.100.%d", i), Alive: true, OpenPorts: commonPorts[:i%len(commonPorts)],
			Hostname: strings.Repeat("服务器-very-long-name.", i%6), MAC: "00-11-32-00-00-02",
		})
	}
	base := finish(press(typeText(newTestModel(t, fakeScan(many, false, nil)), "192.0.2.1"), "enter"))
	base = press(base, "end", "up")
	screens := map[string]Model{
		"hosts":            base,
		"details":          press(base, "enter"),
		"services":         press(base, "tab"),
		"service details":  press(base, "tab", "end"),
		"filter":           typeText(press(base, "/"), strings.Repeat("server ", 30)),
		"export":           press(base, "e"),
		"help":             press(base, "?"),
		"form":             press(base, "n"),
		"form with common": press(base, "n", "tab", "right"),
		"form with custom": press(base, "n", "tab", "right", "right"),
	}
	for name, m := range screens {
		for _, size := range [][2]int{{50, 14}, {79, 24}, {80, 24}, {99, 20}, {100, 30}, {145, 40}, {220, 60}} {
			got := send(m, tea.WindowSizeMsg{Width: size[0], Height: size[1]}).View().Content
			lines := strings.Split(got, "\n")
			if len(lines) != size[1] {
				t.Errorf("%s at %v has %d lines", name, size, len(lines))
			}
			for i, line := range lines {
				if w := lipgloss.Width(line); w != size[0] {
					t.Errorf("%s at %v: line %d has %d cells: %q", name, size, i, w, line)
				}
			}
		}
	}
	wantText(t, send(base, tea.WindowSizeMsg{Width: 30, Height: 10}), "Make the terminal larger.")
	if got := send(base, tea.WindowSizeMsg{}).View().Content; got != "" {
		t.Errorf("drew %q without a size", got)
	}
}
