// Command catnet-tui finds the hosts of a network and shows them in the terminal.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/catnet-io/tui/internal/ui"
)

const usage = `Usage: catnet-tui [-p ports] [target ...]

Without a target, opens the form to choose one.
A target is an address, a CIDR, a range such as 192.168.1.1-50, or auto.

  -p ports   ports to test, such as 22,80,8000-8100
  -version   print the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, func(m tea.Model) error {
		_, err := tea.NewProgram(m).Run()
		return err
	}))
}

// run returns the exit code: 1 when the interface fails, 2 when the arguments are wrong.
func run(args []string, stdout, stderr io.Writer, start func(tea.Model) error) int {
	flags := flag.NewFlagSet("catnet-tui", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	ports := flags.String("p", "", "")
	version := flags.Bool("version", false, "")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Fprintln(stdout, "catnet-tui", buildVersion())
		return 0
	}
	model, err := ui.New(ui.Options{Target: strings.Join(flags.Args(), ","), Ports: *ports})
	if err != nil {
		fmt.Fprintln(stderr, "catnet-tui:", err)
		return 2
	}
	if err := start(model); err != nil {
		fmt.Fprintln(stderr, "catnet-tui:", err)
		return 1
	}
	return 0
}

func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
