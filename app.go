package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context

	mu       sync.Mutex
	root     *Node
	table    []*Node
	cancel   context.CancelFunc
	scanning bool
	last     *lastScan // for a problem report

	errMu sync.Mutex
	errs  []string
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// Drives lists mounted volumes for the start screen.
func (a *App) Drives() []DriveInfo { return listDrives() }

// PickFolder shows a native folder chooser.
func (a *App) PickFolder() string {
	p, _ := wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: "Choose a folder to map"})
	return p
}

type Progress struct {
	Files   int64  `json:"files"`
	Dirs    int64  `json:"dirs"`
	Bytes   int64  `json:"bytes"`
	Errors  int64  `json:"errors"`
	Current string `json:"current"`
	Elapsed float64 `json:"elapsed"`
}

type ScanResult struct {
	OK      bool    `json:"ok"`
	Error   string  `json:"error,omitempty"`
	RootID  int32   `json:"rootId"`
	Files   int64   `json:"files"`
	Dirs    int64   `json:"dirs"`
	Bytes   int64   `json:"bytes"`
	Errors  int64   `json:"errors"`
	Elapsed float64 `json:"elapsed"`
}

// Scan starts an asynchronous scan. Progress arrives as "scan:progress"
// events and completion as a "scan:done" event.
func (a *App) Scan(path string) error {
	a.mu.Lock()
	if a.scanning {
		a.mu.Unlock()
		return errors.New("a scan is already running")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel, a.scanning = cancel, true
	a.mu.Unlock()

	go func() {
		start := time.Now()
		s := newScanner(ctx)
		done := make(chan struct{})
		go func() {
			t := time.NewTicker(150 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-done:
					return
				case <-t.C:
					cur, _ := s.current.Load().(string)
					wr.EventsEmit(a.ctx, "scan:progress", Progress{
						Files: s.files.Load(), Dirs: s.dirs.Load(), Bytes: s.bytes.Load(),
						Errors: s.errors.Load(), Current: cur, Elapsed: time.Since(start).Seconds(),
					})
				}
			}
		}()
		root := s.scan(path)
		close(done)

		res := ScanResult{Files: s.files.Load(), Dirs: s.dirs.Load(), Bytes: s.bytes.Load(),
			Errors: s.errors.Load(), Elapsed: time.Since(start).Seconds()}
		a.mu.Lock()
		a.scanning = false
		if root == nil {
			res.Error = "cancelled"
		} else {
			a.root, a.table = root, index(root)
			res.OK, res.RootID = true, root.ID
		}
		a.last = &lastScan{Path: path, Result: res}
		a.mu.Unlock()
		wr.EventsEmit(a.ctx, "scan:done", res)
	}()
	return nil
}

func (a *App) CancelScan() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

type Crumb struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type View struct {
	Root     *ViewNode `json:"root"`
	Crumbs   []Crumb   `json:"crumbs"`
	Path     string    `json:"path"`
	Dirs     int64     `json:"dirs"`
	IsVolume bool      `json:"isVolume"` // root of the scan is a drive root
	AtTop    bool      `json:"atTop"`
	Total    int64     `json:"total"` // volume size (when IsVolume)
	Free     int64     `json:"free"`
}

// GetView returns the pruned tree under id, sized for a canvas of `area` px².
func (a *App) GetView(id int32, area float64) (*View, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, err := a.lookup(id)
	if err != nil {
		return nil, err
	}
	v := &View{Root: buildView(n, area, 30000), Path: n.Path(), Dirs: n.Dirs, AtTop: n == a.root}
	for c := n; c != nil; c = c.Parent {
		v.Crumbs = append([]Crumb{{c.ID, c.Name}}, v.Crumbs...)
	}
	rp := a.root.Name
	if isVolumeRoot(rp) {
		if t, f, ok := diskSpace(rp); ok {
			v.IsVolume, v.Total, v.Free = true, t, f
		}
	}
	return v, nil
}

