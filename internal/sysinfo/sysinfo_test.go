package sysinfo

import "testing"

func TestDisksReportsRoot(t *testing.T) {
	ds := Disks()
	if len(ds) == 0 || ds[0].Mount != "/" {
		t.Fatalf("esperava ao menos '/': %+v", ds)
	}
	d := ds[0]
	if d.Total == 0 || d.Used > d.Total || d.Free > d.Total {
		t.Errorf("valores incoerentes: %+v", d)
	}
}
