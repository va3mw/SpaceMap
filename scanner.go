package main

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// Node is one file or directory in the scanned tree.
type Node struct {
	Name     string
	Size     int64
	Files    int64 // number of files at or below this node
	Dirs     int64 // number of directories below this node
	IsDir    bool
	Denied   bool // directory could not be read
	Parent   *Node
	Children []*Node
	ID       int32
}

// Path rebuilds the full filesystem path of n. The root's Name is its full path.
func (n *Node) Path() string {
	var parts []string
	for c := n; c != nil; c = c.Parent {
		parts = append(parts, c.Name)
	}
	p := parts[len(parts)-1]
	for i := len(parts) - 2; i >= 0; i-- {
		p = filepath.Join(p, parts[i])
	}
	return p
}

type scanner struct {
	ctx     context.Context
	sem     chan struct{}
	wg      sync.WaitGroup
	files   atomic.Int64
	dirs    atomic.Int64
	bytes   atomic.Int64
	errors  atomic.Int64
	current atomic.Value // string
}

func newScanner(ctx context.Context) *scanner {
	workers := runtime.NumCPU() * 4
	if workers < 8 {
		workers = 8
	}
	return &scanner{ctx: ctx, sem: make(chan struct{}, workers)}
}

// scan walks root and returns the fully sized tree (nil if cancelled).
func (s *scanner) scan(root string) *Node {
	root = filepath.Clean(root)
	if len(root) == 2 && root[1] == ':' { // "C:" -> "C:\"
		root += `\`
	}
	n := &Node{Name: root, IsDir: true}
	s.walk(n, root)
	s.wg.Wait()
	if s.ctx.Err() != nil {
		return nil
	}
	finalize(n)
	return n
}

func (s *scanner) walk(n *Node, path string) {
	if s.ctx.Err() != nil {
		return
	}
	s.current.Store(path)
	entries, err := os.ReadDir(path)
	if err != nil {
		n.Denied = true
		s.errors.Add(1)
		return
	}
	n.Children = make([]*Node, 0, len(entries))
	var subdirs []*Node
	for _, e := range entries {
		t := e.Type()
		c := &Node{Name: e.Name(), Parent: n}
		switch {
		case t&(fs.ModeSymlink|fs.ModeIrregular) != 0:
			// symlinks and junctions: don't follow, count as zero-size entries
			s.files.Add(1)
		case e.IsDir():
			c.IsDir = true
			if skipDir(filepath.Join(path, c.Name)) {
				n.Children = append(n.Children, c)
				continue
			}
			subdirs = append(subdirs, c)
			s.dirs.Add(1)
		default:
			if info, err := e.Info(); err == nil {
				c.Size = info.Size()
			}
			s.files.Add(1)
			s.bytes.Add(c.Size)
		}
		n.Children = append(n.Children, c)
	}
	for _, d := range subdirs {
		childPath := filepath.Join(path, d.Name)
		select {
		case s.sem <- struct{}{}:
			s.wg.Add(1)
			go func(d *Node, p string) {
				defer func() { <-s.sem; s.wg.Done() }()
				s.walk(d, p)
			}(d, childPath)
		default:
			s.walk(d, childPath)
		}
	}
}

// finalize computes sizes/counts bottom-up and sorts children largest first.
func finalize(n *Node) {
	if !n.IsDir {
		n.Files = 1
		return
	}
	var size, files, dirs int64
	for _, c := range n.Children {
		finalize(c)
		size += c.Size
		files += c.Files
		if c.IsDir {
			dirs += c.Dirs + 1
		}
	}
	n.Size, n.Files, n.Dirs = size, files, dirs
	sort.Slice(n.Children, func(i, j int) bool {
		if n.Children[i].Size != n.Children[j].Size {
			return n.Children[i].Size > n.Children[j].Size
		}
		return strings.ToLower(n.Children[i].Name) < strings.ToLower(n.Children[j].Name)
	})
}

// index assigns IDs to every node and returns the lookup table.
func index(root *Node) []*Node {
	var table []*Node
	var rec func(n *Node)
	rec = func(n *Node) {
		n.ID = int32(len(table))
		table = append(table, n)
		for _, c := range n.Children {
			rec(c)
		}
	}
	rec(root)
	return table
}

// ViewNode is the pruned tree sent to the UI.
type ViewNode struct {
	ID    int32       `json:"id"`
	Name  string      `json:"n"`
	Size  int64       `json:"s"`
	Dir   bool        `json:"d,omitempty"`
	Files int64       `json:"f,omitempty"`
	Kids  []*ViewNode `json:"c,omitempty"`
	OSize int64       `json:"os,omitempty"` // size of children too small to show
	OCnt  int         `json:"oc,omitempty"` // number of such children
	Deny  bool        `json:"x,omitempty"`
}

// buildView prunes the tree below root to what can be seen in `area` pixels.
func buildView(root *Node, area float64, maxNodes int) *ViewNode {
	mk := func(n *Node) *ViewNode {
		return &ViewNode{ID: n.ID, Name: n.Name, Size: n.Size, Dir: n.IsDir, Files: n.Files, Deny: n.Denied}
	}
	v := mk(root)
	if area < 1000 {
		area = 1000
	}
	minSize := int64(float64(root.Size) * 6 / area)
	if minSize < 1 {
		minSize = 1
	}
	type item struct {
		n *Node
		v *ViewNode
	}
	queue := []item{{root, v}}
	count := 1
	for len(queue) > 0 {
		it := queue[0]
		queue = queue[1:]
		for i, c := range it.n.Children {
			if c.Size < minSize || count >= maxNodes {
				for _, r := range it.n.Children[i:] {
					it.v.OSize += r.Size
				}
				it.v.OCnt = len(it.n.Children) - i
				break
			}
			cv := mk(c)
			it.v.Kids = append(it.v.Kids, cv)
			count++
			if c.IsDir && len(c.Children) > 0 {
				queue = append(queue, item{c, cv})
			}
		}
	}
	return v
}

// removeNode detaches n from the tree and fixes ancestor totals.
func removeNode(n *Node) {
	p := n.Parent
	if p == nil {
		return
	}
	for i, c := range p.Children {
		if c == n {
			p.Children = append(p.Children[:i], p.Children[i+1:]...)
			break
		}
	}
	dirs := int64(0)
	if n.IsDir {
		dirs = n.Dirs + 1
	}
	for a := p; a != nil; a = a.Parent {
		a.Size -= n.Size
		a.Files -= n.Files
		a.Dirs -= dirs
	}
	n.Parent = nil
}
