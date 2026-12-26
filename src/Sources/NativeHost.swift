import AppKit

typealias Object = [String:Any]
struct RelayError: Error { let message:String; init(_ m:String){message=m} }

private final class Replies {
    private let condition = NSCondition()
    private var response:Object?, current=""
    func handle(_ data:Object) {
        condition.lock(); defer { condition.unlock() }
        if data["token"] as? String == current { response=data;condition.signal() }
    }
    func query(_ data:Object) throws -> Object {
        condition.lock(); defer { condition.unlock() }
        let until = Date().addingTimeInterval(16)
        current=UUID().uuidString
        response=nil
        var request=data; request["token"]=current
        try Channel.send(STDOUT_FILENO,request)
        while response == nil {
            if !condition.wait(until:until) { return ["error":"网页响应超时，请检查登录状态。"] }
        }
        return response!
    }
}

@main struct NativeHost {
    static func main() throws {
        guard CommandLine.arguments.dropFirst().first == "chrome-extension://\(Channel.extensionID)/" else { exit(1) }
        signal(SIGPIPE,SIG_IGN)
        umask(0o077)
        let fd=try Channel.socketFD()
        let path = Channel.socketPath
        let lockFD = Darwin.open(path+".lock",O_CREAT|O_WRONLY|O_CLOEXEC,0o600)
        guard lockFD>=0, flock(lockFD,LOCK_EX|LOCK_NB)==0 else { exit(1) }
        unlink(path)
        guard try Channel.address({bind(fd,$0,$1)})==0,listen(fd,8)==0 else { exit(1) }
        let replies=Replies()
        DispatchQueue.global(qos:.userInitiated).async {
            while true {
                let client = accept(fd,nil,nil)
                if client<0 { if errno == EINTR { continue }; exit(1) }
                defer { close(client) }
                guard Channel.sameUser(client) else { continue }
                var timeout = timeval(tv_sec:3,tv_usec:0)
                setsockopt(client,SOL_SOCKET,SO_RCVTIMEO,&timeout,socklen_t(MemoryLayout.size(ofValue:timeout)))
                do {
                    let cmd = try Channel.receive(client)
                    guard let op=cmd["op"] as? String, ["tabs","read","draft"].contains(op) else { continue }
                    let result=try replies.query(cmd)
                    try Channel.send(client,result)
                } catch { continue }
            }
        }
        while let data = try? Channel.receive(STDIN_FILENO) {
            if data["op"] as? String == "show", let id = data["tab"] as? Int, id>=0 {
                NSWorkspace.shared.open(URL(string:"dialogrelay://select/\(id)")!)
            } else { replies.handle(data) }
        }
        unlink(path)
    }
}
