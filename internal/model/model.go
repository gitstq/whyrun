// Package model defines the platform-independent data model used by whyrun.
package model

import (
	"fmt"
	"strings"
	"time"
)

// PortBinding describes a single socket endpoint owned by a process.
type PortBinding struct {
	Proto      string `json:"proto"`
	LocalAddr  string `json:"local_addr"`
	LocalPort  int    `json:"local_port"`
	RemoteAddr string `json:"remote_addr,omitempty"`
	State      string `json:"state,omitempty"`
	Inode      string `json:"inode,omitempty"`
}

// Key returns a protocol/port identity used for de-duplication.
func (b PortBinding) Key() string { return fmt.Sprintf("%s/%d", strings.ToLower(b.Proto), b.LocalPort) }

// Process is the normalized, cross-platform view of an operating-system process.
type Process struct {
	PID       int32         `json:"pid"`
	PPID      int32         `json:"ppid"`
	Name      string        `json:"name"`
	Exe       string        `json:"exe,omitempty"`
	Cmdline   []string      `json:"cmdline,omitempty"`
	Cwd       string        `json:"cwd,omitempty"`
	State     string        `json:"state,omitempty"`
	User      string        `json:"user,omitempty"`
	StartedAt *time.Time    `json:"started_at,omitempty"`
	Container string        `json:"container,omitempty"`
	Ports     []PortBinding `json:"ports,omitempty"`
	OpenFiles []string      `json:"open_files,omitempty"`
}

// CommandLine returns the reconstructed command line string.
func (p *Process) CommandLine() string {
	if len(p.Cmdline) > 0 {
		return strings.Join(p.Cmdline, " ")
	}
	return p.Name
}

// ShortID returns a short identity label such as "1234 nginx".
func (p *Process) ShortID() string { return fmt.Sprintf("%d %s", p.PID, p.Name) }

// TraceReport is the result of tracing a port / pid / name / file query.
type TraceReport struct {
	Query       string    `json:"query"`
	Kind        string    `json:"kind"`
	Matches     []*Match  `json:"matches"`
	Notes       []string  `json:"notes,omitempty"`
	GeneratedAt time.Time `json:"generated_at"`
}

// Match bundles a process with its ancestry chain back to the init/root process.
type Match struct {
	Process  *Process   `json:"process"`
	Ancestry []*Process `json:"ancestry"`
}
