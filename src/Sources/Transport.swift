import Foundation
import Darwin

enum Channel {
    static let extensionID = "hifolbdkffmjelhppmhpmjlpdlploddd"
    static let name = "local.relay.conversations"
    static let root: URL = {
        let parent = FileManager.default.urls(for:.applicationSupportDirectory, in:.userDomainMask).first!
        return parent.appendingPathComponent("ConversationRelay", isDirectory:true)
    }()
    static var socketPath: String { root.appendingPathComponent("chrome.sock").path }
    static let disconnected = RelayError("Chrome 扩展未连接，请点一下扩展图标或使用粘贴导入。")
    static func socketFD() throws -> Int32 {
        let fd = socket(AF_UNIX,SOCK_STREAM,0)
        guard fd >= 0 else { throw disconnected }
        var timeout = timeval(tv_sec:18,tv_usec:0)
        var one:Int32 = 1
        setsockopt(fd, SOL_SOCKET, SO_NOSIGPIPE, &one, socklen_t(MemoryLayout.size(ofValue:one)))
        setsockopt(fd, SOL_SOCKET, SO_RCVTIMEO, &timeout, socklen_t(MemoryLayout.size(ofValue:timeout)))
        setsockopt(fd, SOL_SOCKET, SO_SNDTIMEO, &timeout, socklen_t(MemoryLayout.size(ofValue:timeout)))
        return fd
    }
    static func address(_ body: (UnsafePointer<sockaddr>, socklen_t) -> Int32) throws -> Int32 {
        var addr = sockaddr_un()
        let path = Array(socketPath.utf8CString)
        let size = MemoryLayout<sockaddr_un>.size
        guard path.count <= MemoryLayout.size(ofValue:addr.sun_path) else { throw disconnected }
        addr.sun_family = sa_family_t(AF_UNIX); addr.sun_len = UInt8(size)
        withUnsafeMutableBytes(of:&addr.sun_path) { target in path.withUnsafeBytes { target.copyMemory(from:$0) } }
        return withUnsafePointer(to:&addr) { p in
            p.withMemoryRebound(to:sockaddr.self,capacity:1) { body($0,socklen_t(size)) }
        }
    }
    static func sameUser(_ fd: Int32) -> Bool {
        var uid:uid_t=0, gid:gid_t=0
        return getpeereid(fd,&uid,&gid)==0 && uid==getuid()
    }
    static func readData(_ fd:Int32,_ size:Int) throws -> Data {
        var data = Data(count:size)
        try data.withUnsafeMutableBytes { buffer in
            var pos=0
            while pos<size {
                let amount = Darwin.read(fd,buffer.baseAddress!.advanced(by:pos),size-pos)
                if amount < 0 && errno == EINTR { continue }
                guard amount>0 else { throw disconnected }
                pos+=amount
            }
        }
        return data
    }
    static func receive(_ fd:Int32) throws -> Object {
        let header = try readData(fd,4)
        let n = header.withUnsafeBytes { Int($0.loadUnaligned(as:UInt32.self)) }
        guard n>0, n<12*1024*1024,
              let d = try JSONSerialization.jsonObject(with:readData(fd,n)) as? Object else { throw disconnected }
        return d
    }
    static func send(_ fd:Int32, _ obj:Object) throws {
        let body = try JSONSerialization.data(withJSONObject:obj, options:[.withoutEscapingSlashes])
        guard body.count < (fd==STDOUT_FILENO ? 1_048_576 : 12*1024*1024) else { throw RelayError("对话过长，请精简后再试。") }
        var size = UInt32(body.count)
        var data = withUnsafeBytes(of:&size) { Data($0) }
        data.append(body)
        try data.withUnsafeBytes { b in
            var pos=0
            while pos<b.count {
                let n=Darwin.write(fd,b.baseAddress!.advanced(by:pos),b.count-pos)
                if n<0 && errno==EINTR { continue }
                guard n>0 else { throw disconnected }
                pos+=n
            }
        }
    }
    static func call(_ obj:Object) throws -> Object {
        let fd=try socketFD()
        defer { close(fd) }
        guard try address({ connect(fd,$0,$1) }) == 0 && sameUser(fd) else { throw disconnected }
        try send(fd,obj)
        let response = try receive(fd)
        if obj["op"] as? String != "draft", let reason = response["error"] as? String { throw RelayError(reason) }
        return response
    }
}
