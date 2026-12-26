import Foundation
import SQLite3

typealias Object = [String: Any]
struct RelayError: LocalizedError {
    var errorDescription: String?
    init(_ info: String) { errorDescription = info }
}

private final class Reader {
    private var db: OpaquePointer?
    init(_ file: URL) throws {
        let fm = FileManager.default
        guard fm.fileExists(atPath: file.path) else { throw RelayError("未找到本地对话库") }
        // Some closed WAL databases have no -shm. Immutable mode is only used
        // when no WAL file exists and ordinary read-only access failed.
        let result = sqlite3_open_v2(file.path, &db, SQLITE_OPEN_READONLY, nil)
        if result == SQLITE_OK {
            sqlite3_busy_timeout(db, 850)
            if sqlite3_exec(db, "SELECT count(*) FROM sqlite_schema", nil, nil, nil) == SQLITE_OK { return }
        }
        sqlite3_close(db)
        db = nil
        if !fm.fileExists(atPath: file.path + "-wal"),
           sqlite3_open_v2(file.absoluteString + "?immutable=1", &db, SQLITE_OPEN_READONLY | SQLITE_OPEN_URI, nil) == SQLITE_OK { return }
        sqlite3_close(db)
        db = nil
        throw RelayError("暂时无法只读访问对话库，请稍后刷新")
    }
    deinit { sqlite3_close(db) }

    func rows(_ sql: String, _ args: [String] = []) throws -> [[String]] {
        var statement: OpaquePointer?
        guard sqlite3_prepare_v2(db, sql, -1, &statement, nil) == SQLITE_OK else { throw RelayError("对话索引版本不兼容") }
        defer { sqlite3_finalize(statement) }
        for (i, s) in args.enumerated() {
            sqlite3_bind_text(statement, Int32(i+1), s, -1, unsafeBitCast(-1, to: sqlite3_destructor_type.self))
        }
        var rows = [[String]]()
        while true {
            let rc = sqlite3_step(statement)
            if rc == SQLITE_DONE { break }
            guard rc == SQLITE_ROW else { throw RelayError("读取对话索引失败，请刷新后重试") }
            rows.append((0..<sqlite3_column_count(statement)).map {
                if let p = sqlite3_column_text(statement, $0) { return String(cString: p) }
                return ""
            })
        }
        return rows
    }
}

struct Entry {
    let kind: String, uuid: String, title: String, seconds: Double
    var cwd = "", rollout = ""
    var id: String { kind + "/" + uuid }
    var source: String { kind == "codex" ? "codex" : "antigravity" }
    var view: Object {
        ["id":id, "source":source, "title":String(title.prefix(130)),
         "time":seconds * 1000, "cli":kind == "antigravity-cli",
         "folder":cwd.isEmpty ? "" : URL(fileURLWithPath:cwd).lastPathComponent]
    }
}
struct Message {
    let role: String
    let text: String
    var view: Object { ["role":role, "text":text] }
}

struct ConversationLibrary {
    var home = FileManager.default.homeDirectoryForCurrentUser
    var codexDir: URL { home.appendingPathComponent(".codex") }
    func agDB(_ kind:String) -> URL { home.appendingPathComponent(".gemini/\(kind)/conversation_summaries.db") }
    private func dbFile(_ prefix: String) throws -> URL {
        let list = try FileManager.default.contentsOfDirectory(atPath: codexDir.path)
        guard let f = list.filter({$0.hasPrefix(prefix + "_") && $0.hasSuffix(".sqlite")})
            .sorted(by: {$0.localizedStandardCompare($1) == .orderedDescending}).first
        else { throw RelayError("没有可用的 Codex 索引") }
        return codexDir.appendingPathComponent(f)
    }
    func catalog() -> ([Entry], [String]) {
        var all = [Entry](), notes = [String]()
        do {
            let db = try Reader(dbFile("state"))
            let columns = try db.rows("PRAGMA table_info(threads)").map { $0[1] }
            let title = columns.contains("name") ? "COALESCE(NULLIF(TRIM(name), ''),title)" : "title"
            let q = """
              SELECT id,substr(\(title),1,130),updated_at,cwd,rollout_path FROM threads
              WHERE archived=0 AND source NOT LIKE '%subagent%' AND source != 'review'
              ORDER BY updated_at DESC
            """
            for r in try db.rows(q) {
                let title = r[1].trimmingCharacters(in:.whitespacesAndNewlines)
                all.append(Entry(kind:"codex", uuid:r[0], title:title.isEmpty ? "Codex 对话" : title, seconds:Double(r[2]) ?? 0, cwd:r[3], rollout:r[4]))
            }
        } catch { notes.append("Codex · " + error.localizedDescription) }
        var seen = Set<String>()
        for kind in ["antigravity","antigravity-cli"] {
            if kind.hasSuffix("cli") && !FileManager.default.fileExists(atPath:agDB(kind).path) { continue }
            do {
                let db = try Reader(agDB(kind))
                let rows = try db.rows("""
                  SELECT conversation_id,substr(COALESCE(NULLIF(trim(title),''),preview),1,130),
                  strftime('%s',last_modified_time),workspace_uris FROM conversation_summaries
                  WHERE nesting_depth=0 AND step_count>0 ORDER BY last_modified_time DESC
                """)
                for r in rows where !seen.contains(r[0]) {
                    if kind.hasSuffix("cli"), !FileManager.default.fileExists(atPath: home.appendingPathComponent(".gemini/\(kind)/conversations/\(r[0]).db").path) { continue }
                    seen.insert(r[0])
                    let folder = (try? JSONDecoder().decode([String].self, from:Data(r[3].utf8)))?.first
                    let url = folder.flatMap { URL(string:$0) }
                    all.append(Entry(kind:kind, uuid:r[0], title:r[1].isEmpty ? "Antigravity 对话" : r[1],
                                     seconds:Double(r[2]) ?? 0, cwd:url?.isFileURL == true ? url!.path : ""))
                }
            } catch { notes.append("Antigravity\(kind.hasSuffix("cli") ? " CLI" : "") · " + error.localizedDescription) }
        }
        return (all.sorted { $0.seconds > $1.seconds }, notes)
    }

