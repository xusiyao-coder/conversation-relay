import Foundation

enum Links {
    static let pages = ["gemini":"https://gemini.google.com/app","gpt":"https://chatgpt.com/"]
    static func desktop(_ name:String, _ text:String, _ dir:String = "") throws -> URL {
        guard ["antigravity","codex"].contains(name) else { throw RelayError("无效的目标") }
        var url = URLComponents()
        url.scheme = name
        url.host = name=="codex" ? "new" : "open"
        var args = [URLQueryItem(name:"prompt",value:text)]
        if name=="codex" && !dir.isEmpty && dir.hasPrefix("/") {
            args.append(URLQueryItem(name:"path",value:dir))
        }
        url.queryItems = args
        url.percentEncodedQuery = url.percentEncodedQuery?.replacingOccurrences(of:"+",with:"%2B")
        guard let link=url.url else { throw RelayError("无法创建草稿") }
        return link
    }
}
