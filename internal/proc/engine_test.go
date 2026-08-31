package proc

import (
	"testing"

	"github.com/gitstq/whyrun/internal/model"
)

// fakeInspector returns an in-memory process set for deterministic engine tests.
type fakeInspector struct {
	list     []*model.Process
	filePIDs []int32
}

func (f *fakeInspector) Processes() ([]*model.Process, error) { return f.list, nil }
func (f *fakeInspector) Platform() string                     { return "fake" }
func (f *fakeInspector) FileOwners(path string) ([]*model.Process, error) {
	out := []*model.Process{}
	for _, pid := range f.filePIDs {
		out = append(out, &model.Process{PID: pid})
	}
	return out, nil
}

func sampleEngine(t *testing.T) *Engine {
	t.Helper()
	list := []*model.Process{
		{PID: 1, PPID: 0, Name: "systemd"},
		{PID: 100, PPID: 1, Name: "sshd", Ports: []model.PortBinding{
			{Proto: "tcp", LocalAddr: "0.0.0.0", LocalPort: 22, State: "LISTEN"},
		}},
		{PID: 200, PPID: 100, Name: "bash"},
		{PID: 201, PPID: 200, Name: "nginx", Cmdline: []string{"nginx", "-g", "daemon off;"}, Ports: []model.PortBinding{
			{Proto: "tcp", LocalAddr: "0.0.0.0", LocalPort: 8080, State: "LISTEN"},
			{Proto: "tcp6", LocalAddr: "::", LocalPort: 8080, State: "LISTEN"},
		}},
		{PID: 300, PPID: 999, Name: "orphaned"}, // parent absent from snapshot
	}
	eng, err := New(&fakeInspector{list: list, filePIDs: []int32{201}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return eng
}

func TestAncestry(t *testing.T) {
	eng := sampleEngine(t)
	chain := eng.Ancestry(201)
	gotPIDs := []int32{}
	for _, p := range chain {
		gotPIDs = append(gotPIDs, p.PID)
	}
	want := []int32{201, 200, 100, 1}
	if len(gotPIDs) != len(want) {
		t.Fatalf("ancestry = %v, want %v", gotPIDs, want)
	}
	for i := range want {
		if gotPIDs[i] != want[i] {
			t.Fatalf("ancestry[%d] = %d, want %d (full %v)", i, gotPIDs[i], want[i], gotPIDs)
		}
	}
}

func TestAncestryCycleSafe(t *testing.T) {
	list := []*model.Process{
		{PID: 1, PPID: 2, Name: "a"},
		{PID: 2, PPID: 1, Name: "b"},
	}
	eng, _ := New(&fakeInspector{list: list})
	chain := eng.Ancestry(1)
	if len(chain) != 2 {
		t.Fatalf("expected cycle to terminate after 2 hops, got %d", len(chain))
	}
}

func TestRoots(t *testing.T) {
	eng := sampleEngine(t)
	roots := eng.Roots()
	var ids []int32
	for _, r := range roots {
		ids = append(ids, r.PID)
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 300 {
		t.Fatalf("roots = %v, want [1 300]", ids)
	}
}

func TestByPort(t *testing.T) {
	eng := sampleEngine(t)
	if got := eng.ByPort("", 8080); len(got) != 1 || got[0].PID != 201 {
		t.Fatalf("ByPort any = %v", got)
	}
	if got := eng.ByPort("tcp", 22); len(got) != 1 || got[0].PID != 100 {
		t.Fatalf("ByPort tcp/22 = %v", got)
	}
	if got := eng.ByPort("udp", 8080); len(got) != 0 {
		t.Fatalf("udp filter should not match tcp, got %v", got)
	}
	if got := eng.ByPort("tcp", 9999); len(got) != 0 {
		t.Fatalf("unused port should be empty, got %v", got)
	}
}

func TestByName(t *testing.T) {
	eng := sampleEngine(t)
	got, err := eng.ByName("NGINX") // case-insensitive
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].PID != 201 {
		t.Fatalf("ByName nginx = %v", got)
	}
	if _, err := eng.ByName("[bad"); err == nil {
		t.Fatal("expected regex error")
	}
}

func TestChildren(t *testing.T) {
	eng := sampleEngine(t)
	ch := eng.Children()
	if len(ch[1]) != 1 || ch[1][0].PID != 100 {
		t.Fatalf("children of 1 = %v", ch[1])
	}
}

func TestFileOwnersEnrichment(t *testing.T) {
	eng := sampleEngine(t)
	owners, err := eng.FileOwners("/whatever")
	if err != nil {
		t.Fatal(err)
	}
	if len(owners) != 1 || owners[0].Name != "nginx" {
		t.Fatalf("file owner should be enriched from snapshot, got %+v", owners)
	}
}
