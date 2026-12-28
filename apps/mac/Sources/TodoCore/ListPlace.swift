import Foundation

/// The two places a list can be (docs/DATABASE-SETTINGS-PLAN.md).
public enum ListPlace: String, CaseIterable, Sendable, Identifiable {
    case thisMac, online
    public var id: String { rawValue }

    /// `database` as `todo status --json` gives it.
    public init(database: String?) {
        self = (database ?? "local") == "local" ? .thisMac : .online
    }

    public var title: String {
        switch self {
        case .thisMac: "On This Mac"
        case .online: "Online"
        }
    }
}

public enum TargetKind: Sendable { case unknown, webServer, database }

/// An online list as typed in: the address of a web server or of a database,
/// or the parts of the latter. Which of them it is shows from the address, so
/// nobody has to know the difference first.
public struct DatabaseTarget: Equatable, Sendable {
    public var usesParts = false
    public var address = ""
    public var host = "", port = "", database = "", user = ""
    public var password = ""

    public init(address: String = "") { self.address = address }

    public var kind: TargetKind { usesParts ? .database : Self.kind(of: address) }

    /// The same rules as `todo` (internal/weblist, Is).
    public static func kind(of address: String) -> TargetKind {
        let s = address.trimmingCharacters(in: .whitespacesAndNewlines)
        if s.hasPrefix("psql ") { return .database }
        if let scheme = s.range(of: "://") {
            if scheme.upperBound == s.endIndex { return .unknown }  // still typing
            switch s[..<scheme.lowerBound].trimmingCharacters(in: CharacterSet(charactersIn: "'\"")).lowercased() {
            case "https", "http": return .webServer
            case "postgresql", "postgres": return .database
            default: return .unknown
            }
        }
        let host = s.prefix { $0 != "/" }
        let isHost = host.contains(".") && !host.hasSuffix(".") && !host.contains { " @'\"=".contains($0) }
        return isHost ? .webServer : .unknown
    }

    /// There is enough to try it. `todo` has the key or password for the
    /// saved address; of a database in parts it may know it, and says so if not.
    public func isReady(saved: String?) -> Bool {
        kind != .unknown && !isEmpty && (!password.isEmpty || usesParts || isSaved(saved))
    }

    public func isSaved(_ saved: String?) -> Bool { !usesParts && !isEmpty && address == saved }

    public var isEmpty: Bool {
        (usesParts ? host : address).trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    /// The parts that `todo … --stdin` reads.
    public var json: String {
        var o: [String: Any] = [:]
        if usesParts {
            o["host"] = host
            o["user"] = user
            o["database"] = database
            let p = port.trimmingCharacters(in: .whitespaces)
            if !p.isEmpty { o["port"] = Int(p) ?? -1 }  // -1: refused with a clear message
        } else {
            o["address"] = address
        }
        if !password.isEmpty { o["password"] = password }
        let data = (try? JSONSerialization.data(withJSONObject: o)) ?? Data("{}".utf8)
        return String(decoding: data, as: UTF8.self)
    }

    /// Moves a password that was pasted with the address to its own field,
    /// so it doesn't stay readable on screen.
    @discardableResult
    public mutating func hidePassword() -> Bool {
        guard let scheme = address.range(of: "://"),
              let at = address.range(of: "@", options: .backwards), at.lowerBound >= scheme.upperBound else { return false }
        let info = address[scheme.upperBound..<at.lowerBound]
        guard let colon = info.firstIndex(of: ":") else { return false }
        let raw = String(info[info.index(after: colon)...])
        address.removeSubrange(colon..<at.lowerBound)
        // Supabase's placeholder isn't a password.
        guard !raw.isEmpty, raw.uppercased() != "[YOUR-PASSWORD]" else { return false }
        password = raw.removingPercentEncoding ?? raw
        return true
    }
}

public extension Wording {
    /// "no to-dos", "1 to-do", "24 to-dos".
    static func toDos(_ n: Int) -> String { n == 0 ? "no to-dos" : n == 1 ? "1 to-do" : "\(n) to-dos" }
}
