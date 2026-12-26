package main

import (
	"embed"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	winio "github.com/Microsoft/go-winio"
	web "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed assets/*
var assets embed.FS

const regKey = "Software\\Google\\Chrome\\NativeMessagingHosts\\" + hostName

var base, exe, sid string
var user = windows.NewLazySystemDLL("user32.dll")

func u(s string) *uint16 { return windows.StringToUTF16Ptr(s) }
func alert(s string)     { windows.MessageBox(0, u(s), u("对话接力"), 0x40) }
func open(s string) bool {
	if strings.ContainsRune(s, 0) {
		return false
	}
	return windows.ShellExecute(0, u("open"), u(s), nil, nil, windows.SW_SHOWNORMAL) == nil
}
func pipeName(role string) string { return "\\\\.\\pipe\\ConversationRelay-" + sid + "-" + role }
func listen(role string) (net.Listener, error) {
	return winio.ListenPipe(pipeName(role), &winio.PipeConfig{SecurityDescriptor: "D:P(A;;GA;;;" + sid + ")"})
}
func dial(role string) (net.Conn, error) {
	delay := 750 * time.Millisecond
	return winio.DialPipe(pipeName(role), &delay)
}
func host(v M) (M, error) {
	c, err := dial("host")
	if err != nil {
		return nil, disconnected
	}
	return call(c, v)
}
func signalUI(tab int) bool {
	c, err := dial("ui")
	if err != nil {
		return false
	}
	defer c.Close()
	c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	return writeFrame(c, M{"op": "show", "tab": tab}, 512) == nil
}
func configure(remove bool) error {
	folder := filepath.Join(base, "浏览器扩展")
	manifest := filepath.Join(base, hostName+".json")
	if remove {
		k, err := registry.OpenKey(registry.CURRENT_USER, regKey, registry.QUERY_VALUE)
		if err == registry.ErrNotExist {
			return nil
		}
		if err != nil {
			return err
		}
		p, _, err := k.GetStringValue("")
		k.Close()
		if err != nil || !strings.EqualFold(p, manifest) {
			return errors.New("未找到匹配的连接配置。")
		}
		return registry.DeleteKey(registry.CURRENT_USER, regKey)
	}
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	for _, name := range []string{"16.png", "48.png", "128.png", "manifest.json", "worker.js", "page.js"} {
		data, err := assets.ReadFile("assets/Chrome/" + name)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(folder, name), data, 0600); err != nil {
			return err
		}
	}
	blob, err := json.Marshal(M{"name": hostName, "description": "Conversation Relay", "path": exe, "type": "stdio", "allowed_origins": []string{chromeOrigin}})
	if err != nil {
		return err
	}
	if err = os.WriteFile(manifest, blob, 0600); err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, regKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err = k.SetStringValue("", manifest); err != nil {
		return err
	}
	if !open(folder) {
		return errors.New("请在文件资源管理器打开 " + folder)
	}
	return nil
}

type desktop struct {
	view   web.WebView
	window uintptr
	lib    Library
	mu     sync.Mutex
	index  map[string]Entry
	dirs   map[string]bool
}
type Request struct {
	Op, Text, Source, PageKey, Folder, Target, ID string
	Tab                                           int
	Connected                                     bool
}

