import AppKit
import WebKit
import UniformTypeIdentifiers

private let fm = FileManager.default
private let ws = NSWorkspace.shared
private let resources = Bundle.main.resourceURL!
private let webRoot = resources.appendingPathComponent("Web")
private let lib = ConversationLibrary()

private func copyDraft(_ text:String) {
    NSPasteboard.general.prepareForNewContents(with:.currentHostOnly)
    NSPasteboard.general.setString(text, forType:.string)
}

private func pageURL(_ dest:String) -> URL? {
    guard let url = Links.pages[dest] else { return nil }
    return URL(string:url)
}
private func appURL(_ dest:String) -> URL? {
    let id = dest == "antigravity" ? "com.google.antigravity" : "com.openai.codex"
    let active = NSRunningApplication.runningApplications(withBundleIdentifier:id).compactMap(\.bundleURL)
    let url = URL(fileURLWithPath:dest=="antigravity" ? "/Applications/Antigravity.app" : "/Applications/Codex.app")
    if let current = active.first(where: { $0.path == url.path }) ?? active.first { return current }
    if Bundle(url:url)?.bundleIdentifier == id { return url }
    return ws.urlForApplication(withBundleIdentifier:id)
}

private final class WindowGrip:NSView {
    override var mouseDownCanMoveWindow:Bool { true }
    override func mouseDown(with event:NSEvent) { window?.performDrag(with:event) }
}

