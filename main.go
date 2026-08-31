// Command whyrun answers one question: "why is this running?".
//
// It traces a listening port, a PID, a process name or an open file back to
// the process that owns it and reconstructs the parent chain that launched it.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gitstq/whyrun/internal/model"
	"github.com/gitstq/whyrun/internal/proc"
)

// Build metadata, overridable via -ldflags "-X main.version=v1.0.0".
var (
	version = "dev"
	commit  = "unknown"
	buildAt = "unknown"
)

const usageText = `whyrun — trace a port / pid / name / file back to what started it

Usage:
  whyrun port <PORT> [--proto tcp|udp] [--json]
  whyrun pid  <PID>  [--json]
  whyrun name <REGEX> [--json]
  whyrun file <PATH> [--json]
  whyrun tree [PID] [--depth N] [--json]
  whyrun version
  whyrun help

Exit codes: 0 found · 1 not found · 2 usage error · 3 internal error
`

// Exit codes follow the sysexits-inspired convention documented above.
const (
	exitOK       = 0
	exitNotFound = 1
	exitUsage    = 2
	exitInternal = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return exitUsage
	}
	cmd := args[0]
	rest := args[1:]
	switch cmd {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return exitOK
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "whyrun %s (commit %s, built %s)\n", version, commit, buildAt)
		return exitOK
	case "port":
		return cmdPort(rest, stdout, stderr)
	case "pid":
		return cmdPID(rest, stdout, stderr)
	case "name":
		return cmdName(rest, stdout, stderr)
	case "file":
		return cmdFile(rest, stdout, stderr)
	case "tree":
		return cmdTree(rest, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", cmd, usageText)
		return exitUsage
	}
}

// commonFlags collects flags shared by every query subcommand.
type commonFlags struct {
	jsonOut bool
	proto   string
	depth   int
}

func bindCommon(fs *flag.FlagSet, c *commonFlags, withProto bool) {
	fs.BoolVar(&c.jsonOut, "json", false, "emit machine-readable JSON")
	if withProto {
		fs.StringVar(&c.proto, "proto", "", "restrict to tcp or udp")
	}
	fs.IntVar(&c.depth, "depth", 0, "maximum tree depth (0 = unlimited)")
}

func newEngine(stderr io.Writer) (*proc.Engine, int) {
	insp := proc.NewDefaultInspector()
	eng, err := proc.New(insp)
	if err != nil {
		fmt.Fprintf(stderr, "failed to snapshot processes: %v\n", err)
		return nil, exitInternal
	}
	return eng, exitOK
}

func cmdPort(args []string, stdout, stderr io.Writer) int {
	var c commonFlags
	fs := flag.NewFlagSet("port", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bindCommon(fs, &c, true)
	if code := parse(fs, args); code != exitOK {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "port requires exactly one PORT argument")
		return exitUsage
	}
	port, err := strconv.Atoi(fs.Arg(0))
	if err != nil || port < 1 || port > 65535 {
		fmt.Fprintf(stderr, "invalid port %q\n", fs.Arg(0))
		return exitUsage
	}
	eng, code := newEngine(stderr)
	if eng == nil {
		return code
	}
	owners := eng.ByPort(c.proto, port)
	if c.jsonOut {
		return emitJSON(stdout, stderr, report("port", fmt.Sprintf("%s:%d", orAny(c.proto, "*"), port), eng, owners), len(owners))
	}
	if len(owners) == 0 {
		fmt.Fprintf(stdout, "No process is bound to port %d.\n", port)
		printNotes(stdout, eng)
		return exitNotFound
	}
	fmt.Fprintf(stdout, "%s is held by %d process(es):\n\n", bold(fmt.Sprintf("Port %d", port)), len(owners))
	for _, p := range owners {
		printMatch(stdout, eng.Match(p))
	}
	printNotes(stdout, eng)
	return exitOK
}

func cmdPID(args []string, stdout, stderr io.Writer) int {
	var c commonFlags
	fs := flag.NewFlagSet("pid", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bindCommon(fs, &c, false)
	if code := parse(fs, args); code != exitOK {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "pid requires exactly one PID argument")
		return exitUsage
	}
	pidv, err := strconv.Atoi(fs.Arg(0))
	if err != nil || pidv <= 0 {
		fmt.Fprintf(stderr, "invalid PID %q\n", fs.Arg(0))
		return exitUsage
	}
	eng, code := newEngine(stderr)
	if eng == nil {
		return code
	}
	p, ok := eng.Get(int32(pidv))
	if c.jsonOut {
		var matches []*model.Match
		if ok {
			matches = []*model.Match{eng.Match(p)}
		}
		return emitJSON(stdout, stderr, report("pid", fs.Arg(0), eng, matchList(matches)), len(matches))
	}
	if !ok {
		fmt.Fprintf(stdout, "No visible process with PID %d (it may have exited or need elevated privileges).\n", pidv)
		printNotes(stdout, eng)
		return exitNotFound
	}
	printMatch(stdout, eng.Match(p))
	printNotes(stdout, eng)
	return exitOK
}

