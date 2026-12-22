# SpaceMap User Guide

SpaceMap shows what is filling a drive or folder. Every file is a box, sized by how much space it takes and nested inside its folders. The biggest boxes are the biggest files.

- [Install on Windows](#install-on-windows)
- [Install on a Mac](#install-on-a-mac)
- [Map a drive or folder](#map-a-drive-or-folder)
- [Find your way around](#find-your-way-around)
- [Free up space](#free-up-space)
- [Understand the numbers](#understand-the-numbers)
- [Fix problems](#fix-problems)

## Install on Windows

You need 64-bit Windows 10 or 11, and administrator rights for the install.

1. Download [SpaceMap-Setup.exe](https://github.com/va3mw/SpaceMap/releases/latest/download/SpaceMap-Setup.exe) and run it.
2. If Windows shows "Windows protected your PC", click **More info**, then **Run anyway**. This appears because the installer isn't signed.
3. Click **Yes** when Windows asks for permission, then follow the steps.
4. On the last page, leave **Start SpaceMap** ticked to open it straight away.

The installer adds:

| What | Where |
| --- | --- |
| Desktop shortcut | **SpaceMap** on the desktop, for every user of the PC |
| Start menu folder | **WSS Utilities**, containing **SpaceMap** |
| Program | `C:\Program Files\WSS Utilities\SpaceMap` |

If the PC doesn't have Microsoft's WebView2 Runtime, the installer downloads it, so it needs an internet connection. Windows 11 already includes it.

**To update**, close SpaceMap and run the newer installer. You don't need to uninstall first.

**To uninstall**, close SpaceMap, open Windows **Settings → Apps → Installed apps**, find **SpaceMap**, and choose **Uninstall**.

**To run it without installing**, download and unzip [SpaceMap-Windows.zip](https://github.com/va3mw/SpaceMap/releases/latest/download/SpaceMap-Windows.zip) and open `SpaceMap.exe`.

## Install on a Mac

1. Download [SpaceMap-macOS.zip](https://github.com/va3mw/SpaceMap/releases/latest/download/SpaceMap-macOS.zip), unzip it and move **SpaceMap** to **Applications**.
2. The app isn't notarized, so macOS blocks it the first time you open it. Go to **System Settings → Privacy & Security** and choose **Open Anyway**. If macOS still blocks it, run this in Terminal:

   ```
   xattr -dr com.apple.quarantine /Applications/SpaceMap.app
   ```

3. To include every folder, turn on **Full Disk Access** for SpaceMap in **System Settings → Privacy & Security**.

## Map a drive or folder

On the start screen, click a drive. To map just one folder, click **Folder…** and choose it. You can stop a long scan with **Cancel**.

Hover over a box to see its name and size. The status bar shows its full path.

**Drives** takes you back to the start screen.

## Find your way around

| To do this | Do this |
| --- | --- |
| Go into a folder | Double-click it, or turn the mouse wheel up over it |
| Go up one level | **▲ Up**, Backspace, mouse wheel down, or the mouse Back button |
| Go back to the top | **⤒ Top** or Home |
| Scan again | **⟳ Rescan** or F5 |
| Open a file | Double-click it |
| See more actions | Right-click a box |
| Close a menu or the Largest files panel | Esc |

**Colour** shades the boxes by folder depth or by file type, such as video, images or documents.

**Free space** adds the drive's free space to a drive map. It is off at first.

A hatched box marked "small items" is a group of files too small to draw. Zoom in to see them.

## Free up space

1. Click **Largest files** to list the 100 biggest files in the current view. Click one to show it in Explorer or Finder.
2. Right-click a file or folder you don't need and choose **Move to Recycle Bin…** (**Trash** on a Mac).
3. Check the name and size, then confirm.

Deleted items go to the Recycle Bin or Trash, so the space isn't free until you empty it.

> **Caution:** Don't delete anything in `C:\Windows` or `C:\Program Files`. Remove programs from Windows Settings instead.

## Understand the numbers

- Links to other folders aren't followed, so their contents aren't counted twice.
- Some Windows system files have more than one name (hard links). SpaceMap counts each name, so `C:\Windows` looks bigger than it really is.
- SpaceMap shows file sizes, which can differ a little from the space used on the disk.

## Fix problems

**Some folders couldn't be read.** Windows protects some system folders. Right-click the SpaceMap shortcut and choose **Run as administrator**. On a Mac, turn on Full Disk Access.

**"The WebView2 process crashed and the application needs to be restarted."** Close every SpaceMap window and open it again. All open copies share one WebView2 process, so if it stops, they all show this message.

**The installer or uninstaller says a file is in use.** Close SpaceMap, then click **Retry**.
