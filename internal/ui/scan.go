package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
	"github.com/catnet-io/engine/pkg/scan"
)

// progressInterval limits redraws: large networks report progress thousands of times.
const progressInterval = 50 * time.Millisecond

// eventBuffer holds what the engine still has to deliver when a scan stops: its queue of 512
// events and the ones of its workers. Without room for them, the engine would drop results.
const eventBuffer = 1024

// scanFunc runs a scan and sends its events, as scan.Engine.ScanStream does.
type scanFunc func(ctx context.Context, ips []string, cfg profile.ScanProfile, ch chan<- events.Event) error

// engineScan uses a new engine for each scan, because an engine refuses a second scan while the
// previous one is still stopping.
func engineScan(ctx context.Context, ips []string, cfg profile.ScanProfile, ch chan<- events.Event) error {
	return scan.NewEngine().ScanStream(ctx, ips, cfg, ch)
}

// scanRun is one scan in the background. Messages carry their run, so that the ones of a
// replaced scan can be ignored.
type scanRun struct {
	cancel       context.CancelFunc
	events       chan events.Event
	result       chan error
	lastProgress time.Time
}

type (
	hostMsg struct {
		run  *scanRun
		host results.HostResult
	}
	progressMsg struct {
		run   *scanRun
		ratio float64
	}
	warningMsg struct {
		run  *scanRun
		text string
	}
	doneMsg struct {
		run *scanRun
		err error
	}
	tickMsg struct{ run *scanRun }
)

func startScan(run scanFunc, ips []string, ports []int) *scanRun {
	ctx, cancel := context.WithCancel(context.Background())
	r := &scanRun{cancel: cancel, events: make(chan events.Event, eventBuffer), result: make(chan error, 1)}
	cfg := profile.DefaultProfile()
	cfg.DefaultPorts = ports
	go func() {
		defer cancel()
		r.result <- run(ctx, ips, cfg, r.events)
		close(r.events)
	}()
	return r
}

// next waits for the next event worth showing. It must be called again after each message until
// doneMsg, or the scan would block.
func (r *scanRun) next() tea.Msg {
	for ev := range r.events {
		switch data := ev.Data.(type) {
		case events.HostDiscoveredData:
			if data.Host.Alive {
				return hostMsg{r, data.Host}
			}
		case events.ProgressData:
			if now := time.Now(); now.Sub(r.lastProgress) >= progressInterval || data.Ratio >= 1 {
				r.lastProgress = now
				return progressMsg{r, data.Ratio}
			}
		case events.WarningData:
			return warningMsg{r, data.Message}
		}
	}
	return doneMsg{r, <-r.result}
}

func (r *scanRun) tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{r} })
}
