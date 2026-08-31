package proc

import (
	"encoding/csv"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gitstq/whyrun/internal/model"
)

// runCmd executes a command and returns its combined stdout, tolerating a
// non-zero exit (some tools return 1 when nothing matches).
func runCmd(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		// exec.Error / ErrNotFound should propagate; a non-zero exit with output
		// still carries parseable data.
		if _, ok := err.(*exec.ExitError); !ok {
			return string(out), err
		}
	}
	return string(out), nil
}

// commandExists reports whether name is resolvable on PATH.
func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// atoi32 parses an int32, returning 0 on failure.
func atoi32(s string) int32 {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return int32(v)
}

// parseEtime converts a POSIX ps etime value [[dd-]hh:]mm:ss into a duration.
func parseEtime(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	days := 0
	if i := strings.Index(s, "-"); i >= 0 {
		d, err := strconv.Atoi(s[:i])
		if err != nil {
			return 0, false
		}
		days = d
		s = s[i+1:]
	}
	parts := strings.Split(s, ":")
	var nums []int
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return 0, false
		}
		nums = append(nums, n)
	}
	var secs int
	switch len(nums) {
	case 2: // mm:ss
		secs = nums[0]*60 + nums[1]
	case 3: // hh:mm:ss
		secs = nums[0]*3600 + nums[1]*60 + nums[2]
	default:
		return 0, false
	}
	secs += days * 86400
	return time.Duration(secs) * time.Second, true
}

// parsePSLine parses a single `ps -o pid,ppid,stat,etime,args` line where the
// first four whitespace fields are fixed and the remainder is the full args.
func parsePSLine(line string) (pid, ppid int32, state string, started *time.Time, args string, ok bool) {
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return 0, 0, "", nil, "", false
	}
	pid = atoi32(fields[0])
	ppid = atoi32(fields[1])
	state = fields[2]
	if d, yes := parseEtime(fields[3]); yes {
		t := time.Now().Add(-d)
		started = &t
	}
	args = strings.TrimSpace(strings.Join(fields[4:], " "))
	return pid, ppid, state, started, args, pid > 0
}

// splitAddrPort splits "127.0.0.1:8080" / "[::1]:8080" / "*:8080".
func splitAddrPort(endpoint string) (addr string, port int) {
	// Bracketed IPv6 form: [::1]:443
	if strings.HasPrefix(endpoint, "[") {
		closeB := strings.Index(endpoint, "]")
		if closeB < 0 {
			return endpoint, 0
		}
		addr = endpoint[1:closeB]
		rest := endpoint[closeB+1:]
		if strings.HasPrefix(rest, ":") {
			port, _ = strconv.Atoi(rest[1:])
		}
		return addr, port
	}
	if i := strings.LastIndex(endpoint, ":"); i >= 0 {
		addr = endpoint[:i]
		port, _ = strconv.Atoi(endpoint[i+1:])
		if addr == "*" {
			addr = "0.0.0.0"
		}
		return addr, port
	}
	return endpoint, 0
}

// ParseNetstatANO parses Windows `netstat -ano` output. It returns bindings
// keyed by owning PID. Exposed for unit testing with captured fixtures.
func ParseNetstatANO(text string) map[int32][]model.PortBinding {
	out := map[int32][]model.PortBinding{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		proto := strings.ToLower(fields[0])
		if proto != "tcp" && proto != "tcp6" && proto != "udp" && proto != "udp6" {
			continue
		}
		// TCP: Proto Local Foreign State PID ; UDP: Proto Local Foreign PID
		var local, state string
		var pid int32
		if strings.HasPrefix(proto, "tcp") {
			if len(fields) < 5 {
				continue
			}
			local, state = fields[1], strings.ToUpper(fields[3])
			pid = atoi32(fields[4])
		} else {
			local = fields[1]
			state = ""
			pid = atoi32(fields[3])
		}
		if pid <= 0 {
			continue
		}
		addr, port := splitAddrPort(local)
		if port == 0 {
			continue
		}
		out[pid] = append(out[pid], model.PortBinding{
			Proto: proto, LocalAddr: addr, LocalPort: port, State: state,
		})
	}
	return out
}

