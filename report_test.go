package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReportHidesNames(t *testing.T) {
	d := reportData{User: "someuser", Computer: "SHACKPC",
		Drives: []DriveInfo{{Path: `C:\`, Label: "Family Disk", FS: "NTFS", Type: "fixed", Total: 2e12, Free: 5e11}},
		Last:   &lastScan{Path: `C:\`, Result: ScanResult{Files: 1234, Dirs: 56, Bytes: 3e9, Errors: 7, Error: `open C:\Tax 2025\bank letter.pdf: denied`}}}
	r := d.report(time.Now())
	r.Logs = []string{`10:00:00.000 open \\nas\private stuff\diary.txt: denied`, `10:00:01.000 remove "/Users/someuser/My Secrets/a.txt": no`, "10:00:02.000 SHACKPC failed"}
	r.Crash = "panic: D:/Hidden Plans/x"
	got := r.Text()
	low := strings.ToLower(got)
	for _, private := range []string{"someuser", "shackpc", "family disk", "tax 2025", "bank letter", "nas", "diary", "secrets", "hidden plans"} {
		if strings.Contains(low, private) {
			t.Errorf("the report shows %q", private)
		}
	}
	for _, useful := range []string{"a whole drive (fixed, NTFS)", "1234 files, 56 folders, 3.0 GB", "7 could not be read", `open C:\[path]: denied`, "fixed, NTFS, 2000.0 GB, 500.0 GB free", `panic: D:\[path]`} {
		if !strings.Contains(got, useful) {
			t.Errorf("the report lacks %q", useful)
		}
	}
	if t.Failed() {
		t.Log(got)
	}
}

func TestVersion(t *testing.T) {
	if strings.Count(version, ".") != 2 {
		t.Fatalf("version %q", version)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"tag_name":"v9.10.0"}`)) }))
	defer srv.Close()
	got, err := fetchLatest(srv.URL)
	if err != nil || got != "9.10.0" || !newerVersion(got, "9.9.9") || newerVersion("0.2.2", "0.2.2") || newerVersion("0.2.2", "0.3.0") {
		t.Fatalf("%q %v", got, err)
	}
}
