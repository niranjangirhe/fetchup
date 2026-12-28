import SwiftUI
import TodoCore

/// First run (MAC-APP-PLAN §1), two pages of the main window: which AI apps
/// to connect, then trying it. The list is kept on this Mac without asking;
/// who has one online connects it on a page of its own. The server starts by
/// itself; what changes other programs (agent configs) waits for "Continue".
struct SetupView: View {
    static let shownKey = "setupShown"

    var body: some View {
        Group {
            switch Pages.shared.setupStep {
            case .welcomeBack: WelcomeBackStep()
            case .apps: AppsStep()
            case .connect: ConnectStep()
            case .tryIt: TryStep()
            }
        }
        .background(Theme.detailBackground)
        .navigationTitle("Welcome to Fetchup")
    }

    static func finish() {
        UserDefaults.standard.set(true, forKey: shownKey)
        AppState.shared.clearMessage()
        Pages.shared.showList()
    }
}

/// A page of setup: the picture beside what it says, a note that stays at the
/// bottom, and the buttons.
struct SetupPage<Content: View, Note: View, Buttons: View>: View {
    let picture: SetupPicture
    let title: String
    var text = ""
    @ViewBuilder var content: Content
    @ViewBuilder var note: Note
    @ViewBuilder var buttons: Buttons

    var body: some View {
        HStack(spacing: 0) {
            picture
                .frame(width: 308)
                .frame(maxHeight: .infinity)
                .background(Theme.picture)
            VStack(alignment: .leading, spacing: 0) {
                ScrollView {
                    VStack(alignment: .leading, spacing: 20) {
                        VStack(alignment: .leading, spacing: 8) {
                            Text(title).font(.title.weight(.semibold)).accessibilityAddTraits(.isHeader)
                            if !text.isEmpty {
                                Text(text).lineSpacing(3).foregroundStyle(Theme.secondary)
                            }
                        }
                        .fixedSize(horizontal: false, vertical: true)
                        content
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(EdgeInsets(top: 40, leading: 40, bottom: 12, trailing: 40))
                }
                note.padding(.horizontal, 40).padding(.top, 8)
                HStack(spacing: 10) { buttons }
                    .controlSize(.large)
                    .padding(EdgeInsets(top: 16, leading: 40, bottom: 30, trailing: 40))
            }
            .frame(maxWidth: 640)
            Spacer(minLength: 0)
        }
    }
}

/// The first page: the AI apps on this Mac, all ticked.
private struct AppsStep: View {
    @Environment(AppState.self) private var state
    /// "Continue" didn't work.
    @State private var failed = false

    private var groups: [AgentGroup] { AgentGroup.from(state.status?.agents) }
    private var noApps: Bool { state.status != nil && groups.isEmpty }

    var body: some View {
        SetupPage(picture: .list, title: noApps ? "No AI apps found yet" : "Connect your AI apps", text: text) {
            VStack(spacing: 8) { ForEach(groups) { box($0) } }
            if failed, let error = state.lastError {
                Label(error, systemImage: "exclamationmark.triangle.fill")
                    .foregroundStyle(Theme.needs)
                    .textSelection(.enabled)
                    .fixedSize(horizontal: false, vertical: true)
            }
        } note: {
            place
        } buttons: {
            Spacer()
            if state.busy { ProgressView().controlSize(.small) }
            if failed { Button("Skip") { after() }.disabled(state.busy) }
            Button(noApps ? "Open My List" : failed ? "Try Again" : "Continue") { Task { await go() } }
                .keyboardShortcut(.defaultAction)
                .prominentButton()
                .disabled(state.busy || state.status == nil)
        }
    }

    private var text: String {
        if noApps {
            return "Fetchup is one to-do list for you and your AI. It works with \(AgentGroup.notHere(state.status?.agents)).\n\n"
                + "Install one of them, then connect it in Settings, under AI Apps. You can use your list by yourself until then."
        }
        return "Fetchup is one to-do list for you and your AI." + (state.status == nil ? "" : "\nWe found these apps on your Mac.")
    }

    private func box(_ group: AgentGroup) -> some View {
        let names = group.problem ?? group.names(of: group.members)
        return Toggle(isOn: Binding(
            get: { group.members.contains { $0.isTicked(leavingOut: Pages.shared.agentsLeftOut) } },
            set: { on in choose(group, on) }
        )) {
            VStack(alignment: .leading, spacing: 1) {
                Text(group.name).font(.system(size: 15, weight: .semibold))
                if !names.isEmpty {
                    Text(names).font(.callout).foregroundStyle(group.problem == nil ? Theme.secondary : Theme.needs)
                }
            }
            .padding(.leading, 6)
        }
        .toggleStyle(.checkbox)
        .disabled(state.busy || Instance.isSideBySide)
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.listBackground, in: RoundedRectangle(cornerRadius: 12, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(Theme.hairline))
    }

    /// A tick only chooses. An app that is connected already is disconnected
    /// at once.
    private func choose(_ group: AgentGroup, _ on: Bool) {
        let ids = group.members.map(\.agent)
        if on { Pages.shared.agentsLeftOut.subtract(ids) } else { Pages.shared.agentsLeftOut.formUnion(ids) }
        if !on, group.isOn { Task { await state.setAgents(group.toSwitch(on: false), enabled: false) } }
    }

