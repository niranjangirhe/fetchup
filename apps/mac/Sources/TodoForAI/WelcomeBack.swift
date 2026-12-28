import SwiftUI
import TodoCore

/// After a reinstall: keep the list that is still here, or start over.
/// Nothing is deleted unless the person says so.
struct WelcomeBackStep: View {
    @Environment(AppState.self) private var state
    private var store: ListStore { .shared }
    @State private var problem: String?

    private var text: String {
        guard let s = state.status else { return "Fetchup was on this Mac before. Looking for your list…" }
        let place = s.place == .online ? "Your list is online, at \(s.provider ?? s.database ?? "your database")" : "Your list is still here"
        return "Fetchup was on this Mac before. " + place + (store.phase == .ready ? ", with \(Wording.count(store.openCount)) open." : ".")
    }

    var body: some View {
        SetupPage(picture: .back, title: "Welcome back", text: text) {
            if let problem {
                Label(problem, systemImage: "exclamationmark.triangle.fill")
                    .foregroundStyle(Theme.needs)
                    .textSelection(.enabled)
                    .fixedSize(horizontal: false, vertical: true)
            }
        } note: {
            EmptyView()
        } buttons: {
            Button("Start with an empty list…") { ask() }
                .buttonStyle(.link)
                .tint(Theme.link)
                .disabled(state.busy || state.status == nil)
            Spacer()
            if state.busy { ProgressView().controlSize(.small) }
            Button("Use My List") { finish() }
                .keyboardShortcut(.defaultAction)
                .prominentButton()
                .disabled(state.busy || state.status == nil)
        }
        .onChange(of: nothingToKeep, initial: true) { if nothingToKeep { finish(fresh: true) } }
    }

    private func ask() {
        Sheets.shared.mainQuestion = Confirmation(
            title: "Start with an empty list?", text: Self.warning(state.status), button: "Start Fresh",
            returnConfirms: false, action: {
                startFresh()
            })
    }

    private func startFresh(discardUnsent: Bool = false) {
        Task {
            problem = nil
            let p = await state.startFresh(discardUnsent: discardUnsent)
            guard let p else { return finish(fresh: true) }
            guard p.isUnsent else { problem = p.message; return }
            Sheets.shared.mainQuestion = Confirmation(
                title: "Delete changes that aren’t online?", text: p.message + " This can’t be undone.",
                button: "Delete Them and Start Fresh", returnConfirms: false, action: { startFresh(discardUnsent: true) })
        }
    }

    /// An empty list on this Mac and no other: there is nothing to ask.
    private var nothingToKeep: Bool {
        guard let s = state.status else { return false }
        return s.place == .thisMac && s.onlineAddress == nil && store.isEmpty
    }

    /// What starting fresh deletes, and what it doesn't.
    static func warning(_ s: InstallStatus?) -> String {
        let local = "The list on this Mac is deleted, with all backups. This can't be undone."
        guard let s, s.onlineAddress != nil else { return local }
        let online = "This Mac forgets the address of your online list. That list is not deleted: it stays online."
        return s.place == .online ? online + " A list on this Mac from before is deleted, with all backups, which can't be undone." : local + " " + online
    }

    private func finish(fresh: Bool = false) {
        Installation.remember()
        // Setup was finished before and nothing changed: straight to the list.
        if !fresh, UserDefaults.standard.bool(forKey: SetupView.shownKey) { SetupView.finish() }
        else { Pages.shared.setupStep = .apps }
    }
}
