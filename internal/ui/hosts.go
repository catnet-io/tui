package ui

import (
	"cmp"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/catnet-io/engine/pkg/oui"
	"github.com/catnet-io/engine/pkg/results"
)

// host is a scan result prepared for display.
type host struct {
	addr      netip.Addr
	ip        string
	name      string
	mac       string
	vendor    string
	ports     []int
	sensitive int // number of open ports that are sensitive
}

func newHost(r results.HostResult) host {
	h := host{
		ip:     printable(r.IP),
		name:   strings.TrimSuffix(printable(r.Hostname), "."),
		mac:    printable(r.MAC),
		vendor: oui.Lookup(r.MAC),
		ports:  slices.Sorted(slices.Values(r.OpenPorts)),
	}
	h.addr, _ = netip.ParseAddr(r.IP)
	for _, p := range h.ports {
		if isSensitive(p) {
			h.sensitive++
		}
	}
	return h
}

// printable drops control characters. Names come from the network, and an escape sequence in one
// of them could otherwise reach the terminal.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s)
}

func (h host) device() results.DeviceInfo {
	return results.DeviceInfo{
		IP:        h.ip,
		IsAlive:   true,
		Hostname:  h.name,
		MAC:       h.mac,
		Vendor:    h.vendor,
		OpenPorts: append([]int{}, h.ports...),
	}
}

// matches reports whether the host has every term of the query. A term is part of the address,
// name, MAC, vendor or service name. "port:445" asks for an exact port, and "!" for hosts with
// sensitive services.
func (h host) matches(query string) bool {
	for _, term := range strings.Fields(strings.ToLower(query)) {
		if !h.matchesTerm(term) {
			return false
		}
	}
	return true
}

func (h host) matchesTerm(term string) bool {
	if term == "!" {
		return h.sensitive > 0
	}
	if value, ok := strings.CutPrefix(term, "port:"); ok {
		port, err := strconv.Atoi(value)
		return value == "" || err == nil && slices.Contains(h.ports, port)
	}
	for _, field := range []string{h.ip, h.name, h.mac, h.vendor} {
		if strings.Contains(strings.ToLower(field), term) {
			return true
		}
	}
	return slices.ContainsFunc(h.ports, func(p int) bool {
		return strings.Contains(strings.ToLower(serviceName(p)), term)
	})
}

type sortOrder int

const (
	sortAddress sortOrder = iota
	sortName
	sortPorts
	sortSensitive
	sortOrders // number of orders
)

func (o sortOrder) String() string {
	return [...]string{"address", "name", "open ports", "sensitive services"}[o]
}

func sortHosts(hosts []host, order sortOrder) {
	slices.SortStableFunc(hosts, func(a, b host) int {
		first := 0
		switch order {
		case sortName:
			// Hosts without a name go last.
			first = cmp.Or(compareBool(a.name == "", b.name == ""),
				strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)))
		case sortPorts:
			first = cmp.Compare(len(b.ports), len(a.ports))
		case sortSensitive:
			first = cmp.Compare(b.sensitive, a.sensitive)
		}
		return cmp.Or(first, a.addr.Compare(b.addr))
	})
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

// service is an open port and the hosts that have it.
type service struct {
	port  int
	hosts []host
}

// groupServices lists the open ports of hosts: sensitive ones first, then the most common.
func groupServices(hosts []host) []service {
	byPort := make(map[int][]host)
	for _, h := range hosts {
		for _, p := range h.ports {
			byPort[p] = append(byPort[p], h)
		}
	}
	services := make([]service, 0, len(byPort))
	for p, hs := range byPort {
		services = append(services, service{port: p, hosts: hs})
	}
	slices.SortFunc(services, func(a, b service) int {
		return cmp.Or(
			compareBool(!isSensitive(a.port), !isSensitive(b.port)),
			cmp.Compare(len(b.hosts), len(a.hosts)),
			cmp.Compare(a.port, b.port),
		)
	})
	return services
}
