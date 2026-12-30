package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"SpaceMap/internal/redact"
	"SpaceMap/internal/report"
)

const latestRelease = "https://api.github.com/repos/va3mw/SpaceMap/releases/latest"

//go:embed wails.json
var wailsJSON []byte

// version is productVersion in wails.json, the one place it is set.
var version = func() string {
	var c struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	_ = json.Unmarshal(wailsJSON, &c)
	return c.Info.ProductVersion
}()

// CheckVersion looks up the latest release. It never installs anything.
func (a *App) CheckVersion() report.Version {
	v := report.Version{Version: version}
	if latest, err := fetchLatest(latestRelease); err != nil {
		a.NoteError("update check: " + err.Error())
	} else {
		v.Latest, v.Newer = latest, newerVersion(latest, version)
	}
	return v
}

func fetchLatest(url string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "SpaceMap/"+version)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub releases: %s", resp.Status)
	}
	var rel struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return "", err
	}
	if rel.TagName == "" {
		return "", fmt.Errorf("the latest release has no version")
	}
	return strings.TrimPrefix(rel.TagName, "v"), nil
}

// newerVersion reports whether version a is newer than b ("0.10.0" > "0.9.2").
func newerVersion(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(pa), len(pb)) {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

const maxErrors = 100

// NoteError keeps an error for a problem report. SpaceMap has no log file.
func (a *App) NoteError(msg string) {
	a.errMu.Lock()
	defer a.errMu.Unlock()
	a.errs = append(a.errs, time.Now().Format("15:04:05.000")+" "+msg)
	if len(a.errs) > maxErrors {
		a.errs = a.errs[len(a.errs)-maxErrors:]
	}
}

// CreateReport saves a problem report on this computer and opens it. again is
// the user's answer to whether the problem happened again on this version.
func (a *App) CreateReport(again bool) (report.File, error) {
	d := reportData{Drives: a.Drives(), Admin: isAdmin(), User: userName()}
	d.Computer, _ = os.Hostname()
	a.mu.Lock()
	d.Scanning, d.Last = a.scanning, a.last
	a.mu.Unlock()
	r := d.report(time.Now())
	r.Version, r.Again, r.Crash = a.CheckVersion(), again, report.ReadCrash(dataDir())
	a.errMu.Lock()
	r.Logs = append(r.Logs, a.errs...)
	a.errMu.Unlock()
	return r.Save()
}

func userName() string {
	home, _ := os.UserHomeDir()
	return filepath.Base(home)
}

// dataDir holds the details of a crash; "" if there is nowhere to put them.
func dataDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	dir := filepath.Join(base, "SpaceMap")
	if os.MkdirAll(dir, 0o700) != nil {
		return ""
	}
	return dir
}

// lastScan is the scan a report describes.
type lastScan struct {
	Path   string
	Result ScanResult
}

type reportData struct {
	Drives         []DriveInfo
	Admin          bool
	Scanning       bool
	Last           *lastScan
	User, Computer string
}

// aPath matches a Windows, network or Mac path up to the end of the line or a
// quote or colon, since names can hold spaces.
var aPath = regexp.MustCompile(`(?i)\b([a-z]:)[\\/][^"'<>|:\r\n]*|\\\\[^"'<>|:\r\n]+|(?:/(?:Users|Volumes|Applications|Library|System|private|home))/[^"'<>|:\r\n]*`)

// hidePaths removes folder and file names, which can say a lot about someone.
func hidePaths(s string) string {
	return aPath.ReplaceAllStringFunc(s, func(p string) string {
		if len(p) > 1 && p[1] == ':' {
			return p[:2] + `\[path]`
		}
		return "[path]"
	})
}

// report describes the drives and the last scan, without folder, file or
// drive names.
func (d reportData) report(now time.Time) report.Report {
	r := redact.New()
	r.Word(d.User, "user")
	r.Word(d.Computer, "computer name")

	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	const gb = 1e9
	line("Administrator:        %s", report.YesNo(d.Admin))
	line("Scan running now:     %s", report.YesNo(d.Scanning))
	if d.Last == nil {
		line("Last scan:            none")
	} else {
		what, x := "a folder", d.Last.Result
		for _, v := range d.Drives {
			if strings.EqualFold(v.Path, d.Last.Path) {
				what = fmt.Sprintf("a whole drive (%s, %s)", v.Type, v.FS)
			}
		}
		line("Last scan:            %s; finished: %s; %d files, %d folders, %.1f GB in %.1f s; %d could not be read; error: %s",
			what, report.YesNo(x.OK), x.Files, x.Dirs, float64(x.Bytes)/gb, x.Elapsed, x.Errors, report.Or(r.Text(hidePaths(x.Error)), "none"))
	}
	line("\nDrives:")
	for _, v := range d.Drives {
		line("  %s, %s, %.1f GB, %.1f GB free", v.Type, report.Or(v.FS, "unknown format"), float64(v.Total)/gb, float64(v.Free)/gb)
	}
	if len(d.Drives) == 0 {
		line("  none")
	}
	return report.Report{App: "SpaceMap", Hidden: "Folder, file, drive, user and computer names were left out or",
		Details: b.String(), Redact: func(s string) string { return r.Text(hidePaths(s)) }, Now: now}
}
