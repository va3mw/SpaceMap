package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func statfs(path string) (*syscall.Statfs_t, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func cstr(b []int8) string {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if c == 0 {
			break
		}
		out = append(out, byte(c))
	}
	return string(out)
}

// listDrives returns the startup disk plus every other volume in /Volumes.
func listDrives() []DriveInfo {
	var out []DriveInfo
	seen := map[string]bool{}
	add := func(path, label string) {
		st, err := statfs(path)
		if err != nil {
			return
		}
		mnt := cstr(st.Mntonname[:])
		if seen[mnt] {
			return // e.g. /Volumes/Macintosh HD -> /
		}
		seen[mnt] = true
		bs := int64(st.Bsize)
		d := DriveInfo{
			Path: path, Label: label, FS: cstr(st.Fstypename[:]),
			Total: int64(st.Blocks) * bs, Free: int64(st.Bavail) * bs,
			Type: "Local disk",
		}
		if st.Flags&0x1000 == 0 { // MNT_LOCAL not set
			d.Type = "Network"
		}
		if d.Total == 0 {
			return
		}
		out = append(out, d)
	}
	// "/" is the sealed system volume; the data volume shares its container
	// and appears as /System/Volumes/Data. Stats from the data volume give
	// the space the user actually sees in Finder.
	label := "Macintosh HD"
	if entries, err := os.ReadDir("/Volumes"); err == nil {
		for _, e := range entries {
			if fi, err := os.Readlink(filepath.Join("/Volumes", e.Name())); err == nil && fi == "/" {
				label = e.Name()
			}
		}
	}
	add("/", label)
	if st, err := statfs("/System/Volumes/Data"); err == nil && len(out) > 0 {
		bs := int64(st.Bsize)
		out[0].Total, out[0].Free = int64(st.Blocks)*bs, int64(st.Bavail)*bs
		seen[cstr(st.Mntonname[:])] = true
	}
	if entries, err := os.ReadDir("/Volumes"); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			add(filepath.Join("/Volumes", e.Name()), e.Name())
		}
	}
	return out
}

func diskSpace(path string) (total, free int64, ok bool) {
	if path == "/" {
		path = "/System/Volumes/Data"
	}
	st, err := statfs(path)
	if err != nil {
		if st, err = statfs("/"); err != nil {
			return
		}
	}
	bs := int64(st.Bsize)
	return int64(st.Blocks) * bs, int64(st.Bavail) * bs, true
}

func isVolumeRoot(p string) bool {
	return p == "/" || filepath.Dir(p) == "/Volumes"
}

// skipDir keeps a scan of "/" from wandering into other volumes or
// counting the data volume twice (it is already reached through firmlinks).
func skipDir(p string) bool {
	switch p {
	case "/Volumes", "/System/Volumes", "/dev", "/net", "/home", "/private/var/vm":
		return true
	}
	return false
}

func shellOpen(path string) error { return exec.Command("open", path).Start() }

func shellReveal(path string) error { return exec.Command("open", "-R", path).Start() }

// recycle moves path to the Trash through Finder, so "Put Back" works.
func recycle(path string) error {
	esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(path)
	script := fmt.Sprintf(`tell application "Finder" to delete (POSIX file "%s" as alias)`, esc)
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("move to Trash failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// isAdmin reports whether system folders can be read.
func isAdmin() bool { return os.Geteuid() == 0 }
