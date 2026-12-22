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

func TestFreeBytesCountsEachFilesystemOnce(t *testing.T) {
	dir := t.TempDir()
	one, two := FreeBytes(dir), FreeBytes(dir, dir, "/nao/existe")
	if one == 0 || two > one+one/2 {
		t.Errorf("one=%d two=%d", one, two)
	}
}
