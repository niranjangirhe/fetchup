import Foundation

/// One agent in `todo status --json`.
public struct AgentStatus: Decodable, Sendable, Identifiable, Equatable {
    public let agent: String
    public let name: String
    public let installed: Bool
    public let configured: Bool
    public let configPath: String
    public let problem: String?
    /// Set up, but without the guide for agents (from before 0.6).
    public let needsGuide: Bool?
    public var id: String { agent }

    public init(agent: String, name: String, installed: Bool, configured: Bool, configPath: String = "", problem: String? = nil, needsGuide: Bool? = nil) {
        self.agent = agent
        self.name = name
        self.installed = installed
        self.configured = configured
        self.configPath = configPath
        self.problem = problem
        self.needsGuide = needsGuide
    }

    /// What setup would do something for.
    public var wantsSetup: Bool { (installed && !configured) || needsGuide == true }

    /// Its box during setup: ticked if installed, unless the person unticked it.
    public func isTicked(leavingOut leftOut: Set<String>) -> Bool {
        configured || (installed && !leftOut.contains(agent))
    }
}

/// What people see as one app: Claude has a chat and Claude Code, Antigravity
/// an app and an IDE, and each of these is connected by itself.
public struct AgentGroup: Sendable, Identifiable {
    private struct Family: Sendable {
        let name: String
        let parts: [(agent: String, part: String)]
    }

    private static let families = [
        Family(name: "Claude", parts: [("claude-desktop", "Chat"), ("claude-code", "Claude Code")]),
        Family(name: "Codex", parts: [("codex", "Codex")]),
        Family(name: "Antigravity", parts: [("antigravity", "App"), ("antigravity-ide", "IDE")]),
    ]

    public let name: String
    /// The ones on this Mac.
    public let members: [AgentStatus]
    private let parts: [(agent: String, part: String)]
    public var id: String { name }

    private init(name: String, parts: [(agent: String, part: String)], members: [AgentStatus]) {
        // With only the IDE there, "Antigravity" would be the wrong name.
        self.name = name == "Antigravity" && members.count == 1 ? members[0].name : name
        self.parts = parts
        self.members = members
    }

    public var hasParts: Bool { members.count > 1 }
    public func partName(_ a: AgentStatus) -> String { parts.first { $0.agent == a.agent }?.part ?? a.name }
    public var isOn: Bool { members.contains(where: \.configured) }
    public var problem: String? { members.compactMap(\.problem).first }
    public var needGuide: [AgentStatus] { members.filter { $0.needsGuide == true } }

    /// "Chat and Claude Code": which parts these are; "" if the name says it.
    public func names(of some: [AgentStatus]) -> String {
        if some.isEmpty || (some.count == 1 && !hasParts && name != "Claude") { return "" }
        return Wording.allOf(some.map(partName))
    }

    /// Under the name in Settings.
    public func says(toReopen: Set<String>) -> String {
        if let problem { return problem }
        let on = members.filter(\.configured)
        if on.isEmpty { return "Not connected" }
        if on.contains(where: { toReopen.contains($0.agent) }) { return "Quit \(name) and open it again to finish" }
        if !needGuide.isEmpty { return "Works, but doesn’t have the guide for AI apps yet" }
        let names = names(of: on)
        return names.isEmpty ? "Connected" : (on.count < members.count ? "Only " : "") + names
    }

    public func isWarning(toReopen: Set<String>) -> Bool {
        problem != nil || members.contains { $0.configured && toReopen.contains($0.agent) }
    }

    /// What a click on the app's switch changes.
    public func toSwitch(on: Bool) -> [AgentStatus] {
        members.filter { on ? $0.installed && !$0.configured : $0.configured }
    }

    /// The apps on this Mac.
    public static func from(_ agents: [AgentStatus]?) -> [AgentGroup] {
        let there = (agents ?? []).filter { $0.installed || $0.configured }
        var groups: [AgentGroup] = []
        for f in families {
            let members = f.parts.compactMap { p in there.first { $0.agent == p.agent } }
            if !members.isEmpty { groups.append(AgentGroup(name: f.name, parts: f.parts, members: members)) }
        }
        // One that this app doesn't know yet, from a newer `todo`.
        for a in there where !families.contains(where: { f in f.parts.contains { $0.agent == a.agent } }) {
            groups.append(AgentGroup(name: a.name, parts: [(a.agent, a.name)], members: [a]))
        }
        return groups
    }

    /// "Codex and Antigravity": the ones that aren't on this Mac.
    public static func notHere(_ agents: [AgentStatus]?) -> String {
        let here = Set(from(agents).flatMap(\.members).map(\.agent))
        return Wording.allOf(families.filter { f in !f.parts.contains { here.contains($0.agent) } }.map(\.name))
    }
}
