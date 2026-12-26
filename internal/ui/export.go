package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/catnet-io/engine/pkg/exporter"
	"github.com/catnet-io/engine/pkg/results"
)

type exportedMsg struct {
	run   *scanRun
	path  string
	hosts int
	all   bool
	err   error
}

// exportJSON writes the same format as "catnet scan --format json", which marks the report of a
// scan that did not finish.
func exportJSON(report *results.ScanReport, incomplete bool) ([]byte, error) {
	return json.MarshalIndent(struct {
		*results.ScanReport
		Incomplete bool `json:"incomplete,omitempty"`
	}{report, incomplete}, "", "  ")
}

// exportCmd writes the report to a new file in dir.
func exportCmd(dir, format string, report *results.ScanReport, incomplete bool, now time.Time, done exportedMsg) tea.Cmd {
	return func() tea.Msg {
		var data []byte
		var err error
		if format == "csv" {
			data, err = exporter.ExportCSV(report)
		} else {
			data, err = exportJSON(report, incomplete)
		}
		if err == nil {
			done.path, err = writeNew(dir, "catnet-"+now.Format("20060102-150405"), format, data)
		}
		done.err = err
		return done
	}
}

// writeNew creates a file that did not exist, adding a number to the name when needed. Only the
// user can read it, because it describes their network.
func writeNew(dir, base, ext string, data []byte) (string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	for n := 1; ; n++ {
		name := base + "." + ext
		if n > 1 {
			name = fmt.Sprintf("%s-%d.%s", base, n, ext)
		}
		file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = file.Write(data)
		return filepath.Join(dir, name), errors.Join(err, file.Close())
	}
}