    /// Where the list is, or what keeps it from opening.
    private var place: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let problem = state.status?.problem {
                Text(problem).foregroundStyle(Theme.needs).fixedSize(horizontal: false, vertical: true)
            } else if state.status != nil, state.place == .online {
                Label("Your list is online, at \(state.status?.database ?? "").", systemImage: "checkmark.circle.fill").foregroundStyle(Theme.link)
            } else {
                Text("Your list stays on this Mac. No account needed.").foregroundStyle(Theme.secondary)
            }
            if state.place == .thisMac {
                Button("I already have a list online") { Pages.shared.setupStep = .connect }
                    .buttonStyle(.link)
                    .tint(Theme.link)
                    .disabled(state.busy || state.status == nil)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func go() async {
        failed = false
        let agents = (state.status?.agents ?? []).filter { $0.wantsSetup && $0.isTicked(leavingOut: Pages.shared.agentsLeftOut) }
        if !agents.isEmpty, !Instance.isSideBySide {
            await state.setAgents(agents, enabled: true)
            guard state.lastError == nil else {
                failed = true
                return
            }
            Pages.shared.connected = AgentGroup.from(agents).map(\.name)
        }
        after()
    }

    private func after() {
        // Without an app there is nothing to try it with.
        if state.status?.agents.contains(where: \.configured) == true { Pages.shared.setupStep = .tryIt } else { SetupView.finish() }
    }
}

/// Only for who has a list online already.
private struct ConnectStep: View {
    @Environment(AppState.self) private var state
    @State private var mover = ListMover()

    var body: some View {
        SetupPage(picture: .everywhere, title: "Connect your online list", text: "See the same list on every computer and on your phone.") {
            ConnectForm(mover: mover)
        } note: {
            EmptyView()
        } buttons: {
            Button("Back") { Pages.shared.setupStep = .apps }.disabled(mover.working)
            Spacer()
            Button("Connect") {
                Task {
                    await mover.connect()
                    leaveIfDone()
                }
            }
            .keyboardShortcut(.defaultAction)
            .prominentButton()
            .disabled(!mover.canConnect)
        }
        .onAppear { mover.begin() }
        .sheet(item: $mover.confirm) { move in
            ConfirmMove(move: move, from: state.place) { bring in
                Task {
                    await mover.go(move, bring: bring)
                    leaveIfDone()
                }
            }
        }
    }

    /// Switched: back to the apps, where it says so.
    private func leaveIfDone() {
        if state.place == .online, !mover.connecting { Pages.shared.setupStep = .apps }
    }
}

/// The last page: a first to-do, made by the AI.
private struct TryStep: View {
    @State private var copied = false
    private var notifier: Notifier { .shared }

    var body: some View {
        let connected = Pages.shared.connected
        SetupPage(picture: .added, title: connected.isEmpty ? "Try it" : "Two steps to try it") {
            if !connected.isEmpty {
                step(1, Wording.reopen(apps: connected)) {
                    Text(Wording.reopenHow).foregroundStyle(Theme.secondary).fixedSize(horizontal: false, vertical: true)
                }
            }
            step(connected.isEmpty ? nil : 2, "Paste this into a new chat") {
                VStack(alignment: .leading, spacing: 12) {
                    Text(Wording.firstPrompt)
                        .lineSpacing(3)
                        .textSelection(.enabled)
                        .fixedSize(horizontal: false, vertical: true)
                    Button(copied ? "Copied" : "Copy") {
                        ListStore.shared.copyFirstPrompt()
                        copied = true
                    }
                    .accessibilityLabel("Copy the text to paste")
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(14)
                .background(Theme.listBackground, in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(Theme.hairline))
            }
        } note: {
            notifications
        } buttons: {
            Button("Back") { Pages.shared.setupStep = .apps }
            Spacer()
            Button("Open My List") { SetupView.finish() }
                .keyboardShortcut(.defaultAction)
                .prominentButton()
        }
        .task { await notifier.check() }
    }

    private func step(_ number: Int?, _ title: String, @ViewBuilder _ content: () -> some View) -> some View {
        HStack(alignment: .top, spacing: 14) {
            if let number {
                Text("\(number)")
                    .fontWeight(.semibold)
                    .frame(width: 26, height: 26)
                    .background(Theme.picture, in: Circle())
            }
            VStack(alignment: .leading, spacing: 8) {
                Text(title).font(.system(size: 15, weight: .semibold)).padding(.top, 3).fixedSize(horizontal: false, vertical: true)
                content()
            }
        }
    }

    /// Offered here with its reason, instead of asking by surprise later. A
    /// tick makes macOS ask.
    @ViewBuilder private var notifications: some View {
        if notifier.permission != .unavailable {
            HStack {
                Toggle("Notify me when an AI asks me something",
                       isOn: Binding(get: { notifier.isOn && notifier.permission == .allowed }, set: { notifier.isOn = $0 }))
                    .toggleStyle(.checkbox)
                    .disabled(notifier.permission == .denied)
                if notifier.permission == .denied {
                    Button("Allow in System Settings…") { notifier.openSystemSettings() }.buttonStyle(.link).tint(Theme.link)
                }
                Spacer(minLength: 0)
            }
        }
    }
}