func cmdName(args []string, stdout, stderr io.Writer) int {
	var c commonFlags
	fs := flag.NewFlagSet("name", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bindCommon(fs, &c, false)
	if code := parse(fs, args); code != exitOK {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "name requires exactly one REGEX argument")
		return exitUsage
	}
	eng, code := newEngine(stderr)
	if eng == nil {
		return code
	}
	matches, err := eng.ByName(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "invalid regex: %v\n", err)
		return exitUsage
	}
	if c.jsonOut {
		ms := make([]*model.Process, len(matches))
		copy(ms, matches)
		return emitJSON(stdout, stderr, report("name", fs.Arg(0), eng, ms), len(ms))
	}
	if len(matches) == 0 {
		fmt.Fprintf(stdout, "No process matches %q.\n", fs.Arg(0))
		return exitNotFound
	}
	fmt.Fprintf(stdout, "%s match(es) for %q:\n\n", bold(strconv.Itoa(len(matches))), fs.Arg(0))
	for _, p := range matches {
		fmt.Fprintf(stdout, "  %s  ppid=%d  %s\n", cyan("%-7d", p.PID), p.PPID, truncate(p.CommandLine(), 100))
		if len(p.Ports) > 0 {
			fmt.Fprintf(stdout, "           ports: %s\n", formatPorts(p.Ports))
		}
	}
	return exitOK
}

func cmdFile(args []string, stdout, stderr io.Writer) int {
	var c commonFlags
	fs := flag.NewFlagSet("file", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bindCommon(fs, &c, false)
	if code := parse(fs, args); code != exitOK {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "file requires exactly one PATH argument")
		return exitUsage
	}
	eng, code := newEngine(stderr)
	if eng == nil {
		return code
	}
	owners, err := eng.FileOwners(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "file lookup failed: %v\n", err)
		return exitInternal
	}
	if c.jsonOut {
		return emitJSON(stdout, stderr, report("file", fs.Arg(0), eng, owners), len(owners))
	}
	if len(owners) == 0 {
		fmt.Fprintf(stdout, "No process currently has %q open.\n", fs.Arg(0))
		printNotes(stdout, eng)
		return exitNotFound
	}
	fmt.Fprintf(stdout, "%s is open by %d process(es):\n\n", bold(fs.Arg(0)), len(owners))
	for _, p := range owners {
		printMatch(stdout, eng.Match(p))
	}
	return exitOK
}

func cmdTree(args []string, stdout, stderr io.Writer) int {
	var c commonFlags
	fs := flag.NewFlagSet("tree", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bindCommon(fs, &c, false)
	if code := parse(fs, args); code != exitOK {
		return code
	}
	eng, code := newEngine(stderr)
	if eng == nil {
		return code
	}
	children := eng.Children()
	if c.jsonOut {
		var roots []*model.Process
		if fs.NArg() == 1 {
			pidv, err := strconv.Atoi(fs.Arg(0))
			if err != nil {
				fmt.Fprintf(stderr, "invalid PID %q\n", fs.Arg(0))
				return exitUsage
			}
			root, ok := eng.Get(int32(pidv))
			if !ok {
				return emitJSON(stdout, stderr, report("tree", fs.Arg(0), eng, nil), 0)
			}
			roots = []*model.Process{root}
		} else {
			roots = eng.Roots()
		}
		nodes := make([]treeNode, 0, len(roots))
		for _, r := range roots {
			nodes = append(nodes, buildTree(r, children, c.depth, 0))
		}
		return writeJSON(stdout, stderr, nodes)
	}
	if fs.NArg() == 1 {
		pidv, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "invalid PID %q\n", fs.Arg(0))
			return exitUsage
		}
		root, ok := eng.Get(int32(pidv))
		if !ok {
			fmt.Fprintf(stdout, "No visible process with PID %d.\n", pidv)
			return exitNotFound
		}
		drawTree(stdout, root, children, "", c.depth, 0)
		return exitOK
	}
	for _, r := range eng.Roots() {
		drawTree(stdout, r, children, "", c.depth, 0)
	}
	return exitOK
}

// ---- rendering -------------------------------------------------------------

func printMatch(w io.Writer, m *model.Match) {
	p := m.Process
	header := fmt.Sprintf("PID %d · %s", p.PID, p.Name)
	if p.Container != "" {
		header += yellow(" [container " + p.Container + "]")
	}
	fmt.Fprintln(w, bold(header))
	row(w, "cmdline", p.CommandLine())
	row(w, "exe", p.Exe)
	row(w, "cwd", p.Cwd)
	row(w, "state", p.State)
	row(w, "user", p.User)
	if p.StartedAt != nil {
		row(w, "started", p.StartedAt.Format("2006-01-02 15:04:05")+" ("+time.Since(*p.StartedAt).Round(time.Second).String()+" ago)")
	}
	if len(p.Ports) > 0 {
		row(w, "ports", formatPorts(p.Ports))
	}
	if len(p.OpenFiles) > 0 {
		row(w, "open files", strings.Join(uniq(p.OpenFiles), ", "))
	}
	if len(m.Ancestry) > 1 {
		var chain []string
		for i := len(m.Ancestry) - 1; i >= 0; i-- {
			a := m.Ancestry[i]
			chain = append(chain, cyan("%d", a.PID)+" "+a.Name)
		}
		row(w, "launched by", strings.Join(chain, dim(" → ")))
	}
	fmt.Fprintln(w)
}

