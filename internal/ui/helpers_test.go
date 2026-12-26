package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
)

var testNow = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

var lab = []results.HostResult{
	{IP: "192.0.2.20", Alive: true, Hostname: "web.lab.", MAC: "00-05-69-00-00-01", OpenPorts: []int{443, 22, 80}},
	{IP: "192.0.2.3", Alive: true, Hostname: "nas.lab", MAC: "00-11-32-00-00-02", OpenPorts: []int{22, 445, 139}},
	{IP: "192.0.2.100", Alive: true},
	{IP: "192.0.2.9", Alive: true, Hostname: "db.lab", OpenPorts: []int{5432}},
}

// fakeScan sends hosts and progress. With hold, it then waits until the scan is cancelled.
func fakeScan(hosts []results.HostResult, hold bool, result error) scanFunc {
	return func(ctx context.Context, ips []string, _ profile.ScanProfile, ch chan<- events.Event) error {
		ch <- events.Event{Type: events.ScanStarted}
		ch <- events.Event{Type: events.HostDiscovered, Data: events.HostDiscoveredData{Host: results.HostResult{IP: "192.0.2.1"}}}
		for _, h := range hosts {
			ch <- events.Event{Type: events.HostDiscovered, Data: events.HostDiscoveredData{Host: h}}
		}
		ch <- events.Event{Type: events.ScanProgress, Data: events.ProgressData{Ratio: 0.5}}
		if hold {
			<-ctx.Done()
			return ctx.Err()
		}
		return result
	}
}

func newTestModel(t *testing.T, scan scanFunc) Model {
	t.Helper()
	m, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	m.scan = scan
	m.now = func() time.Time { return testNow }
	m.exportDir = t.TempDir()
	m.form.networks = []network{{"192.0.2.0/24", 254}}
	return send(m, tea.WindowSizeMsg{Width: 120, Height: 30})
}

func send(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func keyMsg(k string) tea.KeyPressMsg {
	named := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "up": tea.KeyUp, "down": tea.KeyDown,
		"left": tea.KeyLeft, "right": tea.KeyRight, "home": tea.KeyHome, "end": tea.KeyEnd,
		"pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "backspace": tea.KeyBackspace,
	}
	if code, ok := named[k]; ok {
		return tea.KeyPressMsg{Code: code}
	}
	if k == "ctrl+c" {
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		m = send(m, keyMsg(k))
	}
	return m
}

func typeText(m Model, text string) Model {
	return press(m, strings.Split(text, "")...)
}

// pump delivers events of the scan until stop returns true or the scan ends.
func pump(m Model, stop func(Model) bool) Model {
	run := m.run
	for !stop(m) {
		msg := run.next()
		m = send(m, msg)
		if _, ok := msg.(doneMsg); ok {
			break
		}
	}
	return m
}

func finish(m Model) Model {
	return pump(m, func(Model) bool { return false })
}

// scanned returns a model with the results of a scan of the lab.
func scanned(t *testing.T) Model {
	t.Helper()
	m := newTestModel(t, fakeScan(lab, false, nil))
	return finish(press(typeText(m, "192.0.2.0/24"), "enter"))
}

func screenText(m Model) string { return ansi.Strip(m.View().Content) }

func wantText(t *testing.T, m Model, wants ...string) {
	t.Helper()
	got := screenText(m)
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("screen does not contain %q:\n%s", want, got)
		}
	}
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}
