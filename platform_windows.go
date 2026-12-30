package main

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func isVolumeRoot(p string) bool { return len(p) == 3 && strings.HasSuffix(p, `:\`) }

// skipDir reports directories that must not be descended into.
func skipDir(string) bool { return false }

func listDrives() []DriveInfo {
	var out []DriveInfo
	mask, _ := windows.GetLogicalDrives()
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		root := fmt.Sprintf("%c:\\", 'A'+i)
		p, _ := windows.UTF16PtrFromString(root)
		dt := windows.GetDriveType(p)
		if dt == windows.DRIVE_NO_ROOT_DIR || dt == windows.DRIVE_UNKNOWN {
			continue
		}
		d := DriveInfo{Path: root}
		switch dt {
		case windows.DRIVE_REMOVABLE:
			d.Type = "Removable"
		case windows.DRIVE_FIXED:
			d.Type = "Local disk"
		case windows.DRIVE_REMOTE:
			d.Type = "Network"
		case windows.DRIVE_CDROM:
			d.Type = "Optical"
		case windows.DRIVE_RAMDISK:
			d.Type = "RAM disk"
		}
		var free, total, totalFree uint64
		if err := windows.GetDiskFreeSpaceEx(p, &free, &total, &totalFree); err != nil {
			continue // not ready (empty card reader etc.)
		}
		d.Total, d.Free = int64(total), int64(totalFree)
		label := make([]uint16, 261)
		fsName := make([]uint16, 261)
		if windows.GetVolumeInformation(p, &label[0], uint32(len(label)), nil, nil, nil, &fsName[0], uint32(len(fsName))) == nil {
			d.Label = windows.UTF16ToString(label)
			d.FS = windows.UTF16ToString(fsName)
		}
		out = append(out, d)
	}
	return out
}

func diskSpace(path string) (total, free int64, ok bool) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	var f, t, tf uint64
	if windows.GetDiskFreeSpaceEx(p, &f, &t, &tf) != nil {
		return
	}
	return int64(t), int64(tf), true
}

func shellOpen(path string) error {
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(path), nil, nil, windows.SW_SHOWNORMAL)
}

func shellReveal(path string) error {
	args := `/select,"` + path + `"`
	return windows.ShellExecute(0, nil, windows.StringToUTF16Ptr("explorer.exe"), windows.StringToUTF16Ptr(args), nil, windows.SW_SHOWNORMAL)
}

type shFileOpStruct struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

var procSHFileOperationW = windows.NewLazySystemDLL("shell32.dll").NewProc("SHFileOperationW")

// recycle moves path to the Recycle Bin (undoable from the bin).
func recycle(path string) error {
	const (
		foDelete          = 3
		fofAllowUndo      = 0x40
		fofNoConfirmation = 0x10
		fofWantNukeWarn   = 0x4000
	)
	if strings.ContainsRune(path, 0) {
		return fmt.Errorf("bad path")
	}
	from, _ := syscall.UTF16FromString(path)
	from = append(from, 0) // double-null terminated list
	op := shFileOpStruct{wFunc: foDelete, pFrom: &from[0], fFlags: fofAllowUndo | fofNoConfirmation | fofWantNukeWarn}
	r, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 {
		return fmt.Errorf("shell delete failed (code 0x%x)", r)
	}
	if op.fAnyOperationsAborted != 0 {
		return fmt.Errorf("cancelled")
	}
	return nil
}

// isAdmin reports whether system folders can be read.
func isAdmin() bool { return windows.GetCurrentProcessToken().IsElevated() }
