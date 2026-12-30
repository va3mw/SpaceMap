# SpaceMap

A fast disk-space treemap for Windows and macOS (Go + Wails). Each file is a box sized by how much space it takes, nested inside its folders, so the big stuff jumps out.

**[Download SpaceMap](https://va3mw.github.io/SpaceMap/)** · [User guide](docs/USER-GUIDE.md)

![SpaceMap showing a drive as coloured boxes](docs/map.png)

## Install on Windows

Run `SpaceMap-Setup.exe`. It installs to `C:\Program Files\SpaceMap` and adds a desktop shortcut and a **VA3MW Tools** Start menu folder.

## Use

- **Start screen**: click a drive card, or **Folder…** to map any folder.
- **Double-click** a folder to zoom in. Double-click a file to open it.
- **Wheel up** zooms toward the folder under the mouse; **wheel down**, **Backspace** or mouse Back goes up a level. **Home** goes to the top. **F5** rescans.
- **Right-click** an item: Zoom in, Open, Show in Explorer, Copy path, Move to Recycle Bin (asks first; it can be undone from the Recycle Bin).
- **Largest files** opens a panel with the 100 biggest files in the current view. Click one to show it in Explorer.
- **Colour** can be by folder depth or by file type (video, audio, images, archives, programs, disk images, documents, code, data).
- **Free space** adds the drive's free and not-scanned space to the map.
- Hover over a box for its size. The status bar shows the full path.

Tiny items are grouped into a hatched "N small items" box. Zoom in to see them.

## Notes

- Symlinks and junctions are not followed, so nothing is counted twice through them.
- Sizes are logical file sizes. Hard links (such as `C:\Windows\WinSxS`) are counted once per link, so system folders can look bigger than they are on disk.
- Without administrator rights, some system folders can't be read. The status bar says how many were skipped. Run as administrator to include them.

## Report a problem

Open **About > Report a problem…**. It checks that you have the latest version, asks you to make the problem happen again on it, and saves a text file in Documents with your drives' sizes, the last scan's totals and recent errors. Read it, then click **Copy report and open GitHub** and paste it into the new issue (you need a free GitHub account). File, folder and drive names are left out, and SpaceMap sends nothing itself.

## Build

```
wails build
```

The output is `build\bin\SpaceMap.exe`.

For the installer, install [NSIS](https://nsis.sourceforge.io), then run `wails build -nsis`. GitHub Actions builds it on every push to `main`, and tests a silent install and uninstall with `build/windows/installer/test.ps1`. The version comes from `productVersion` in `wails.json`.

## macOS

A Mac build (one app for both Apple Silicon and Intel) is made by GitHub Actions on every push to `main`. Download `SpaceMap-macOS` from the run's artifacts, or from a release when a `v*` tag is pushed.

The app is not notarized. The first time, open it, then choose **Open Anyway** in System Settings → Privacy & Security. Or run `xattr -dr com.apple.quarantine SpaceMap.app` in Terminal.

To see every folder, give SpaceMap **Full Disk Access** in System Settings → Privacy & Security. Scanning `/` skips other volumes (`/Volumes`) and doesn't count the data volume twice. Deleting moves items to the Trash through Finder, so **Put Back** works. The first time, macOS asks to let SpaceMap control Finder.
