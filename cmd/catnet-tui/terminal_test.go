package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/cvt"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/xpty"
)

const runMainEnv = "CATNET_TUI_TEST_RUN_MAIN"

// TestMain lets the test binary act as the program itself, so that the terminal test runs the
// real main without a separate build.
func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// TestInATerminal uses the program as a person does, in a real terminal of each system (ConPTY
// on Windows): it scans this computer, moves between views, exports, and quits.
func TestInATerminal(t *testing.T) {
	const width, height = 110, 30

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	port := fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)

	pty, err := xpty.NewPty(width, height)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// The command is this test binary, without outside input.
	// nosemgrep: go_subproc_rule-subproc, go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	cmd := exec.CommandContext(ctx, executable, "-p", port, "127.0.0.1") // #nosec G204 -- this test binary
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), runMainEnv+"=1", "TERM=xterm-256color")
	if err := pty.Start(cmd); err != nil {
		t.Fatal(err)
	}

	screen := cvt.NewSafeEmulator(width, height)
	go func() { _, _ = io.Copy(screen, pty) }()
	go func() { _, _ = io.Copy(pty, screen) }() // answers to the questions of the program
	text := func() string { return ansi.Strip(screen.Render()) }
	waitFor := func(wants ...string) {
		t.Helper()
		missing := ""
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			missing = ""
			for _, want := range wants {
				if !strings.Contains(text(), want) {
					missing = want
				}
			}
			if missing == "" {
				return
			}
		}
		cancel()
		t.Fatalf("the screen does not show %q:\n%s", missing, text())
	}
	press := func(keys string) {
		t.Helper()
		if _, err := pty.Write([]byte(keys)); err != nil {
			t.Fatal(err)
		}
	}

	waitFor("CatNet", "Done", "Hosts 1", "127.0.0.1", port, "1 of 1 tested", "? help")
	t.Logf("screen after the scan:\n%s", text())
	press("\t")
	waitFor("Open on 1 host")
	press("\t/zzz")
	waitFor("No host matches the filter.")
	press("\x1b")
	waitFor("1 of 1 tested")
	press("e")
	waitFor("Export 1 host as")
	press("j")
	waitFor("Exported 1 host to")
	if files, _ := filepath.Glob(filepath.Join(dir, "catnet-*.json")); len(files) != 1 {
		t.Errorf("exported files: %v", files)
	}
	press("q")
	if err := xpty.WaitProcess(ctx, cmd); err != nil {
		t.Errorf("the program did not close cleanly: %v\n%s", err, text())
	}
	_ = pty.Close()
}