func row(w io.Writer, label, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	fmt.Fprintf(w, "  %-11s %s\n", dim(label+":"), value)
}

func printNotes(w io.Writer, eng *proc.Engine) {
	for _, n := range eng.Notes() {
		fmt.Fprintln(w, yellow("note: "+n))
	}
}

func formatPorts(bs []model.PortBinding) string {
	var parts []string
	for _, b := range bs {
		s := fmt.Sprintf("%s://%s:%d", b.Proto, b.LocalAddr, b.LocalPort)
		if b.State != "" {
			s += " (" + b.State + ")"
		}
		parts = append(parts, s)
	}
	sort.Strings(parts)
	return strings.Join(uniq(parts), ", ")
}

// treeNode is the JSON shape for the tree command.
type treeNode struct {
	PID      int32               `json:"pid"`
	PPID     int32               `json:"ppid"`
	Name     string              `json:"name"`
	Cmdline  string              `json:"cmdline"`
	Ports    []model.PortBinding `json:"ports,omitempty"`
	Children []treeNode          `json:"children,omitempty"`
}

func buildTree(p *model.Process, children map[int32][]*model.Process, maxDepth, depth int) treeNode {
	n := treeNode{PID: p.PID, PPID: p.PPID, Name: p.Name, Cmdline: p.CommandLine(), Ports: p.Ports}
	if maxDepth > 0 && depth+1 >= maxDepth {
		return n
	}
	for _, ch := range children[p.PID] {
		n.Children = append(n.Children, buildTree(ch, children, maxDepth, depth+1))
	}
	return n
}

func drawTree(w io.Writer, p *model.Process, children map[int32][]*model.Process, prefix string, maxDepth, depth int) {
	fmt.Fprintf(w, "%s%s\n", prefix+cyan("%d", p.PID)+" ", p.Name)
	if maxDepth > 0 && depth+1 >= maxDepth {
		return
	}
	kids := children[p.PID]
	for i, ch := range kids {
		last := i == len(kids)-1
		branch := "├── "
		next := prefix + "│   "
		if last {
			branch = "└── "
			next = prefix + "    "
		}
		// Prefix is drawn by recursion via child label indentation.
		drawTreeNode(w, ch, children, prefix+branch, next, maxDepth, depth+1)
	}
}

func drawTreeNode(w io.Writer, p *model.Process, children map[int32][]*model.Process, label, nextPrefix string, maxDepth, depth int) {
	fmt.Fprintf(w, "%s%s %s\n", label, cyan("%d", p.PID), p.Name)
	if maxDepth > 0 && depth+1 >= maxDepth {
		return
	}
	kids := children[p.PID]
	for i, ch := range kids {
		last := i == len(kids)-1
		branch := "├── "
		nnext := nextPrefix + "│   "
		if last {
			branch = "└── "
			nnext = nextPrefix + "    "
		}
		drawTreeNode(w, ch, children, nextPrefix+branch, nnext, maxDepth, depth+1)
	}
}

// ---- helpers ---------------------------------------------------------------

func parse(fs *flag.FlagSet, args []string) int {
	if err := fs.Parse(normalizeArgs(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	return exitOK
}

// normalizeArgs moves flags ahead of positional arguments so that both
// "whyrun port 8080 --json" and "whyrun port --json 8080" work.
func normalizeArgs(args []string) []string {
	takesValue := map[string]bool{"proto": true, "depth": true}
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			key := strings.TrimLeft(a, "-")
			flags = append(flags, a)
			if !strings.Contains(key, "=") && takesValue[key] && i+1 < len(args) &&
				!strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func report(kind, query string, eng *proc.Engine, ps []*model.Process) model.TraceReport {
	r := model.TraceReport{
		Kind: kind, Query: query, GeneratedAt: time.Now().UTC(),
		Notes: eng.Notes(),
	}
	for _, p := range ps {
		r.Matches = append(r.Matches, eng.Match(p))
	}
	return r
}

func matchList(ms []*model.Match) []*model.Process {
	var out []*model.Process
	for _, m := range ms {
		out = append(out, m.Process)
	}
	return out
}

func emitJSON(stdout, stderr io.Writer, v any, found int) int {
	if code := writeJSON(stdout, stderr, v); code != exitOK {
		return code
	}
	if found == 0 {
		return exitNotFound
	}
	return exitOK
}

func writeJSON(w io.Writer, stderr io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(stderr, "failed to encode JSON: %v\n", err)
		return exitInternal
	}
	return exitOK
}

func orAny(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