func (d *desktop) handle(r Request) (M, error) {
	switch r.Op {
	case "ready":
		return M{"test": false}, nil
	case "catalog":
		list, notes := d.lib.catalog()
		index := map[string]Entry{}
		items := []M{}
		for _, e := range list {
			index[e.key()] = e
			items = append(items, e.view())
		}
		d.mu.Lock()
		d.index = index
		d.mu.Unlock()
		return M{"items": items, "notes": notes}, nil
	case "tabs":
		return host(M{"op": "tabs"})
	case "read":
		d.mu.Lock()
		item, ok := d.index[r.ID]
		d.mu.Unlock()
		if ok {
			messages, err := d.lib.read(item)
			return M{"messages": messages}, err
		}
		if r.Tab > 0 && pages[r.Source] != "" && r.PageKey != "" {
			return host(M{"op": "read", "source": r.Source, "tab": r.Tab, "pageKey": r.PageKey})
		}
		return nil, errors.New("来源已变化，请刷新。")
	case "install", "remove":
		return M{}, configure(r.Op == "remove")
	case "paste", "copy":
		value, err := clipboard(d.window, r.Op, r.Text)
		return M{"text": value}, err
	case "save", "destination":
		ch := make(chan string, 1)
		d.view.Dispatch(func() { ch <- choose(d.window, r.Op == "save") })
		path := <-ch
		if path == "" {
			return M{"saved": false}, nil
		}
		if r.Op == "save" {
			if !strings.EqualFold(filepath.Ext(path), ".md") {
				return nil, errors.New("请使用 .md 扩展名保存。")
			}
			if err := os.WriteFile(path, []byte(r.Text), 0600); err != nil {
				return nil, errors.New("未能保存文件，请检查目录权限。")
			}
			return M{"saved": true}, nil
		}
		d.mu.Lock()
		d.dirs[path] = true
		d.mu.Unlock()
		return M{"folder": path}, nil
	case "continue":
		if strings.TrimSpace(r.Text) == "" {
			return nil, errors.New("请先选择一段对话。")
		}
		if dest := pages[r.Target]; dest != "" {
			var result M
			if r.Connected && len(r.Text) < 700000 {
				result, _ = host(M{"op": "draft", "source": r.Target, "text": r.Text})
			}
			if result["filled"] == true {
				return M{"note": "草稿已填入网页，核对后再发送。"}, nil
			}
			if _, err := clipboard(d.window, "copy", r.Text); err != nil {
				return nil, err
			}
			if result["opened"] != true {
				open(dest)
			}
			return M{"note": "草稿已复制。请检查目标网页，必要时按 Ctrl+V 粘贴。"}, nil
		}
		if r.Target != "codex" && r.Target != "antigravity" {
			return nil, errors.New("目标无效。")
		}
		if r.Folder != "" {
			d.mu.Lock()
			ok := d.dirs[r.Folder]
			d.mu.Unlock()
			if !ok {
				return nil, errors.New("请重新选择目录。")
			}
			if fi, err := os.Stat(r.Folder); err != nil || !fi.IsDir() {
				return nil, errors.New("项目目录不可用。")
			}
		}
		dest := link(r.Target, r.Text, r.Folder)
		if len(dest) < 30000 && open(dest) {
			return M{"note": "已请求打开目标草稿。请核对后发送，若未填入可点「复制」。"}, nil
		}
		if _, err := clipboard(d.window, "copy", r.Text); err != nil {
			return nil, err
		}
		if len(dest) >= 30000 {
			open(r.Target + "://")
		}
		return M{"note": "已复制草稿，请在目标应用新建对话并按 Ctrl+V。"}, nil
	}
	return nil, errors.New("不支持的操作。")
}
func (d *desktop) show(tab int) {
	d.view.Dispatch(func() {
		if v, _, _ := user.NewProc("IsIconic").Call(d.window); v != 0 {
			user.NewProc("ShowWindow").Call(d.window, 9)
		}
		user.NewProc("SetForegroundWindow").Call(d.window)
		if tab > 0 {
			d.view.Eval("if(window.pickTab){window.pickTab(" + strconv.Itoa(tab) + ")}else{window.waiting=" + strconv.Itoa(tab) + "}")
		} else {
			d.view.Eval("window.returned?.()")
		}
	})
}
func main() {
	runtime.LockOSThread()
	windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32 | windows.LOAD_LIBRARY_SEARCH_APPLICATION_DIR)
	token, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return
	}
	sid = token.User.Sid.String()
	exe, err = os.Executable()
	if err != nil {
		return
	}
	if len(os.Args) > 1 && os.Args[1] == chromeOrigin {
		ln, err := listen("host")
		if err != nil {
			return
		}
		defer ln.Close()
		serveHost(ln, os.Stdin, os.Stdout, func(t int) {
			if !signalUI(t) {
				cmd := exec.Command(exe, "--select", strconv.Itoa(t))
				if cmd.Start() == nil {
					cmd.Process.Release()
				}
			}
		})
		return
	}
	tab := 0
	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "--select" {
			return
		}
		tab, err = strconv.Atoi(os.Args[2])
		if err != nil || tab < 0 || tab > 2147483647 {
			return
		}
	}
	ln, err := listen("ui")
	if err != nil {
		if !signalUI(tab) {
			alert("无法连接到当前用户的对话接力，请先关闭旧窗口后再试。")
		}
		return
	}
	defer ln.Close()
	root, err := os.UserCacheDir()
	if err != nil {
		alert("无法找到本机数据目录。")
		return
	}
	base = filepath.Join(root, "ConversationRelay")
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	codex := os.Getenv("CODEX_HOME")
	if !filepath.IsAbs(codex) {
		codex = filepath.Join(home, ".codex")
	}
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		ret, _ := windows.MessageBox(0, u("需要微软 Edge WebView2 运行时。是否打开微软官方下载页面？"), u("对话接力"), 0x24)
		if ret == 6 {
			open("https://developer.microsoft.com/en-us/microsoft-edge/webview2/")
		}
		return
	}
	if err = os.MkdirAll(base, 0700); err != nil {
		alert("无法创建用户配置目录。")
		return
	}
	view := web.NewWithOptions(web.WebViewOptions{DataPath: filepath.Join(base, "WebView2"), AutoFocus: true, WindowOptions: web.WindowOptions{Title: "对话接力", Width: 1150, Height: 810, Center: true, IconId: 1}})
	if view == nil {
		alert("窗口启动失败，请检查 WebView2 运行时。")
		return
	}
	defer view.Destroy()
	d := desktop{view: view, window: uintptr(view.Window()), lib: Library{codex, filepath.Join(home, ".gemini")}, dirs: map[string]bool{}}
	dpi, _, _ := user.NewProc("GetDpiForWindow").Call(d.window)
	if dpi == 0 {
		dpi = 96
	}
	view.SetSize(int(895*dpi/96), int(580*dpi/96), web.HintMin)
	if dpi > 96 {
		user.NewProc("ShowWindow").Call(d.window, 3)
	}
	secret := nonce()
	view.Bind("relayRequest", func(key string, n int, r Request) {
		if key != secret || n < 1 {
			return
		}
		go func() {
			result, err := d.handle(r)
			reason := ""
			if err != nil {
				reason = err.Error()
			}
			payload, _ := json.Marshal([]any{n, result, reason})
			view.Dispatch(func() { view.Eval("window.relayResult?.(..." + string(payload) + ")") })
		}()
	})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.SetReadDeadline(time.Now().Add(time.Second))
			msg, err := readFrame(c)
			c.Close()
			if err == nil && msg["op"] == "show" && num(msg["tab"]) >= 0 {
				d.show(num(msg["tab"]))
			}
		}
	}()
	page, _ := assets.ReadFile("assets/desktop.html")
	markup := strings.ReplaceAll(string(page), "__RELAY_CAP__", secret)
	markup = strings.ReplaceAll(markup, "__INITIAL_TAB__", strconv.Itoa(tab))
	view.SetHtml(markup)
	view.Run()
}
