// Package proc provides a cross-platform process / port / file inspection engine.
package proc

import (
	"regexp"
	"sort"
	"strings"

	"github.com/gitstq/whyrun/internal/model"
)

// Inspector is implemented per operating system behind build tags.
type Inspector interface {
	// Processes returns a snapshot of every visible process, with socket
	// bindings already attached when they can be resolved.
	Processes() ([]*model.Process, error)
	// FileOwners returns the processes that currently have path open.
	FileOwners(path string) ([]*model.Process, error)
	// Platform returns a free-form platform description, e.g. "linux/procfs".
	Platform() string
}

// Engine holds a process snapshot and answers tracing questions on it.
type Engine struct {
	insp  Inspector
	byPID map[int32]*model.Process
	list  []*model.Process
	notes []string
}

// New builds an engine over a fresh snapshot taken from insp.
func New(insp Inspector) (*Engine, error) {
	list, err := insp.Processes()
	if err != nil {
		return nil, err
	}
	e := &Engine{insp: insp, list: list, byPID: make(map[int32]*model.Process, len(list))}
	for _, p := range list {
		e.byPID[p.PID] = p
	}
	return e, nil
}

// Notes returns non-fatal platform caveats collected while snapshotting.
func (e *Engine) Notes() []string  { return e.notes }
func (e *Engine) addNote(n string) { e.notes = append(e.notes, n) }

// Platform returns the underlying inspector platform label.
func (e *Engine) Platform() string { return e.insp.Platform() }

// All returns every process sorted by PID.
func (e *Engine) All() []*model.Process {
	out := make([]*model.Process, len(e.list))
	copy(out, e.list)
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// Get returns a process by PID.
func (e *Engine) Get(pid int32) (*model.Process, bool) {
	p, ok := e.byPID[pid]
	return p, ok
}

// Ancestry walks parent links from pid up to the oldest visible ancestor.
// The returned slice starts with the queried process and ends at the root.
func (e *Engine) Ancestry(pid int32) []*model.Process {
	seen := map[int32]bool{}
	var chain []*model.Process
	for cur, ok := e.byPID[pid]; ok && !seen[cur.PID]; cur, ok = e.byPID[cur.PPID] {
		chain = append(chain, cur)
		seen[cur.PID] = true
		if cur.PPID == 0 || cur.PPID == cur.PID {
			break
		}
	}
	return chain
}

// Children maps every parent PID to its direct children.
func (e *Engine) Children() map[int32][]*model.Process {
	children := make(map[int32][]*model.Process)
	for _, p := range e.list {
		children[p.PPID] = append(children[p.PPID], p)
	}
	for k := range children {
		v := children[k]
		sort.Slice(v, func(i, j int) bool { return v[i].PID < v[j].PID })
	}
	return children
}

// Roots returns processes whose parent is absent from the snapshot (PID 0/1 or
// orphaned), sorted by PID.
func (e *Engine) Roots() []*model.Process {
	var roots []*model.Process
	for _, p := range e.list {
		if p.PPID == 0 {
			roots = append(roots, p)
			continue
		}
		if _, ok := e.byPID[p.PPID]; !ok {
			roots = append(roots, p)
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].PID < roots[j].PID })
	return roots
}

// ByPort returns processes bound to the given port, optionally filtered by
// protocol ("tcp" / "udp", case-insensitive). An empty proto matches all.
func (e *Engine) ByPort(proto string, port int) []*model.Process {
	proto = strings.ToLower(strings.TrimSpace(proto))
	var out []*model.Process
	for _, p := range e.list {
		for _, b := range p.Ports {
			if b.LocalPort != port {
				continue
			}
			if proto != "" && !strings.HasPrefix(strings.ToLower(b.Proto), proto) {
				continue
			}
			out = append(out, p)
			break
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// ByName matches a regular expression against process name, executable and
// command line. An invalid pattern surfaces as an error.
func (e *Engine) ByName(pattern string) ([]*model.Process, error) {
	re, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		return nil, err
	}
	var out []*model.Process
	for _, p := range e.list {
		hay := p.Name + " " + p.Exe + " " + p.CommandLine()
		if re.MatchString(hay) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out, nil
}

// Match wraps a process together with its ancestry chain.
func (e *Engine) Match(p *model.Process) *model.Match {
	return &model.Match{Process: p, Ancestry: e.Ancestry(p.PID)}
}

// FileOwners delegates to the platform inspector and enriches results.
func (e *Engine) FileOwners(path string) ([]*model.Process, error) {
	owners, err := e.insp.FileOwners(path)
	if err != nil {
		return nil, err
	}
	// Re-attach full snapshot data where the platform layer only returned PIDs.
	for i, o := range owners {
		if full, ok := e.byPID[o.PID]; ok {
			owners[i] = full
		}
	}
	return owners, nil
}
