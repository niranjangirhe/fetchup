import Observation
import TodoCore

/// Moving the list to another place: the form for an online one, testing it,
/// the question, switching, and bringing the to-dos along. Used by Settings ›
/// Your List and by setup.
@MainActor
@Observable
final class ListMover {
    enum Outcome {
        case good(String)
        case bad(DatabaseProblem)
    }

    var target = DatabaseTarget()
    /// The password was taken out of the address that was pasted.
    var movedPassword = false
    /// The form for an online list is open.
    var connecting = false
    /// A move that was tested and waits for a yes.
    var confirm: Move?
    /// Why the last test or move didn't work.
    var result: Outcome?
    /// How the last move went; stays until something else is begun.
    var moved: Outcome?
    /// What is going on, or nil.
    private(set) var doing: String?
    var working: Bool { doing != nil }

    private static let connectingText = "Connecting…"

    /// A free host stops a server that nobody uses.
    var mayBeAsleep: Bool { doing == Self.connectingText && connecting && target.kind == .webServer }

    private var state: AppState { .shared }

    /// The user's list that isn't in use: on this Mac, or online if one was
    /// used before.
    static func other(_ state: AppState) -> ListPlace? {
        switch state.place {
        case .online: .thisMac
        case .thisMac: state.status?.onlineAddress == nil ? nil : .online
        }
    }

    var canConnect: Bool { !working && !state.busy && state.status != nil && target.isReady(saved: state.status?.onlineAddress) }

    /// "Set Up…" and "Change…": opens the form, with the address that is used
    /// or was used before.
    func begin() {
        guard !working else { return }
        result = nil
        moved = nil
        movedPassword = false
        target = DatabaseTarget(address: state.status?.onlineAddress ?? "")
        connecting = true
    }

    func cancel() {
        guard !working else { return }
        connecting = false
        result = nil
        target = DatabaseTarget()
    }

    /// The form's Connect. It asks only if the list in use has to-dos, or
    /// can't be read, so that none are left behind silently, or if other
    /// devices with an older version would lose the new list. The same list
    /// with a new key or password needs no question.
    func connect() async {
        guard canConnect else { return }
        let same = state.place == .online && !target.usesParts && target.address == state.status?.onlineAddress
        guard let move = await prepare(.online) else { return }
        var nothingLeft = false
        if case .success(let a) = move.new { nothingLeft = (a.items ?? 0) + (a.skipped ?? 0) == 0 }
        guard !move.upgrade, same || nothingLeft else {
            confirm = move
            return
        }
        guard await go(move, bring: false) else { return }
        let n = move.items ?? 0
        moved = .good("Connected. " + (n == 0 ? "This list has no to-dos yet." : "This list has \(Wording.toDos(n))."))
    }

    /// "Use the list on this Mac instead": always asks.
    func switchBack() async {
        guard !working else { return }
        result = nil
        confirm = await prepare(.thisMac)
    }

    private func test(_ place: ListPlace) async -> Move? {
        doing = Self.connectingText
        defer { doing = nil }
        result = nil
        switch await state.testDatabase(place, place == .online ? target : nil) {
        case .success(let a):
            return Move(to: place, items: a.items ?? 0, provider: a.provider, upgrade: a.upgrade ?? false)
        case .failure(let p):
            result = .bad(p)
            return nil
        }
    }

    private func prepare(_ place: ListPlace) async -> Move? {
        moved = nil
        // One after the other: both may start the database on this Mac.
        guard var move = await test(place) else { return nil }
        // The same place with another address: nothing comes along.
        guard place != state.place else { return move }
        doing = "Counting your to-dos…"
        move.new = await state.countNew(for: place, place == .online ? target : nil)
        doing = nil
        return move
    }

    /// Returns whether the list was switched.
    @discardableResult
    func go(_ move: Move, bring: Bool, leaveUnsent: Bool = false) async -> Bool {
        doing = "Switching…"
        moved = nil
        defer { doing = nil }
        switch await state.useDatabase(move.to, move.to == .online ? target : nil, leaveUnsent: leaveUnsent, upgrade: move.upgrade) {
        case .success:
            target = DatabaseTarget()
            result = nil
            connecting = false
            if bring { await copyAlong() } else { moved = .good("Switched. Nothing was copied.") }
            return true
        case .failure(let p) where p.isUnsent:
            result = nil
            connecting = false  // the question is drawn in the window, which a sheet would cover
            return await withCheckedContinuation { done in
                unsentAnswer = done
                Sheets.shared.mainQuestion = Confirmation(
                    title: "Switch without syncing?", text: p.message, button: "Switch Anyway", returnConfirms: false,
                    onCancel: { self.answerUnsent(false) },
                    action: { Task { self.answerUnsent(await self.go(move, bring: bring, leaveUnsent: true)) } })
            }
        case .failure(let p):
            result = .bad(p)
            return false
        }
    }

    @ObservationIgnored private var unsentAnswer: CheckedContinuation<Bool, Never>?
    private func answerUnsent(_ switched: Bool) {
        unsentAnswer?.resume(returning: switched)
        unsentAnswer = nil
    }

    /// After a move: brings the to-dos that the list in use doesn't have yet.
    func copyAlong() async {
        guard let from = Self.other(state) else { return }
        doing = "Copying your to-dos…"
        defer { doing = nil }
        switch await state.copyList(from: from, dryRun: false) {
        case .success(let a): moved = .good("Switched, and copied \(Wording.toDos(a.items ?? 0)).")
        case .failure(let p): moved = .bad(p)
        }
    }
}
