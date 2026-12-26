package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/results"
)

const maxPort = 65535

const (
	reasonClearText = "Sends data without encryption, including passwords."
	reasonRemote    = "Gives remote control of the host. Limit who can reach it."
	reasonFiles     = "Windows file sharing. Limit it to trusted networks."
	reasonData      = "Database or cache. It rarely needs to be reachable from the network."
	reasonDocker    = "Docker API without encryption. It can give full control of the host."
)

// sensitivePorts lists the services worth checking when they are reachable, and why. It is a
// hint about exposure, not a vulnerability test.
var sensitivePorts = map[int]string{
	21:    reasonClearText,
	23:    reasonClearText,
	139:   reasonFiles,
	445:   reasonFiles,
	1433:  reasonData,
	1521:  reasonData,
	2375:  reasonDocker,
	3306:  reasonData,
	3389:  reasonRemote,
	5432:  reasonData,
	5900:  reasonRemote,
	6379:  reasonData,
	9200:  reasonData,
	11211: reasonData,
	27017: reasonData,
}

// commonPorts are the TCP services of the "Common" choice.
var commonPorts = []int{
	21, 22, 23, 25, 53, 80, 110, 139, 143, 389, 443, 445, 465, 548, 587, 636, 853, 993, 995,
	1433, 1521, 1883, 2375, 3306, 3389, 5000, 5432, 5900, 6379, 8080, 8443, 9000, 9090, 9100,
	9200, 11211, 27017,
}

func quickPorts() []int {
	ports := slices.Clone(profile.DefaultProfile().DefaultPorts)
	slices.Sort(ports)
	return ports
}

func isSensitive(port int) bool {
	_, ok := sensitivePorts[port]
	return ok
}

// serviceName returns the usual service of a TCP port, or "" when there is none.
func serviceName(port int) string {
	switch port {
	case 139:
		return "NetBIOS"
	case 2375:
		return "Docker API"
	case 9100:
		return "Printer"
	}
	return results.WellKnownServiceName(port)
}

// portLabel is the short form used in lists, such as "22 SSH".
func portLabel(port int) string {
	return strings.TrimSpace(fmt.Sprintf("%d %s", port, serviceName(port)))
}

// parsePorts reads a list such as "22,80,8000-8100" and returns the ports in order, once each.
func parsePorts(input string) ([]int, error) {
	seen := make(map[int]bool)
	for _, part := range splitList(input) {
		first, last, isRange := strings.Cut(part, "-")
		start, err := parsePort(first)
		if err != nil {
			return nil, err
		}
		end := start
		if isRange {
			if end, err = parsePort(last); err != nil {
				return nil, err
			}
		}
		if start > end {
			return nil, fmt.Errorf("port range %q starts after it ends", part)
		}
		for p := start; p <= end; p++ {
			seen[p] = true
		}
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("type at least one port, such as 22,80,8000-8100")
	}
	ports := make([]int, 0, len(seen))
	for p := range seen {
		ports = append(ports, p)
	}
	slices.Sort(ports)
	return ports, nil
}

func parsePort(s string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || port < 1 || port > maxPort {
		return 0, fmt.Errorf("%q is not a port: use numbers from 1 to %d", s, maxPort)
	}
	return port, nil
}

// splitList splits on commas and spaces and drops empty parts.
func splitList(input string) []string {
	return strings.FieldsFunc(input, func(r rune) bool { return r == ',' || r == ' ' })
}

// joinPorts writes ports in a compact form, with ranges: "22, 80, 8000-8100".
func joinPorts(ports []int) string {
	var parts []string
	for i := 0; i < len(ports); {
		j := i
		for j+1 < len(ports) && ports[j+1] == ports[j]+1 {
			j++
		}
		if j-i >= 2 {
			parts = append(parts, fmt.Sprintf("%d-%d", ports[i], ports[j]))
		} else {
			for _, p := range ports[i : j+1] {
				parts = append(parts, strconv.Itoa(p))
			}
		}
		i = j + 1
	}
	return strings.Join(parts, ", ")
}
