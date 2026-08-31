package proc

import (
	"testing"
	"time"
)

func TestParseEtime(t *testing.T) {
	cases := map[string]time.Duration{
		"00:42":      42 * time.Second,
		"01:02:03":   time.Hour + 2*time.Minute + 3*time.Second,
		"3-04:05:06": 3*24*time.Hour + 4*time.Hour + 5*time.Minute + 6*time.Second,
	}
	for in, want := range cases {
		got, ok := parseEtime(in)
		if !ok || got != want {
			t.Fatalf("parseEtime(%q) = %v ok=%v, want %v", in, got, ok, want)
		}
	}
	if _, ok := parseEtime("garbage"); ok {
		t.Fatal("garbage should fail")
	}
}

func TestParsePSLine(t *testing.T) {
	line := "  412   1 Ss  01:02:03 /usr/sbin/sshd -D -e"
	pid, ppid, state, started, args, ok := parsePSLine(line)
	if !ok || pid != 412 || ppid != 1 || state != "Ss" || args != "/usr/sbin/sshd -D -e" {
		t.Fatalf("unexpected: %d %d %q %v %q %v", pid, ppid, state, started, args, ok)
	}
	if started == nil {
		t.Fatal("started should be set")
	}
}

func TestSplitAddrPort(t *testing.T) {
	a, p := splitAddrPort("127.0.0.1:8080")
	if a != "127.0.0.1" || p != 8080 {
		t.Fatalf("got %s %d", a, p)
	}
	a, p = splitAddrPort("[::1]:443")
	if a != "::1" || p != 443 {
		t.Fatalf("v6 got %s %d", a, p)
	}
	a, _ = splitAddrPort("*:80")
	if a != "0.0.0.0" {
		t.Fatalf("wildcard got %s", a)
	}
}

func TestParseNetstatANO(t *testing.T) {
	fixture := `
Active Connections
  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:8080           0.0.0.0:0              LISTENING       1234
  TCP    [::]:8080              [::]:0                 LISTENING       1234
  TCP    127.0.0.1:55320        127.0.0.1:8080         ESTABLISHED     999
  UDP    0.0.0.0:5353           *:*                                    4321
junk line
`
	got := ParseNetstatANO(fixture)
	if len(got[1234]) != 2 {
		t.Fatalf("pid 1234 bindings = %d, want 2", len(got[1234]))
	}
	if got[1234][0].State != "LISTENING" || got[1234][0].LocalPort != 8080 {
		t.Fatalf("bad tcp binding: %+v", got[1234][0])
	}
	if len(got[4321]) != 1 || got[4321][0].Proto != "udp" || got[4321][0].LocalPort != 5353 {
		t.Fatalf("bad udp binding: %+v", got[4321])
	}
	if _, exists := got[7]; exists {
		t.Fatal("junk line must be ignored")
	}
}

func TestParseLsofMachine(t *testing.T) {
	fixture := "p1234\ncsshd\nPTCP\ntIPv4\nn*:22 (LISTEN)\np5678\ncloginwindow\nPUDP\ntIPv6\nn[::1]:5353\n"
	recs := ParseLsofMachine(fixture)
	if len(recs) != 2 {
		t.Fatalf("records = %d, want 2", len(recs))
	}
	r := recs[0]
	if r.pid != 1234 || r.comm != "sshd" || len(r.bindings) != 1 {
		t.Fatalf("r0 = %+v", r)
	}
	b := r.bindings[0]
	if b.LocalPort != 22 || b.State != "LISTEN" || b.LocalAddr != "0.0.0.0" || b.Proto != "tcp" {
		t.Fatalf("binding = %+v", b)
	}
	b2 := recs[1].bindings[0]
	if b2.Proto != "udp6" || b2.LocalAddr != "::1" || b2.LocalPort != 5353 {
		t.Fatalf("udp6 binding = %+v", b2)
	}
}

func TestParseCIMTime(t *testing.T) {
	got, ok := parseCIMTime("20240518123045.123456+480")
	if !ok {
		t.Fatal("should parse")
	}
	if got.Year() != 2024 || got.Month() != time.May || got.Day() != 18 || got.Hour() != 12 {
		t.Fatalf("date wrong: %v", got)
	}
	if _, ok := parseCIMTime("short"); ok {
		t.Fatal("short input should fail")
	}
}

func TestParseCIMCSV(t *testing.T) {
	fixture := "ProcessId,ParentProcessId,Name,ExecutablePath,CommandLine,CreationDate\n" +
		"1234,1,svchost.exe,C:\\Windows\\svchost.exe,\"svchost.exe -k netsvcs\",20240518123045.000000+480\n"
	list := ParseCIMCSV(fixture)
	if len(list) != 1 {
		t.Fatalf("rows = %d", len(list))
	}
	p := list[0]
	if p.PID != 1234 || p.PPID != 1 || p.Name != "svchost.exe" || p.StartedAt == nil {
		t.Fatalf("row = %+v", p)
	}
}
