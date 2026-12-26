package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"runtime"
	"time"
	"unsafe"
)

var kernel = windows.NewLazySystemDLL("kernel32.dll")
var shell = windows.NewLazySystemDLL("shell32.dll")
var clipboardBusy = errors.New("剪贴板当前不可用，请重试。")

func clipboard(hwnd uintptr, op, text string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for i := 0; ; i++ {
		if ok, _, _ := user.NewProc("OpenClipboard").Call(hwnd); ok != 0 {
			break
		}
		if i >= 8 {
			return "", clipboardBusy
		}
		time.Sleep(20 * time.Millisecond)
	}
	defer user.NewProc("CloseClipboard").Call()
	const cfUnicode = 13
	if op == "paste" {
		h, _, _ := user.NewProc("GetClipboardData").Call(cfUnicode)
		if h == 0 {
			return "", nil
		}
		size, _, _ := kernel.NewProc("GlobalSize").Call(h)
		if size > 24<<20 {
			return "", errors.New("剪贴板文本过大，请分段导入。")
		}
		p, _, _ := kernel.NewProc("GlobalLock").Call(h)
		if p == 0 {
			return "", clipboardBusy
		}
		defer kernel.NewProc("GlobalUnlock").Call(h)
		if size < 2 {
			return "", nil
		}
		buf := make([]uint16, int(size/2))
		kernel.NewProc("RtlMoveMemory").Call(uintptr(unsafe.Pointer(&buf[0])), p, uintptr(2*len(buf)))
		return windows.UTF16ToString(buf), nil
	}
	data, err := windows.UTF16FromString(text)
	if err != nil {
		return "", errors.New("内容包含无法复制的字符。")
	}
	h, _, _ := kernel.NewProc("GlobalAlloc").Call(2, uintptr(2*len(data)))
	if h == 0 {
		return "", clipboardBusy
	}
	free := true
	defer func() {
		if free {
			kernel.NewProc("GlobalFree").Call(h)
		}
	}()
	p, _, _ := kernel.NewProc("GlobalLock").Call(h)
	if p == 0 {
		return "", clipboardBusy
	}
	kernel.NewProc("RtlMoveMemory").Call(p, uintptr(unsafe.Pointer(&data[0])), uintptr(2*len(data)))
	runtime.KeepAlive(data)
	kernel.NewProc("GlobalUnlock").Call(h)
	if ok, _, _ := user.NewProc("EmptyClipboard").Call(); ok == 0 {
		return "", clipboardBusy
	}
	if ok, _, _ := user.NewProc("SetClipboardData").Call(cfUnicode, h); ok == 0 {
		return "", clipboardBusy
	}
	free = false
	return "", nil
}

type dialogFile struct {
	Size                           uint32
	Owner, Instance                uintptr
	Filter, Custom                 *uint16
	CustomMax, Index               uint32
	File                           *uint16
	Max                            uint32
	Title                          *uint16
	TitleMax                       uint32
	Initial, Caption               *uint16
	Flags                          uint32
	Offset, ExtOffset              uint16
	DefaultExt                     *uint16
	Data, Hook, Template, Reserved uintptr
	ReservedWord, FlagsEx          uint32
}
type browseInfo struct {
	Owner, Root     uintptr
	Display, Title  *uint16
	Flags           uint32
	Callback, Param uintptr
	Image           int32
}

func choose(owner uintptr, save bool) string {
	buf := make([]uint16, 32768)
	if save {
		copy(buf, windows.StringToUTF16("接力记录.md"))
		filter := append(windows.StringToUTF16("Markdown (*.md)"), windows.StringToUTF16("*.md")...)
		filter = append(filter, 0)
		d := dialogFile{Owner: owner, File: &buf[0], Max: uint32(len(buf)), Filter: &filter[0], Index: 1, Caption: u("保存接力草稿"), DefaultExt: u("md"), Flags: 0x00080000 | 0x00000800 | 0x00000008 | 0x00000002}
		d.Size = uint32(unsafe.Sizeof(d))
		ok, _, _ := windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&d)))
		runtime.KeepAlive(d)
		if ok == 0 {
			return ""
		}
	} else {
		var display [260]uint16
		d := browseInfo{Owner: owner, Display: &display[0], Title: u("选择 Codex 工作目录"), Flags: 0x51}
		pid, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&d)))
		runtime.KeepAlive(d)
		if pid == 0 {
			return ""
		}
		defer windows.NewLazySystemDLL("ole32.dll").NewProc("CoTaskMemFree").Call(pid)
		if ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(pid, uintptr(unsafe.Pointer(&buf[0]))); ok == 0 {
			return ""
		}
	}
	return windows.UTF16ToString(buf)
}
