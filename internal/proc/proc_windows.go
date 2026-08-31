//go:build windows

package proc

import (
	"errors"
	"strings"

	"github.com/gitstq/whyrun/internal/model"
)

type windowsInspector struct{}

func newDefaultInspector() Inspector { return &windowsInspector{} }

func (w *windowsInspector) Platform() string { return "windows/cim+netstat" }

// Processes prefers PowerShell + CIM (full metadata) and falls back to
// tasklist when PowerShell is unavailable or returns nothing.
func (w *windowsInspector) Processes() ([]*model.Process, error) {
	list := w.fromCIM()
	if len(list) == 0 {
		list = w.fromTasklist()
	}
	if len(list) == 0 {
		return nil, errors.New("unable to enumerate processes: PowerShell CIM and tasklist both returned no data")
	}
	bindings := map[int32][]model.PortBinding{}
	if out, err := runCmd("netstat", "-ano"); err == nil {
		bindings = ParseNetstatANO(out)
	}
	for _, p := range list {
		p.Ports = bindings[p.PID]
	}
	return list, nil
}

func (w *windowsInspector) fromCIM() []*model.Process {
	if !commandExists("powershell") && !commandExists("powershell.exe") {
		return nil
	}
	query := "Get-CimInstance Win32_Process | Select-Object ProcessId,ParentProcessId,Name,ExecutablePath,CommandLine,CreationDate | ConvertTo-Csv -NoTypeInformation"
	out, err := runCmd("powershell", "-NoProfile", "-NonInteractive", "-Command", query)
	if err != nil {
		return nil
	}
	return ParseCIMCSV(out)
}

func (w *windowsInspector) fromTasklist() []*model.Process {
	out, err := runCmd("tasklist", "/fo", "csv", "/nh")
	if err != nil {
		return nil
	}
	var list []*model.Process
	for _, line := range strings.Split(out, "\n") {
		fields := splitCSV(line)
		if len(fields) < 2 {
			continue
		}
		pid := atoi32(fields[1])
		if pid <= 0 {
			continue
		}
		list = append(list, &model.Process{PID: pid, Name: strings.TrimSuffix(fields[0], ".exe")})
	}
	return list
}

// FileOwners uses the built-in `openfiles` tool. It requires
// `openfiles /local on` followed by a reboot on stock Windows; when disabled we
// surface that hint instead of pretending success.
func (w *windowsInspector) FileOwners(path string) ([]*model.Process, error) {
	out, err := runCmd("openfiles", "/query", "/fo", "csv", "/nh")
	if err != nil || strings.Contains(out, "maintain objects list") {
		return nil, errors.New("file ownership lookup requires enabling 'openfiles /local on' (then reboot) on Windows")
	}
	var owners []*model.Process
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(strings.ToLower(line), strings.ToLower(path)) {
			continue
		}
		fields := splitCSV(line)
		if len(fields) >= 3 {
			owners = append(owners, &model.Process{Name: fields[1], OpenFiles: []string{path}})
		}
	}
	return owners, nil
}

// splitCSV is a minimal CSV splitter tolerant of quoted commas.
func splitCSV(line string) []string {
	var fields []string
	var cur strings.Builder
	inQuote := false
	line = strings.TrimSpace(line)
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '"':
			inQuote = !inQuote
		case c == ',' && !inQuote:
			fields = append(fields, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	fields = append(fields, cur.String())
	return fields
}
