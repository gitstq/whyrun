//go:build linux

package proc

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gitstq/whyrun/internal/model"
)

type linuxInspector struct{}

func newDefaultInspector() Inspector { return &linuxInspector{} }

func (l *linuxInspector) Platform() string { return "linux/procfs" }

const userHZ = 100 // Linux scheduler clock tick rate (fixed by the kernel ABI)

// Processes builds the full process snapshot from /proc without shelling out.
func (l *linuxInspector) Processes() ([]*model.Process, error) {
	btime := readBtime()

	sockets, err := readProcNetSockets()
	if err != nil {
		return nil, err
	}
	inodeOwners := mapSocketInodesToPIDs()

	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("read /proc: %w", err)
	}
	var out []*model.Process
	for _, e := range entries {
		if !e.IsDir() || !isDigits(e.Name()) {
			continue
		}
		pid := atoi32(e.Name())
		if pid <= 0 {
			continue
		}
		base := filepath.Join("/proc", e.Name())
		p, err := readProcProcess(base, pid, btime)
		if err != nil {
			// Processes disappear between listing and reading; skip them.
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			continue
		}
		p.Container = readContainer(base)
		p.Ports = socketsForPID(pid, sockets, inodeOwners)
		out = append(out, p)
	}
	return out, nil
}

// FileOwners maps a path to processes that hold it open via /proc/PID/fd,
// plus those using it as exe / cwd / root.
func (l *linuxInspector) FileOwners(path string) ([]*model.Process, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		abs = resolved
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var owners []*model.Process
	for _, e := range entries {
		if !e.IsDir() || !isDigits(e.Name()) {
			continue
		}
		pid := atoi32(e.Name())
		base := filepath.Join("/proc", e.Name())
		matched := linkPointsAt(filepath.Join(base, "exe"), abs) ||
			linkPointsAt(filepath.Join(base, "cwd"), abs) ||
			linkPointsAt(filepath.Join(base, "root"), abs)
		var openFiles []string
		fds, _ := os.ReadDir(filepath.Join(base, "fd"))
		for _, fd := range fds {
			target, rlErr := os.Readlink(filepath.Join(base, "fd", fd.Name()))
			if rlErr != nil {
				continue
			}
			if samePath(target, abs) {
				matched = true
				openFiles = append(openFiles, target)
			}
		}
		if !matched {
			continue
		}
		p, perr := readProcProcess(base, pid, readBtime())
		if perr != nil {
			p = &model.Process{PID: pid}
		}
		p.OpenFiles = openFiles
		owners = append(owners, p)
	}
	return owners, nil
}

func samePath(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 == nil && err2 == nil {
		return ra == rb
	}
	return a == b
}

func linkPointsAt(link, target string) bool {
	dst, err := os.Readlink(link)
	if err != nil {
		return false
	}
	return samePath(dst, target)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// readProcProcess parses stat, cmdline, exe/cwd links and status.
func readProcProcess(base string, pid int32, btime int64) (*model.Process, error) {
	statBytes, err := os.ReadFile(filepath.Join(base, "stat"))
	if err != nil {
		return nil, err
	}
	name, ppid, state, startTicks := parseProcStat(string(statBytes))
	p := &model.Process{
		PID:   pid,
		PPID:  ppid,
		Name:  name,
		State: state,
	}
	if btime > 0 {
		secs := btime + int64(startTicks)/userHZ
		t := time.Unix(secs, 0)
		p.StartedAt = &t
	}
	if cmd := readNullSeparated(filepath.Join(base, "cmdline")); len(cmd) > 0 {
		p.Cmdline = cmd
	}
	if exe, err := os.Readlink(filepath.Join(base, "exe")); err == nil {
		p.Exe = exe
	}
	if cwd, err := os.Readlink(filepath.Join(base, "cwd")); err == nil {
		p.Cwd = cwd
	}
	p.User = readStatusUser(filepath.Join(base, "status"))
	return p, nil
}

var parenRe = regexp.MustCompile(`^\d+ \((.*)\) ([^)].*)$`)

// parseProcStat extracts comm, ppid, state and starttime (field 22, ticks).
// comm may itself contain spaces or parentheses, so split at the LAST ")".
func parseProcStat(line string) (name string, ppid int32, state string, startTicks int64) {
	line = strings.TrimRight(line, "\n")
	open := strings.IndexByte(line, '(')
	closeIdx := strings.LastIndexByte(line, ')')
	if open < 0 || closeIdx < 0 || closeIdx < open {
		return "", 0, "", 0
	}
	name = line[open+1 : closeIdx]
	rest := strings.Fields(line[closeIdx+1:])
	// rest[0]=state(field3) rest[1]=ppid(field4) ... starttime is field22 → rest[19]
	if len(rest) > 0 {
		state = rest[0]
	}
	if len(rest) > 1 {
		ppid = atoi32(rest[1])
	}
	if len(rest) > 19 {
		startTicks, _ = strconv.ParseInt(rest[19], 10, 64)
	}
	return name, ppid, state, startTicks
}

func readNullSeparated(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	s := strings.TrimRight(string(b), "\x00")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\x00")
}

// readStatusUser resolves the real UID to a user name.
func readStatusUser(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "Uid:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return ""
		}
		if u, err := user.LookupId(fields[1]); err == nil {
			return u.Username
		}
		return fields[1]
	}
	return ""
}

// readBtime returns boot time in Unix seconds from /proc/stat.
func readBtime() int64 {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "btime ") {
			v, _ := strconv.ParseInt(strings.Fields(line)[1], 10, 64)
			return v
		}
	}
	return 0
}

// ---- /proc/net/tcp parsing -------------------------------------------------