// lsofRecord is one parsed lsof machine-readable block.
type lsofRecord struct {
	pid      int32
	comm     string
	bindings []model.PortBinding
}

// ParseLsofMachine parses `lsof -nP -F pcPtn` style output. Field prefixes:
// p=PID, c=command, P=protocol, t=socket type, n=endpoint (may carry state).
func ParseLsofMachine(text string) []lsofRecord {
	var recs []lsofRecord
	var cur *lsofRecord
	var pendingProto, pendingType string
	flush := func() {
		if cur != nil && cur.pid > 0 {
			recs = append(recs, *cur)
		}
	}
	for _, raw := range strings.Split(text, "\n") {
		if raw == "" {
			continue
		}
		tag, val := raw[0], raw[1:]
		switch tag {
		case 'p':
			flush()
			cur = &lsofRecord{pid: atoi32(val)}
			pendingProto, pendingType = "", ""
		case 'c':
			if cur != nil {
				cur.comm = val
			}
		case 'P':
			pendingProto = strings.ToLower(val)
		case 't':
			pendingType = val
		case 'n':
			if cur == nil {
				continue
			}
			state := ""
			endpoint := val
			if i := strings.LastIndex(val, "("); i >= 0 && strings.HasSuffix(val, ")") {
				state = strings.ToUpper(val[i+1 : len(val)-1])
				endpoint = strings.TrimSpace(val[:i])
			}
			addr, port := splitAddrPort(endpoint)
			if port == 0 {
				continue
			}
			proto := pendingProto
			if strings.Contains(strings.ToLower(pendingType), "6") {
				proto += "6"
			}
			cur.bindings = append(cur.bindings, model.PortBinding{
				Proto: proto, LocalAddr: addr, LocalPort: port, State: state,
			})
		}
	}
	flush()
	return recs
}

// ParseCIMCSV parses CSV produced by Get-CimInstance Win32_Process (columns
// ProcessId,ParentProcessId,Name,ExecutablePath,CommandLine,CreationDate).
func ParseCIMCSV(text string) []*model.Process {
	rd := csv.NewReader(strings.NewReader(text))
	rd.FieldsPerRecord = -1
	rows, err := rd.ReadAll()
	if err != nil || len(rows) < 2 {
		return nil
	}
	header := rows[0]
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.TrimSpace(strings.ToLower(h))] = i
	}
	get := func(row []string, key string) string {
		if i, ok := idx[key]; ok && i < len(row) {
			return row[i]
		}
		return ""
	}
	var out []*model.Process
	for _, row := range rows[1:] {
		pid := atoi32(get(row, "processid"))
		if pid <= 0 {
			continue
		}
		p := &model.Process{
			PID:  pid,
			PPID: atoi32(get(row, "parentprocessid")),
			Name: get(row, "name"),
			Exe:  get(row, "executablepath"),
		}
		if cmd := get(row, "commandline"); cmd != "" {
			p.Cmdline = strings.Fields(cmd)
		}
		if t, ok := parseCIMTime(get(row, "creationdate")); ok {
			p.StartedAt = &t
		}
		out = append(out, p)
	}
	return out
}

// parseCIMTime parses a CIM/WMI datetime such as 20240518123045.123456+480.
func parseCIMTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 14 {
		return time.Time{}, false
	}
	// yyyyMMddHHmmss up to the dot/timezone.
	core := s[:14]
	tzOffset := 0
	if i := strings.IndexAny(s, "+-"); i >= 0 && i+1 <= len(s) {
		if n, err := strconv.Atoi(strings.SplitN(s[i+1:], ".", 2)[0]); err == nil {
			tzOffset = n
			if s[i] == '-' {
				tzOffset = -tzOffset
			}
		}
	}
	t, err := time.Parse("20060102150405", core)
	if err != nil {
		return time.Time{}, false
	}
	// The wall-clock fields are expressed in the CIM offset zone; rebuild the
	// instant with that location instead of shifting UTC.
	loc := time.FixedZone("CIM", tzOffset*60)
	t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, loc)
	return t, true
}