    func read(_ entry: Entry) throws -> [Message] {
        let messages = entry.source == "codex" ? try codex(entry) : try antigravity(entry)
        if messages.isEmpty { throw RelayError("暂未找到可用的文字消息。可刷新重试，或复制原对话后按 ⌘V。") }
        return messages
    }

    private func codexItem(_ d: Object) -> Message? {
        guard let kind = (d["type"] as? String)?.lowercased(),
              kind == "usermessage" || kind == "agentmessage" else { return nil }
        let isUser = kind == "usermessage"
        if !isUser, let phase = d["phase"] as? String, phase != "final_answer" && phase != "finalAnswer" { return nil }
        let parts = d["content"] as? [Object] ?? []
        let body = parts.compactMap { part -> String? in
            switch part["type"] as? String {
            case "text","output_text","input_text": return part["text"] as? String
            case "localImage","local_image","image": return "[图片未随对话转移]"
            default: return nil
            }
        }.joined(separator:"\n")
        var text = (d["text"] as? String ?? body).trimmingCharacters(in:.whitespacesAndNewlines)
        if text.hasPrefix("<send_user_message_question_reply>") {
            text = text.replacingOccurrences(of:"<send_user_message_question_reply>",with:"")
                .replacingOccurrences(of:"</send_user_message_question_reply>",with:"").trimmingCharacters(in:.whitespacesAndNewlines)
        }
        guard !text.isEmpty else { return nil }
        return Message(role:isUser ? "user" : "assistant", text:text)
    }

    private func codex(_ entry: Entry) throws -> [Message] {
        if let db = try? Reader(dbFile("thread_history")),
           let items = try? db.rows("SELECT item_json FROM thread_items WHERE thread_id=? AND item_type IN ('userMessage','agentMessage') ORDER BY rollout_ordinal", [entry.uuid]) {
            let result = items.compactMap { row -> Message? in
                guard let d = try? JSONSerialization.jsonObject(with:Data(row[0].utf8)) as? Object else { return nil }
                return codexItem(d)
            }
            if !result.isEmpty { return result }
        }
        // Fallback for builds without the thread projection. Accept only the
        // public, completed messages inside this thread's local session file.
        let file = URL(fileURLWithPath:entry.rollout).resolvingSymlinksInPath()
        let root = codexDir.appendingPathComponent("sessions").resolvingSymlinksInPath().path + "/"
        guard file.path.hasPrefix(root), file.lastPathComponent.hasSuffix(entry.uuid + ".jsonl"),
              let input = fopen(file.path,"r") else { throw RelayError("这条对话没有可用的本地消息，请在 Codex 打开后重试。") }
        var buf: UnsafeMutablePointer<CChar>?
        var cap = 0
        defer { free(buf); fclose(input) }
        var result = [Message]()
        while true {
            let n = getline(&buf,&cap,input)
            if n < 0 { break }
            guard let buf, n < 16_000_000, strstr(buf,"event_msg") != nil,
                  let line = try? JSONSerialization.jsonObject(with:Data(bytes:buf,count:n)) as? Object,
                  line["type"] as? String == "event_msg", let p = line["payload"] as? Object else { continue }
            switch p["type"] as? String {
            case "item_completed":
                if let d = p["item"] as? Object, let item = codexItem(d) { result.append(item) }
            case "user_message","agent_message":
                if let s = p["message"] as? String {
                    var item = p
                    item["type"] = p["type"] as? String == "user_message" ? "userMessage" : "agentMessage"
                    item["text"] = s
                    if let m = codexItem(item) { result.append(m) }
                }
            default: break
            }
        }
        return result
    }

    private func antigravity(_ entry:Entry) throws -> [Message] {
        let db = try Reader(agDB(entry.kind))
        let rows = try db.rows("""
            SELECT user_step_byte_offsets,user_body,agent_step_byte_offsets,agent_body
            FROM conversations_fts WHERE conversation_id=? AND chunk_index>=0 ORDER BY chunk_index
            """,[entry.uuid])
        var parts = [(Int, Message)]()
        for r in rows {
            for i in [0,2] where !r[i+1].trimmingCharacters(in:.whitespacesAndNewlines).isEmpty {
                let offsets = try JSONDecoder().decode([[Int]].self, from:Data(r[i].utf8))
                let data = Array(r[i+1].utf8)
                guard !offsets.isEmpty, offsets.allSatisfy({ $0.count == 2 }) else { throw RelayError("Antigravity 对话索引格式有变化") }
                for (n, off) in offsets.enumerated() {
                    let end = n+1 < offsets.count ? offsets[n+1][1] : data.count
                    guard off[1] >= 0, off[1] <= end, end <= data.count, let part = String(bytes:data[off[1]..<end],encoding:.utf8) else {
                        throw RelayError("Antigravity 对话索引尚未就绪，请稍后刷新。")
                    }
                    let s = part.trimmingCharacters(in:.whitespacesAndNewlines)
                    if !s.isEmpty { parts.append((off[0],Message(role:i==0 ? "user" : "assistant", text:s))) }
                }
            }
        }
        return parts.sorted { $0.0 < $1.0 }.map { $0.1 }
    }
}
