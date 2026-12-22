// Package sysinfo informa o espaço livre dos discos relevantes (Linux/WSL).
package sysinfo

import (
	"os"
	"regexp"
	"syscall"
)

// Disk é o uso de um sistema de arquivos.
type Disk struct {
	Label string `json:"label"`
	Mount string `json:"mount"`
	Total uint64 `json:"total"`
	Used  uint64 `json:"used"`
	Free  uint64 `json:"free"`
}

var winMount = regexp.MustCompile(`^/mnt/[a-z]$`)

// Disks devolve "/" e, no WSL, os drives do Windows montados em /mnt/<letra>.
func Disks() []Disk {
	var out []Disk
	if d, ok := stat("/", "Linux (WSL)"); ok {
		out = append(out, d)
	}
	entries, _ := os.ReadDir("/mnt")
	for _, e := range entries {
		p := "/mnt/" + e.Name()
		if winMount.MatchString(p) {
			label := "Windows " + string(rune(p[len(p)-1]-32)) + ":"
			if d, ok := stat(p, label); ok && d.Total > 0 {
				out = append(out, d)
			}
		}
	}
	return out
}

func stat(path, label string) (Disk, bool) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(path, &s); err != nil {
		return Disk{}, false
	}
	total := uint64(s.Blocks) * uint64(s.Bsize)
	free := uint64(s.Bavail) * uint64(s.Bsize)
	used := total - uint64(s.Bfree)*uint64(s.Bsize)
	return Disk{Label: label, Mount: path, Total: total, Used: used, Free: free}, true
}

// FreeBytes soma o espaço livre dos sistemas de arquivos que contêm paths, contando cada um uma vez.
func FreeBytes(paths ...string) uint64 {
	var total uint64
	seen := map[uint64]bool{}
	for _, p := range paths {
		var st syscall.Stat_t
		if syscall.Stat(p, &st) != nil || seen[uint64(st.Dev)] {
			continue
		}
		seen[uint64(st.Dev)] = true
		if d, ok := stat(p, ""); ok {
			total += d.Free
		}
	}
	return total
}
