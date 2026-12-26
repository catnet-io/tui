package ui

import (
	"context"
	"net"
	"slices"
	"strings"
	"testing"

	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
)

func TestParsePorts(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"443, 22 80,80", "22, 80, 443"},
		{"8000-8003,8001", "8000-8003"},
		{"1-2", "1, 2"},
		{"65535", "65535"},
	} {
		got, err := parsePorts(tt.in)
		if err != nil || joinPorts(got) != tt.want {
			t.Errorf("parsePorts(%q) = %v, %v; want %s", tt.in, got, err, tt.want)
		}
	}
	for _, in := range []string{"", ",", "0", "65536", "ssh", "20-10", "20-x", "-5"} {
		if got, err := parsePorts(in); err == nil {
			t.Errorf("parsePorts(%q) = %v, want an error", in, got)
		}
	}
}

func TestEverySensitivePortIsNamedAndCommon(t *testing.T) {
	for port := range sensitivePorts {
		if serviceName(port) == "" {
			t.Errorf("port %d has no name", port)
		}
		if !slices.Contains(commonPorts, port) {
			t.Errorf("port %d is not in the Common choice", port)
		}
	}
	if !slices.IsSorted(commonPorts) {
		t.Error("commonPorts is not sorted")
	}
	if serviceTitle(9100) != "Printer" || serviceTitle(4) != "unknown" {
		t.Error("unexpected service titles")
	}
}

func TestParseTargets(t *testing.T) {
	got, err := parseTargets("192.0.2.1, 192.0.2.1-3 192.0.2.8/30")
	if want := "192.0.2.1 192.0.2.2 192.0.2.3 192.0.2.9 192.0.2.10"; err != nil || strings.Join(got, " ") != want {
		t.Errorf("got %v, %v; want %s", got, err, want)
	}
	if _, err := parseTargets("2001:db8::1"); err == nil || !strings.Contains(err.Error(), "IPv6") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNetworksOf(t *testing.T) {
	addr := func(cidr string) net.Addr {
		ip, n, err := net.ParseCIDR(cidr)
		if err != nil {
			t.Fatal(err)
		}
		return &net.IPNet{IP: ip, Mask: n.Mask}
	}
	got := networksOf([]net.Addr{
		addr("192.0.2.7/24"), addr("192.0.2.8/24"), addr("127.0.0.1/8"), addr("169.254.1.1/16"),
		addr("10.0.0.1/8"), addr("2001:db8::1/64"), &net.IPAddr{IP: net.IPv4(1, 2, 3, 4)},
	})
	if len(got) != 1 || got[0] != (network{"192.0.2.0/24", 254}) {
		t.Errorf("got %v", got)
	}
	f := form{networks: []network{{"a", 1}, {"b", 2}, {"c", 3}, {"d", 4}}}
	if note := f.targetNote(); !strings.Contains(note, "a (1 address), b (2 addresses), c (3 addresses), 1 more.") {
		t.Errorf("note = %q", note)
	}
	if strings.Contains(form{}.targetNote(), "Empty") {
		t.Error("the note promises a network that does not exist")
	}
}

func TestNewHost(t *testing.T) {
	h := newHost(results.HostResult{IP: "192.0.2.3", Hostname: "a\x1b[31mb\n.", MAC: "00:11:32:aa:bb:cc", OpenPorts: []int{445, 22}})
	if h.name != "a[31mb" {
		t.Errorf("control characters reached the name: %q", h.name)
	}
	if h.vendor != "Synology" || h.sensitive != 1 || !slices.Equal(h.ports, []int{22, 445}) {
		t.Errorf("unexpected host: %+v", h)
	}
}

func TestMatches(t *testing.T) {
	h := newHost(lab[1])
	for query, want := range map[string]bool{
		"": true, "NAS": true, "192.0.2.3": true, "synology": true, "00-11": true, "ssh": true, "nas ssh": true,
		"nas http": false, "port:445": true, "port:44": false, "port:": true, "port:x": false, "!": true,
	} {
		if h.matches(query) != want {
			t.Errorf("matches(%q) = %v", query, !want)
		}
	}
	if newHost(lab[0]).matches("!") {
		t.Error("a host without sensitive services matches !")
	}
}

func TestSortHosts(t *testing.T) {
	var hosts []host
	for _, r := range lab {
		hosts = append(hosts, newHost(r))
	}
	for order, want := range map[sortOrder]string{
		sortAddress:   "192.0.2.3 192.0.2.9 192.0.2.20 192.0.2.100",
		sortName:      "192.0.2.9 192.0.2.3 192.0.2.20 192.0.2.100",
		sortPorts:     "192.0.2.3 192.0.2.20 192.0.2.9 192.0.2.100",
		sortSensitive: "192.0.2.3 192.0.2.9 192.0.2.20 192.0.2.100",
	} {
		sortHosts(hosts, order)
		var got []string
		for _, h := range hosts {
			got = append(got, h.ip)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("by %s: got %v, want %s", order, got, want)
		}
	}
}

func TestGroupServices(t *testing.T) {
	var hosts []host
	for _, r := range lab {
		hosts = append(hosts, newHost(r))
	}
	var got []int
	for _, s := range groupServices(hosts) {
		got = append(got, s.port)
	}
	if want := []int{139, 445, 5432, 22, 80, 443}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestScanWarning(t *testing.T) {
	r := &scanRun{events: make(chan events.Event, 1), result: make(chan error, 1)}
	r.events <- events.Event{Type: events.ScanWarning, Data: events.WarningData{Message: "adjusted"}}
	msg, ok := r.next().(warningMsg)
	if !ok || msg.text != "adjusted" {
		t.Errorf("got %#v", msg)
	}
}

// After a stop, the engine drops the results that it cannot hand over at once.
func TestStopKeepsResultsAlreadyFound(t *testing.T) {
	const found = 600
	sent := make(chan struct{})
	r := startScan(func(ctx context.Context, _ []string, _ profile.ScanProfile, ch chan<- events.Event) error {
		<-ctx.Done()
		defer close(sent)
		for range found {
			select {
			case ch <- events.Event{Type: events.HostDiscovered, Data: events.HostDiscoveredData{Host: lab[0]}}:
			default:
			}
		}
		return ctx.Err()
	}, nil, nil)
	r.cancel()
	<-sent
	got := 0
	for {
		if _, ok := r.next().(hostMsg); !ok {
			break
		}
		got++
	}
	if got != found {
		t.Errorf("got %d of %d results", got, found)
	}
}

// The real engine must run and stop without blocking.
func TestEngineScan(t *testing.T) {
	r := startScan(engineScan, []string{"127.0.0.1"}, []int{1})
	r.cancel()
	for {
		if _, ok := r.next().(doneMsg); ok {
			return
		}
	}
}