@main final class App: NSObject, NSApplicationDelegate, WKScriptMessageHandlerWithReply, WKNavigationDelegate, NSWindowDelegate {
    private var window:NSWindow!
    private var web:WKWebView!
    private let worker = DispatchQueue(label:"relay.library",qos:.userInitiated)
    private var index = [String:Entry]()
    private var desiredTab:Int?
    private var ready=false
    private var folderCache = Set<String>()
    private var testing: Bool {
        #if CHECKS
        return true
        #else
        return false
        #endif
    }
    private var testingDir:URL { Bundle.main.bundleURL.deletingLastPathComponent() }
    static func main() {
        if CommandLine.arguments.contains("--prepare-chrome") {
            do { try installBridge(reveal:false);print("Chrome connection files prepared");return }
            catch { print(error.localizedDescription);exit(1) }
        }
        let app=NSApplication.shared
        let delegate=App()
        app.delegate=delegate
        app.setActivationPolicy(.regular)
        withExtendedLifetime(delegate) { app.run() }
    }
    func applicationDidFinishLaunching(_ notification:Notification) {
        setupMenu()
        let cfg = WKWebViewConfiguration()
        cfg.websiteDataStore = .nonPersistent()
        #if CHECKS
        let script = try! String(contentsOf:resources.appendingPathComponent("interface.js"),encoding:.utf8)
        cfg.userContentController.addUserScript(WKUserScript(source:script,injectionTime:.atDocumentStart,forMainFrameOnly:true))
        DispatchQueue.main.asyncAfter(deadline:.now()+20) { print("Interface checks timed out");exit(1) }
        #endif
        cfg.userContentController.addScriptMessageHandler(self,contentWorld:.page,name:"relay")
        let desktop = NSScreen.main?.visibleFrame.size ?? CGSize(width:1400,height:960)
        let rect=NSRect(x:0,y:0,width:min(1150,desktop.width-56),height:min(774,desktop.height-60))
        window=NSWindow(contentRect:rect,styleMask:[.titled,.closable,.resizable,.miniaturizable,.fullSizeContentView],backing:.buffered,defer:false)
        window.title="对话接力"
        window.titleVisibility = .hidden
        window.titlebarAppearsTransparent=true
        window.minSize=CGSize(width:920,height:610)
        window.isReleasedWhenClosed=false
        window.backgroundColor=NSColor(calibratedRed:0.963,green:0.967,blue:0.985,alpha:1)
        window.delegate=self
        web=WKWebView(frame:rect, configuration:cfg)
        web.navigationDelegate=self
        web.allowsMagnification=false
        web.setValue(false, forKey:"drawsBackground")
        window.contentView=web
        let grip=WindowGrip(frame:NSRect(x:85,y:web.isFlipped ? 0 : rect.height-23,width:rect.width-85,height:23))
        grip.autoresizingMask=web.isFlipped ? [.width,.maxYMargin] : [.width,.minYMargin]
        web.addSubview(grip)
        window.center()
        if !testing { window.setFrameAutosaveName("ConversationRelay") }
        web.loadFileURL(webRoot.appendingPathComponent("index.html"),allowingReadAccessTo:webRoot)
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps:true)
        NotificationCenter.default.addObserver(self,selector:#selector(didBecomeActive),name:NSApplication.didBecomeActiveNotification,object:nil)
    }
    func applicationShouldTerminateAfterLastWindowClosed(_ sender:NSApplication)->Bool { true }
    func applicationShouldHandleReopen(_ sender:NSApplication,hasVisibleWindows flag:Bool)->Bool {
        window.makeKeyAndOrderFront(nil)
        return true
    }
    func application(_ application:NSApplication,open urls:[URL]) {
        guard let url=urls.first, url.scheme=="dialogrelay",url.host=="select", let tab=Int(url.lastPathComponent),tab>=0 else { return }
        desiredTab=tab
        window?.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps:true)
        if ready { selectTab() }
    }
    private func selectTab() {
        if let tab=desiredTab {
            desiredTab=nil
            web.evaluateJavaScript("window.pickTab(\(tab))")
        }
    }
    @objc func didBecomeActive() {
        if ready && !testing { web.evaluateJavaScript("window.returned()") }
    }
    func webView(_ webView:WKWebView,decidePolicyFor nav:WKNavigationAction,decisionHandler:@escaping (WKNavigationActionPolicy)->Void) {
        let url = nav.request.url
        let allowed = url?.isFileURL == true && url?.standardizedFileURL.path == webRoot.appendingPathComponent("index.html").standardizedFileURL.path
        decisionHandler(allowed ? .allow : .cancel)
    }
    func webViewWebContentProcessDidTerminate(_ webView:WKWebView) { ready=false;webView.reload() }
    private func setupMenu() {
        let main=NSMenu()
        func menu(_ name:String)->NSMenu {
            let root=NSMenuItem()
            main.addItem(root)
            let sub=NSMenu(title:name);root.submenu=sub;return sub
        }
        let app=menu("对话接力")
        app.addItem(withTitle:"关于对话接力",action:#selector(NSApplication.orderFrontStandardAboutPanel(_:)),keyEquivalent:"")
        app.addItem(.separator())
        app.addItem(withTitle:"隐藏对话接力",action:#selector(NSApplication.hide(_:)),keyEquivalent:"h")
        app.addItem(withTitle:"退出对话接力",action:#selector(NSApplication.terminate(_:)),keyEquivalent:"q")
        let file=menu("对话")
        for (label,cmd,key) in [("导入对话","import","n"),("从文件导入…","file","o"),("刷新列表","refresh","r"),("查找对话","search","f"),("预览草稿","preview","p"),("在目标中继续","send","\r")] {
            let item=file.addItem(withTitle:label,action:#selector(command(_:)),keyEquivalent:key)
            item.target=self;item.representedObject=cmd
        }
        file.addItem(.separator())
        file.addItem(withTitle:"关闭",action:#selector(NSWindow.performClose(_:)),keyEquivalent:"w")
        let edit=menu("编辑")
        NSEvent.addLocalMonitorForEvents(matching:.keyDown) { [weak self] event in
            guard event.modifierFlags.intersection(.deviceIndependentFlagsMask) == .command,
                  event.charactersIgnoringModifiers == "v", let self=self,
                  self.window.isKeyWindow, self.window.attachedSheet == nil else { return event }
            self.web.evaluateJavaScript("window.routePaste()") { result,_ in
                if result as? Bool != true { NSApp.sendAction(#selector(NSText.paste(_:)),to:nil,from:self) }
            }
            return nil
        }
        for (name,selector,key) in [("撤销","undo:","z"),("重做","redo:","Z"),("剪切","cut:","x"),("复制","copy:","c"),("粘贴","paste:","v"),("全选","selectAll:","a")] {
            edit.addItem(withTitle:name,action:NSSelectorFromString(selector),keyEquivalent:key)
        }
        let window=menu("窗口")
        window.addItem(withTitle:"最小化",action:#selector(NSWindow.performMiniaturize(_:)),keyEquivalent:"m")
        window.addItem(withTitle:"缩放",action:#selector(NSWindow.performZoom(_:)),keyEquivalent:"")
        let help=menu("帮助")
        help.addItem(withTitle:"对话接力使用说明",action:#selector(guide),keyEquivalent:"").target=self
        NSApp.windowsMenu=window;NSApp.mainMenu=main
    }
    @objc func guide() {
        ws.open(resources.appendingPathComponent("guide.html"))
    }
    @objc func command(_ sender:NSMenuItem) {
        guard ready, let cmd=sender.representedObject as? String else { return }
        web.evaluateJavaScript("window.menuAction('\(cmd)')")
    }

    typealias Reply = (Any?,String?)->Void
    private func work(_ reply:@escaping Reply, _ block:@escaping ()throws->Object) {
        worker.async {
            do {
                let output=try block()
                DispatchQueue.main.async { reply(output,nil) }
            } catch { DispatchQueue.main.async { reply(nil,error.localizedDescription) } }
        }
    }
    func userContentController(_ userContentController:WKUserContentController,didReceive message:WKScriptMessage,replyHandler reply:@escaping Reply) {
        guard message.frameInfo.isMainFrame,
              message.frameInfo.request.url?.isFileURL == true,
              let req=message.body as? Object, let op=req["op"] as? String else { reply(nil,"请求无效");return }
        let text=req["text"] as? String ?? ""
        if testing && !["ready","drag","test","tabs","catalog"].contains(op) { reply(nil,"测试模式");return }
        switch op {
        #if CHECKS
        case "test":
            let label = req["name"] as? String ?? ""
            if label=="ok" { print("WebKit checks passed"); exit(0) }
            if label=="failed" { print("WebKit checks failed",text);exit(1) }
            guard ["main","edit","small","connect"].contains(label) else { exit(1) }
            print(label,text)
            if label=="small" { window.setContentSize(NSSize(width:924,height:612)) }
            DispatchQueue.main.asyncAfter(deadline:.now()+0.35){
                self.web.takeSnapshot(with:nil) { image,error in
                    guard let bytes=image?.tiffRepresentation,let png=NSBitmapImageRep(data:bytes)?.representation(using:.png,properties:[:]) else {print("Snapshot failed");exit(1)}
                    try! png.write(to:self.testingDir.appendingPathComponent(label+".png"))
                    reply([:],nil)
                }
            }
        #endif
        case "ready":
            ready=true
            reply(["test":testing],nil)
            DispatchQueue.main.async { self.selectTab() }
        case "catalog":
            if testing { reply(["items":[],"notes":[]],nil);return }
            work(reply) {
                let (list,issues)=lib.catalog()
                self.index=Dictionary(list.map{($0.id,$0)},uniquingKeysWith:{a,_ in a})
                return ["items":list.map(\.view),"notes":issues]
            }
        case "tabs":
            if testing { reply(["tabs":[]],nil);return }
            work(reply) { try Channel.call(["op":"tabs"]) }
        case "read":
            let key=req["id"] as? String ?? ""
            work(reply) {
                if let t=self.index[key] { return ["messages":try lib.read(t).map(\.view)] }
                if let tab=req["tab"] as? Int, let source=req["source"] as? String, pageURL(source) != nil {
                    return try Channel.call(["op":"read","source":source,"tab":tab,"pageKey":req["pageKey"] as? String ?? ""])
                }
                throw RelayError("会话已变更，请刷新后重试")
            }
        case "copy":
            copyDraft(text); reply([:],nil)
        case "paste":
            reply(["text":NSPasteboard.general.string(forType:.string) ?? ""],nil)
        case "install":
            do { try App.installBridge(reveal:true); reply([:],nil) }
            catch { reply(nil,"无法准备扩展 · "+error.localizedDescription) }
        case "destination":
            let p=NSOpenPanel()
            p.canChooseDirectories=true;p.canChooseFiles=false;p.prompt="选为 Codex 工作目录"
            p.beginSheetModal(for:window) { result in
                if result == .OK, let path=p.url?.path { self.folderCache.insert(path);reply(["folder":path],nil) }
                else { reply([:],nil) }
            }
        case "file":
            let panel=NSOpenPanel()
            panel.allowedContentTypes=[.plainText,UTType(filenameExtension:"md") ?? .text]
            panel.beginSheetModal(for:window) { response in
                guard response == .OK, let url=panel.url else { reply([:],nil); return }
                do {
                    if (try url.resourceValues(forKeys:[.fileSizeKey]).fileSize ?? 0) > 6_000_000 { throw RelayError("请导入小于 6 MB 的文件。") }
                    let text=try String(contentsOf:url,encoding:.utf8)
                    reply(["text":text,"name":url.deletingPathExtension().lastPathComponent],nil)
                } catch { reply(nil,"请使用 UTF-8 编码的 Markdown 或文本文件。"+error.localizedDescription) }
            }
        case "save":
            let panel=NSSavePanel()
            panel.nameFieldStringValue="接力记录.md"
            panel.beginSheetModal(for:window) { result in
                guard result == .OK, let url=panel.url else { reply(["saved":false],nil);return }
                do { try text.write(to:url,atomically:true,encoding:.utf8);reply(["saved":true],nil) }
                catch { reply(nil,error.localizedDescription) }
            }
        case "continue":
            guard let dest=req["target"] as? String, !text.isEmpty else { reply(nil,"请先选择一条对话。");return }
            if let page = pageURL(dest) {
                let connected=req["connected"] as? Bool == true
                openPage(page,dest,text,connected,reply)
                return
            }
            guard ["antigravity","codex"].contains(dest),let application=appURL(dest) else {
                reply(nil,"未找到目标应用，请复制草稿后手动打开。");return
            }
            do {
                let folder = req["folder"] as? String ?? ""
                if !folder.isEmpty && (!folderCache.contains(folder) || !fm.fileExists(atPath:folder)) {
                    throw RelayError("请重新选择可用的项目目录。")
                }
                let link = try Links.desktop(dest,text,folder)
                let config = NSWorkspace.OpenConfiguration()
                if link.absoluteString.utf8.count > 63000 {
                    copyDraft(text)
                    ws.openApplication(at:application,configuration:config) { _,_ in
                        reply(["copied":true,"note":"长对话已复制，在目标中新建对话后按 ⌘V。"],nil)
                    }
                } else {
                    ws.open([link],withApplicationAt:application,configuration:config) { _,error in
                        DispatchQueue.main.async {
                            if error != nil {
                                copyDraft(text)
                                reply(["copied":true,"note":"未能预填，已复制草稿。请在目标中按 ⌘V。"],nil)
                            } else { reply(["note":"已请求打开草稿，请在目标中核对后发送。"],nil) }
                        }
                    }
                }
            } catch { reply(nil,error.localizedDescription) }
        default: reply(nil,"不支持的操作")
        }
    }
    private func openPage(_ page:URL,_ dest:String,_ text:String,_ connected:Bool,_ reply:@escaping Reply) {
        DispatchQueue.global(qos:.userInitiated).async {
            var result:Object=[:]
            if connected, text.utf8.count<700000 {
                do { result=try Channel.call(["op":"draft","source":dest,"text":text]) }
                catch { result=["error":error.localizedDescription,"opened":false] }
            }
            let response=result
            DispatchQueue.main.async {
                if response["filled"] as? Bool == true {
                    reply(["note":"草稿已填入网页，确认后再发送。"],nil)
                } else {
                    copyDraft(text)
                    if response["opened"] as? Bool != true { ws.open(page) }
                    let note = (response["error"] as? String ?? "")+"草稿已复制，按 ⌘V 粘贴。"
                    reply(["note":note,"copied":true],nil)
                }
            }
        }
    }
    private static func installBridge(reveal:Bool) throws {
        let parent = Channel.root
        let folder=parent.appendingPathComponent("浏览器扩展",isDirectory:true)
        let helper=parent.appendingPathComponent("RelayHost")
        let hosts=fm.homeDirectoryForCurrentUser.appendingPathComponent("Library/Application Support/Google/Chrome/NativeMessagingHosts",isDirectory:true)
        for dir in [parent,folder,hosts] { try fm.createDirectory(at:dir,withIntermediateDirectories:true,attributes:[.posixPermissions:0o700]) }
        let source=resources.appendingPathComponent("Chrome")
        for f in try fm.contentsOfDirectory(at:source,includingPropertiesForKeys:nil) where !f.lastPathComponent.hasPrefix(".") {
            try Data(contentsOf:f).write(to:folder.appendingPathComponent(f.lastPathComponent),options:.atomic)
        }
        let exe=Bundle.main.executableURL!.deletingLastPathComponent().appendingPathComponent("RelayHost")
        try Data(contentsOf:exe).write(to:helper,options:.atomic)
        try fm.setAttributes([.posixPermissions:0o700],ofItemAtPath:helper.path)
        let manifest:Object=["name":Channel.name,"description":"对话接力 · 本机连接","type":"stdio","path":helper.path,"allowed_origins":["chrome-extension://\(Channel.extensionID)/"]]
        try JSONSerialization.data(withJSONObject:manifest,options:.prettyPrinted).write(to:hosts.appendingPathComponent(Channel.name+".json"),options:.atomic)
        guard reveal else { return }
        if let chrome = ws.urlForApplication(withBundleIdentifier:"com.google.Chrome") {
            let config = NSWorkspace.OpenConfiguration()
            ws.open([URL(string:"chrome://extensions/")!],withApplicationAt:chrome,configuration:config)
        }
        ws.activateFileViewerSelecting([folder])
    }
}

