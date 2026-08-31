//go:build linux

package proc

import (
	"testing"

	"github.com/gitstq/whyrun/internal/model"
)

func TestParseProcStatNormal(t *testing.T) {
	line := "1234 (nginx: worker) S 1 1234 1 0 -1 4194624 0 0 0 0 0 0 0 0 20 0 1 0 98765432 16384 1 18446744073709551615 1 1 0 0 0 0 0 0 0 0 0 0 17 0 0 0 0 0 0"
	name, ppid, state, start := parseProcStat(line)
	if name != "nginx: worker" || ppid != 1 || state != "S" || start != 98765432 {
		t.Fatalf("got name=%q ppid=%d state=%q start=%d", name, ppid, state, start)
	}
}

func TestParseProcStatWeirdComm(t *testing.T) {
	// comm containing spaces and parentheses is legal on Linux.
	line := "7 (a (b) c) R 5 7 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 555 0"
	name, ppid, state, start := parseProcStat(line)
	if name != "a (b) c" || ppid != 5 || state != "R" || start != 555 {
		t.Fatalf("weird comm: name=%q ppid=%d state=%q start=%d", name, ppid, state, start)
	}
}

func TestParseHexEndpointV4(t *testing.T) {
	// 0100007F little-endian = 127.0.0.1 ; 0x1F90 = 8080
	addr, port := parseHexEndpoint("0100007F:1F90", false)
	if addr != "127.0.0.1" || port != 8080 {
		t.Fatalf("got %s:%d", addr, port)
	}
}

func TestParseHexEndpointV6Loopback(t *testing.T) {
	// ::1 encoded in /proc/net/tcp6 as four LE words: 00000000 00000000 00000000 01000000
	addr, port := parseHexEndpoint("00000000000000000000000001000000:01BB", true)
	if addr != "::1" || port != 443 {
		t.Fatalf("got %s:%d", addr, port)
	}
}

func TestSocketsForPID(t *testing.T) {
	sockets := map[string][]rawSocket{
		"111": {{proto: "tcp", localAddr: "0.0.0.0", localPort: 80, state: "LISTEN", inode: "111"}},
		"222": {{proto: "tcp", localAddr: "127.0.0.1", localPort: 5432, state: "LISTEN", inode: "222"}},
	}
	owners := map[string]int32{"111": 10, "222": 20}
	got := socketsForPID(10, sockets, owners)
	if len(got) != 1 || got[0].LocalPort != 80 {
		t.Fatalf("got %+v", got)
	}
	var empty []model.PortBinding
	if out := socketsForPID(99, sockets, owners); len(out) != len(empty) {
		t.Fatalf("unknown pid should have no sockets")
	}
}

func TestReadContainerSynthetic(t *testing.T) {
	cases := map[string]string{
		"12:cpuset:/docker/abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789":              "abcdef012345",
		"0::/kubepods/burstable/pod1234/abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789": "abcdef012345",
		"0::/init.scope": "",
	}
	for line, want := range cases {
		got := containerFromLine(line)
		if got != want {
			t.Fatalf("line %q → %q, want %q", line, got, want)
		}
	}
}
