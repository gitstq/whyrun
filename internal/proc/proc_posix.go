//go:build !linux && !windows

package proc

import (
	"strings"

	"github.com/gitstq/whyrun/internal/model"
)

// psInspector is used on macOS and the BSDs: it composes the process list from
// `ps` and socket ownership from `lsof`, both of which ship with the system.
type psInspector struct {
	platform string
}

func (p *psInspector) Platform() string { return p.platform }

func (p *psInspector) Processes() ([]*model.Process, error) {
	out, err := runCmd("ps", "-Axo", "pid,ppid,stat,etime,args")
	if err != nil {
		return nil, err
	}
	list := map[int32]*model.Process{}
	var order []int32
	for _, line := range strings.Split(out, "\n") {
		pid, ppid, state, started, args, ok := parsePSLine(line)
		if !ok || strings.Contains(line, "PID") && pid == 0 {
			continue
		}
		// Skip the ps header line ("  PID  PPID STAT ELAPSED ARGS").
		if strings.Contains(args, "PPID") {
			continue
		}
		proc := &model.Process{
			PID: pid, PPID: ppid, State: state, StartedAt: started,
			Cmdline: strings.Fields(args),
		}
		if len(proc.Cmdline) > 0 {
			proc.Name = baseExe(proc.Cmdline[0])
			proc.Exe = proc.Cmdline[0]
		}
		list[pid] = proc
		order = append(order, pid)
	}

	// Attach sockets via lsof when available; degrade gracefully otherwise.
	if commandExists("lsof") {
		if netOut, lerr := runCmd("lsof", "-nP", "-iTCP", "-iUDP", "-F", "pcPtn"); lerr == nil {
			for _, rec := range ParseLsofMachine(netOut) {
				if proc, ok := list[rec.pid]; ok {
					if proc.Name == "" {
						proc.Name = rec.comm
					}
					proc.Ports = append(proc.Ports, rec.bindings...)
				}
			}
		}
	}

	result := make([]*model.Process, 0, len(order))
	for _, pid := range order {
		result = append(result, list[pid])
	}
	return result, nil
}

func (p *psInspector) FileOwners(path string) ([]*model.Process, error) {
	if !commandExists("lsof") {
		return nil, errLsofMissing
	}
	out, err := runCmd("lsof", "-nP", "-F", "pc", "--", path)
	if err != nil {
		return nil, err
	}
	var owners []*model.Process
	for _, rec := range ParseLsofMachine(out) {
		owners = append(owners, &model.Process{PID: rec.pid, Name: rec.comm, OpenFiles: []string{path}})
	}
	return owners, nil
}

func baseExe(p string) string {
	if i := strings.LastIndexAny(p, "/\\"); i >= 0 {
		return p[i+1:]
	}
	return p
}
