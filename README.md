# SpaceMap

A fast disk-space treemap for Windows (Go + Wails). Each file is a box sized by how much space it takes, nested inside its folders, so the big stuff jumps out.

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

## Build

```
wails build
```

The output is `build\bin\SpaceMap.exe`.