type rawSocket struct {
	localAddr  string
	localPort  int
	remoteAddr string
	state      string
	inode      string
	proto      string
}

var tcpStates = map[string]string{
	"01": "ESTABLISHED", "02": "SYN_SENT", "03": "SYN_RECV",
	"04": "FIN_WAIT1", "05": "FIN_WAIT2", "06": "TIME_WAIT",
	"07": "CLOSE", "08": "CLOSE_WAIT", "09": "LAST_ACK",
	"0A": "LISTEN", "0B": "CLOSING",
}

func readProcNetSockets() (map[string][]rawSocket, error) {
	out := map[string][]rawSocket{}
	for _, spec := range []struct{ file, proto string }{
		{"/proc/net/tcp", "tcp"}, {"/proc/net/tcp6", "tcp6"},
		{"/proc/net/udp", "udp"}, {"/proc/net/udp6", "udp6"},
	} {
		b, err := os.ReadFile(spec.file)
		if err != nil {
			continue // e.g. IPv6 disabled
		}
		lines := strings.Split(string(b), "\n")
		for i, ln := range lines {
			if i == 0 || strings.TrimSpace(ln) == "" {
				continue
			}
			f := strings.Fields(ln)
			if len(f) < 10 {
				continue
			}
			la, lp := parseHexEndpoint(f[1], strings.HasSuffix(spec.proto, "6"))
			ra, _ := parseHexEndpoint(f[2], strings.HasSuffix(spec.proto, "6"))
			state := ""
			if strings.HasPrefix(spec.proto, "tcp") {
				state = tcpStates[strings.ToUpper(f[3])]
			}
			inode := f[9]
			rs := rawSocket{
				proto: spec.proto, localAddr: la, localPort: lp,
				remoteAddr: ra, state: state, inode: inode,
			}
			out[inode] = append(out[inode], rs)
		}
	}
	return out, nil
}

// parseHexEndpoint decodes "0100007F:1F90" (v4) or a 32-hex v6 endpoint.
func parseHexEndpoint(field string, v6 bool) (string, int) {
	parts := strings.Split(field, ":")
	if len(parts) != 2 {
		return "", 0
	}
	port, _ := strconv.ParseInt(parts[1], 16, 32)
	raw, err := hex.DecodeString(parts[0])
	if err != nil {
		return "", int(port)
	}
	if !v6 {
		// /proc stores the 32-bit address in host byte order → reverse bytes.
		if len(raw) == 4 {
			return netip.AddrFrom4([4]byte{raw[3], raw[2], raw[1], raw[0]}).String(), int(port)
		}
	} else if len(raw) == 16 {
		// Four little-endian 32-bit words: reverse each 4-byte group.
		var fixed [16]byte
		for g := 0; g < 4; g++ {
			for b := 0; b < 4; b++ {
				fixed[g*4+b] = raw[g*4+3-b]
			}
		}
		return netip.AddrFrom16(fixed).Unmap().String(), int(port)
	}
	return "", int(port)
}

// mapSocketInodesToPIDs walks every /proc/PID/fd and records socket inode → PID.
func mapSocketInodesToPIDs() map[string]int32 {
	owners := map[string]int32{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return owners
	}
	for _, e := range entries {
		if !e.IsDir() || !isDigits(e.Name()) {
			continue
		}
		pid := atoi32(e.Name())
		fds, err := os.ReadDir(filepath.Join("/proc", e.Name(), "fd"))
		if err != nil {
			continue
		}
		for _, fd := range fds {
			target, err := os.Readlink(filepath.Join("/proc", e.Name(), "fd", fd.Name()))
			if err != nil {
				continue
			}
			if strings.HasPrefix(target, "socket:[") && strings.HasSuffix(target, "]") {
				inode := target[len("socket:[") : len(target)-1]
				if _, exists := owners[inode]; !exists {
					owners[inode] = pid
				}
			}
		}
	}
	return owners
}

func socketsForPID(pid int32, sockets map[string][]rawSocket, owners map[string]int32) []model.PortBinding {
	var out []model.PortBinding
	seen := map[string]bool{}
	for inode, owner := range owners {
		if owner != pid {
			continue
		}
		for _, rs := range sockets[inode] {
			b := model.PortBinding{
				Proto:      rs.proto,
				LocalAddr:  rs.localAddr,
				LocalPort:  rs.localPort,
				RemoteAddr: rs.remoteAddr,
				State:      rs.state,
				Inode:      inode,
			}
			if !seen[b.Key()] {
				seen[b.Key()] = true
				out = append(out, b)
			}
		}
	}
	return out
}

var (
	containerHexRe   = regexp.MustCompile(`[0-9a-f]{64}`)
	containerScopeRe = regexp.MustCompile(`(?:docker-|cri-containerd-|containerd-)?([0-9a-f]{12,64})(?:\.scope)?`)
)

// readContainer extracts a container ID from /proc/PID/cgroup when present.
func readContainer(base string) string {
	b, err := os.ReadFile(filepath.Join(base, "cgroup"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if id := containerFromLine(line); id != "" {
			return id
		}
	}
	return ""
}

// containerFromLine extracts a short container ID from one cgroup line.
func containerFromLine(line string) string {
	if m := containerHexRe.FindString(line); m != "" {
		return shortContainerID(m)
	}
	// kubepods / systemd cgroup paths may use scope suffixes with shorter ids.
	if i := strings.LastIndex(line, "/"); i >= 0 {
		tail := line[i+1:]
		if m := containerScopeRe.FindStringSubmatch(tail); m != nil && len(m[1]) >= 12 {
			return shortContainerID(m[1])
		}
	}
	return ""
}

func shortContainerID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
