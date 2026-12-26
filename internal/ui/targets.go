package ui

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/catnet-io/engine/pkg/coreerr"
	"github.com/catnet-io/engine/pkg/targets"
)

const autoTarget = "auto"

// network is a local network that an empty target scans.
type network struct {
	cidr      string
	addresses int
}

// parseTargets expands a list of addresses, CIDRs and ranges. An empty input means "auto", the
// networks this computer is connected to.
func parseTargets(input string) ([]string, error) {
	parts := splitList(input)
	if len(parts) == 0 {
		parts = []string{autoTarget}
	}
	seen := make(map[string]bool)
	var ips []string
	for _, part := range parts {
		expanded, err := targets.ParseRange(part)
		if err != nil {
			reason := strings.TrimPrefix(err.Error(), coreerr.ErrInvalidInput.Error()+": ")
			var parseErr *net.ParseError
			if errors.As(err, &parseErr) {
				reason = "invalid CIDR"
			}
			if strings.EqualFold(part, autoTarget) {
				return nil, errors.New(reason)
			}
			return nil, fmt.Errorf("%q: %s", part, reason)
		}
		for _, ip := range expanded {
			if !seen[ip] {
				seen[ip] = true
				ips = append(ips, ip)
			}
		}
	}
	return ips, nil
}

// localNetworks lists the networks that the engine scans for "auto".
func localNetworks() []network {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var addrs []net.Addr
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if a, err := iface.Addrs(); err == nil {
			addrs = append(addrs, a...)
		}
	}
	return networksOf(addrs)
}

func networksOf(addrs []net.Addr) []network {
	var out []network
	seen := make(map[string]bool)
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP.To4() == nil || ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() {
			continue
		}
		cidr := (&net.IPNet{IP: ipNet.IP.Mask(ipNet.Mask), Mask: ipNet.Mask}).String()
		ips, err := targets.ParseRange(cidr)
		if err != nil || seen[cidr] {
			continue
		}
		seen[cidr] = true
		out = append(out, network{cidr: cidr, addresses: len(ips)})
	}
	return out
}