type ItemInfo struct {
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	Files int64  `json:"files"`
	Dirs  int64  `json:"dirs"`
	IsDir bool   `json:"isDir"`
	Pct   float64 `json:"pct"` // of scan root
}

func (a *App) Info(id int32) (*ItemInfo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, err := a.lookup(id)
	if err != nil {
		return nil, err
	}
	pct := 0.0
	if a.root.Size > 0 {
		pct = float64(n.Size) * 100 / float64(a.root.Size)
	}
	return &ItemInfo{Path: n.Path(), Size: n.Size, Files: n.Files, Dirs: n.Dirs, IsDir: n.IsDir, Pct: pct}, nil
}

type BigFile struct {
	ID   int32  `json:"id"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// LargestFiles returns the n biggest files beneath id.
func (a *App) LargestFiles(id int32, n int) ([]BigFile, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	root, err := a.lookup(id)
	if err != nil {
		return nil, err
	}
	var top []*Node // kept sorted descending, len <= n
	var rec func(x *Node)
	rec = func(x *Node) {
		if len(top) == n && x.Size <= top[n-1].Size {
			return // children are no bigger than their parent
		}
		if !x.IsDir {
			i := len(top)
			for i > 0 && top[i-1].Size < x.Size {
				i--
			}
			top = append(top, nil)
			copy(top[i+1:], top[i:])
			top[i] = x
			if len(top) > n {
				top = top[:n]
			}
			return
		}
		for _, c := range x.Children {
			rec(c)
		}
	}
	rec(root)
	out := make([]BigFile, len(top))
	for i, f := range top {
		out[i] = BigFile{f.ID, f.Path(), f.Size}
	}
	return out, nil
}

func (a *App) Open(id int32) error {
	p, err := a.pathOf(id)
	if err != nil {
		return err
	}
	return shellOpen(p)
}

func (a *App) Reveal(id int32) error {
	p, err := a.pathOf(id)
	if err != nil {
		return err
	}
	return shellReveal(p)
}

// Recycle asks for confirmation, then moves the item to the Recycle Bin.
// Returns true if the item was removed.
func (a *App) Recycle(id int32) (bool, error) {
	a.mu.Lock()
	n, err := a.lookup(id)
	if err == nil && n == a.root {
		err = errors.New("can't recycle the scan root")
	}
	a.mu.Unlock()
	if err != nil {
		return false, err
	}
	p := n.Path()
	what := "file"
	if n.IsDir {
		what = fmt.Sprintf("folder (%d files)", n.Files)
	}
	bin := "Recycle Bin"
	if goruntime.GOOS == "darwin" {
		bin = "Trash"
	}
	ans, _ := wr.MessageDialog(a.ctx, wr.MessageDialogOptions{
		Type:    wr.QuestionDialog,
		Title:   "Move to " + bin,
		Message: fmt.Sprintf("Move this %s to the %s?\n\n%s\n\n%s", what, bin, p, humanBytes(n.Size)),
		Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No",
	})
	if ans != "Yes" && ans != "Ok" {
		return false, nil
	}
	if err := recycle(p); err != nil {
		return false, err
	}
	a.mu.Lock()
	removeNode(n)
	a.mu.Unlock()
	return true, nil
}

func (a *App) lookup(id int32) (*Node, error) {
	if a.root == nil {
		return nil, errors.New("nothing scanned yet")
	}
	if id < 0 || int(id) >= len(a.table) {
		return nil, errors.New("unknown item")
	}
	n := a.table[id]
	top := n
	for top.Parent != nil {
		top = top.Parent
	}
	if top != a.root {
		return nil, errors.New("item was removed")
	}
	return n, nil
}

func (a *App) pathOf(id int32) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n, err := a.lookup(id)
	if err != nil {
		return "", err
	}
	return filepath.Clean(n.Path()), nil
}

func humanBytes(b int64) string {
	const u = 1024
	if b < u {
		return fmt.Sprintf("%d bytes", b)
	}
	div, exp := int64(u), 0
	for n := b / u; n >= u; n /= u {
		div *= u
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
