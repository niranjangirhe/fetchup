import SwiftUI
import TodoCore

/// Settings › Your List: where the list is, and moving it
/// (docs/DATABASE-SETTINGS-PLAN.md). `todo` does the work.
struct YourListSettings: View {
    @Environment(AppState.self) private var state
    @State private var mover = ListMover()
    /// To-dos in the other list, offered when the one in use is empty.
    @State private var offer: Int?
    @State private var showCopy = false

    private var current: ListPlace { state.place }

    var body: some View {
        Form {
            Section {
                StatusRow()
                if current == .online { SyncRow() }
            }
            if let doing = mover.doing, !mover.connecting {
                Section { HStack(spacing: 8) { ProgressView().controlSize(.small); Text(doing) } }
            }
            if !mover.connecting, let result = mover.result { Section { OutcomeLine(outcome: result) } }
            MovedLine(mover: mover)
            if let offer, offer > 0 {
                Section {
                    LabeledContent("This list is empty. \(otherName) has \(Wording.toDos(offer)).") {
                        Button("Copy Them…") { showCopy = true }.prominentButton()
                    }
                }
            }
            if current == .online { SyncChanges() }
            if let error = state.lastError {
                Label(error, systemImage: "exclamationmark.triangle.fill").foregroundStyle(Theme.needs).textSelection(.enabled)
            }

            if let s = state.status {
                Section {
                    if current == .online, s.running {
                        SettingRow(title: DatabaseTarget.kind(of: s.onlineAddress ?? "") == .webServer ? "Address and access key" : "Address and password",
                                   text: "Saved on this Mac.") {
                            Button("Change…") { mover.begin() }
                        }
                        SettingRow(title: "Use the list on this Mac instead",
                                   text: s.problem == nil ? "Your online list stays where it is."
                                       : "You can use it meanwhile. It is a separate list: new to-dos there won’t appear online.") {
                            Button("Switch…") { Task { await mover.switchBack() } }
                        }
                    } else if current == .thisMac, s.running, s.problem == nil {
                        SettingRow(title: "Use it on other devices too",
                                   text: "Put your list online. Your phone and other computers then show the same one.") {
                            Button("Set Up…") { mover.begin() }
                        }
                    }
                }
                .disabled(mover.working || state.busy)
            }
        }
        .formStyle(.grouped)
        .onAppear {
            if Pages.shared.listChoice == .online { mover.begin() }
            Pages.shared.listChoice = nil
        }
        .task(id: current) { await lookForOther() }
        .sheet(isPresented: Binding(get: { mover.connecting }, set: { if !$0 { mover.cancel() } })) { ConnectSheet(mover: mover, from: current) }
        // While the form is open, it shows the question itself.
        .sheet(item: Binding(get: { mover.connecting ? nil : mover.confirm }, set: { mover.confirm = $0 })) { move in
            ConfirmMove(move: move, from: current) { bring in Task { await go(move, bring: bring) } }
        }
        .sheet(isPresented: $showCopy) { CopySheet { offer = nil } }
    }

    private var otherName: String { current == .online ? "The list on this Mac" : "Your online list" }

    private func go(_ move: Move, bring: Bool) async {
        offer = nil
        guard await mover.go(move, bring: bring) else { return }
        if !bring { await lookForOther(isEmpty: move.items == 0) }
    }

    /// Is the list in use empty while the other one has to-dos?
    private func lookForOther(isEmpty: Bool? = nil) async {
        offer = nil
        guard isEmpty ?? ListStore.shared.isEmpty, let from = ListMover.other(state) else { return }
        if case .success(let a) = await state.copyList(from: from, dryRun: true) { offer = a.items }
    }
}

/// A row in Settings: a title, a line about it, and what to do with it.
struct SettingRow<Content: View>: View {
    let title: String
    var text = ""
    var isWarning = false
    @ViewBuilder var content: Content

    var body: some View {
        HStack(spacing: 14) {
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                if !text.isEmpty {
                    Text(text)
                        .font(.callout)
                        .foregroundStyle(isWarning ? Theme.needs : Theme.secondary)
                        .textSelection(.enabled)
                }
            }
            .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 8)
            HStack(spacing: 8) { content }
        }
        .frame(minHeight: 34)
    }
}

/// A move that was tested and waits for a yes.
struct Move: Identifiable {
    let to: ListPlace
    var items: Int?
    var provider: String?
    /// An older version made that list; using it here changes it.
    var upgrade = false
    /// How many to-dos could come along. nil: it is the same
    /// place, with another address.
    var new: Result<DatabaseAnswer, DatabaseProblem>?
    var id: String { to.rawValue }
}

/// How the last move went, with another try at the copy if that failed.
struct MovedLine: View {
    @Environment(AppState.self) private var state
    let mover: ListMover

    var body: some View {
        if let moved = mover.moved {
            Section {
                switch moved {
                case .good(let text):
                    Label(text, systemImage: "checkmark.circle.fill").foregroundStyle(Theme.link)
                case .bad(let p):
                    HStack(alignment: .firstTextBaseline) {
                        Label("The list was switched, but your to-dos weren’t copied. They are safe in \(state.place == .online ? "the list on this Mac" : "your online list"). \(p.message)",
                              systemImage: "exclamationmark.triangle.fill").foregroundStyle(Theme.needs)
                        Spacer(minLength: 8)
                        if let d = p.detail, !d.isEmpty { DetailsButton(text: d) }
                        Button("Try Again") { Task { await mover.copyAlong() } }.disabled(state.busy)
                    }
                }
            }
        }
    }
}

/// How a test went. The technical message stays behind Details.
struct OutcomeLine: View {
    let outcome: ListMover.Outcome

    var body: some View {
        switch outcome {
        case .good(let text):
            Label(text, systemImage: "checkmark.circle.fill").foregroundStyle(Theme.link)
        case .bad(let p):
            VStack(alignment: .leading, spacing: 6) {
                Label(p.message, systemImage: "exclamationmark.triangle.fill").foregroundStyle(Theme.needs)
                HStack(spacing: 6) {
                    Text("Nothing changed; you are still using the same list.").foregroundStyle(.secondary)
                    if let d = p.detail, !d.isEmpty { DetailsButton(text: d) }
                }
            }
            .fixedSize(horizontal: false, vertical: true)
        }
    }
}

struct DetailsButton: View {
    let text: String
    @State private var isShown = false

    var body: some View {
        Button("Details") { isShown = true }
            .buttonStyle(.plain).foregroundStyle(Theme.link)
            .popover(isPresented: $isShown) {
                Text(text)
                    .font(.system(.callout, design: .monospaced))
                    .textSelection(.enabled)
                    .fixedSize(horizontal: false, vertical: true)
                    .frame(width: 360, alignment: .leading)
                    .padding(14)
            }
    }
}

/// One sentence on where the list is now, and whether it works.
struct StatusRow: View {
    @Environment(AppState.self) private var state

    var body: some View {
        if let s = state.status {
            let isFine = s.running && s.problem == nil
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                Image(systemName: isFine ? "checkmark.circle.fill" : "exclamationmark.triangle.fill")
                    .font(.title2)
                    .foregroundStyle(isFine ? Theme.link : Theme.needs)
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 3) {
                    Text(headline(s, isFine)).font(.title3.weight(.semibold))
                    Text(explanation(s, isFine)).foregroundStyle(.secondary).textSelection(.enabled)
                }
                .fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 8)
                if !isFine {
                    if let d = s.problemDetail { DetailsButton(text: d) }
                    Button(s.running ? "Try Again" : "Start") {
                        Task { if s.running { await state.restartServer() } else { await state.startServer() } }
                    }
                    .disabled(state.busy)
                }
            }
            .padding(.vertical, 4)
        } else {
            Text("Checking…").foregroundStyle(.secondary)
        }
    }

    private func headline(_ s: InstallStatus, _ isFine: Bool) -> String {
        if !s.running { return "Your list is stopped" }
        switch s.place {
        case .thisMac: return isFine ? "Your list is on this Mac" : "Can’t open the list on this Mac"
        case .online: return isFine ? "Your list is online" : "Can’t open your online list"
        }
    }

    private func explanation(_ s: InstallStatus, _ isFine: Bool) -> String {
        if !s.running { return "Your AI apps can’t use it until you start it again. Nothing was lost." }
        if let p = s.problem { return p + (s.place == .online ? " It keeps trying, and nothing was lost." : "") }
        switch s.place {
        case .thisMac: return "Only this computer can use it."
        case .online: return (s.provider.map { "In \($0), at " } ?? "At ") + (s.database ?? "") + "."
        }
    }
}

/// The fields for an online list: one for the address of a web server or a
/// database. What else is asked follows from the address.
struct TargetForm: View {
    @Binding var target: DatabaseTarget
    /// The password was taken out of the address that was pasted.
    @Binding var movedPassword: Bool
    let savedAddress: String?

    private static let guide = URL(string: "https://fetchup.dev/guides/host-it-yourself/")!

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            if !target.usesParts {
                field("Address of your list") {
                    TextField("Address of your list", text: $target.address, prompt: Text("https://…"))
                        .onChange(of: target.address) {
                            if target.hidePassword() { movedPassword = true } else if target.password.isEmpty { movedPassword = false }
                        }
                }
            }
            switch target.kind {
            case .unknown:
                VStack(alignment: .leading, spacing: 8) {
                    Text("Enter your online Fetchup hosting link or a Postgres connection URL.").font(.callout).foregroundStyle(Theme.secondary)
                    HStack(spacing: 20) {
                        Link("I don’t have one yet", destination: Self.guide).font(.callout).tint(Theme.link)
                        link("Enter database details") { target.usesParts = true }
                    }
                }
            case .webServer:
                Label("Fetchup web server", systemImage: "checkmark.circle").font(.callout).foregroundStyle(Theme.link)
            case .database:
                HStack {
                    if target.usesParts {
                        Text("Online database").font(.callout)
                    } else {
                        Label("Online database", systemImage: "checkmark.circle").font(.callout).foregroundStyle(Theme.link)
                    }
                    Spacer()
                    link(target.usesParts ? "Paste an address instead" : "Enter the parts separately") { target.usesParts.toggle() }
                }
            }
            if target.usesParts {
                Grid(horizontalSpacing: 12, verticalSpacing: 12) {
                    GridRow {
                        field("Host") { TextField("Host", text: $target.host, prompt: Text("db.example.com")) }
                        field("Port") { TextField("Port", text: $target.port, prompt: Text("5432")) }
                    }
                    GridRow {
                        field("Database") { TextField("Database", text: $target.database, prompt: Text("postgres")) }
                        field("User") { TextField("User", text: $target.user, prompt: Text("")) }
                    }
                }
            }
            if target.kind != .unknown {
                let label = target.kind == .webServer ? "Access key" : "Password"
                field(label) {
                    SecureField(label, text: $target.password, prompt: Text(target.isSaved(savedAddress) ? "Saved (leave empty to keep)" : ""))
                }
                if let help {
                    Text(help).font(.callout).foregroundStyle(Theme.secondary).fixedSize(horizontal: false, vertical: true)
                }
            }
        }
    }

    private var help: String? {
        if target.kind == .webServer { return "The key you use to sign in on that page." }
        if movedPassword, !target.usesParts { return "Taken out of the address you pasted, so nobody can read it on your screen." }
        return nil
    }

    private func field(_ label: String, @ViewBuilder _ content: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 5) {
            Text(label).font(.callout.weight(.semibold)).accessibilityHidden(true)
            content().labelsHidden().textFieldStyle(.roundedBorder).controlSize(.large)
        }
    }

    private func link(_ title: String, _ action: @escaping () -> Void) -> some View {
        Button(title, action: action).buttonStyle(.link).font(.callout).tint(Theme.link)
    }
}

/// The fields with how it goes: in Settings in a sheet, in setup on a page.
struct ConnectForm: View {
    @Environment(AppState.self) private var state
    @Bindable var mover: ListMover

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            TargetForm(target: $mover.target, movedPassword: $mover.movedPassword, savedAddress: state.status?.onlineAddress)
                .disabled(mover.working)
                .onChange(of: mover.target) { if !mover.working { mover.result = nil } }
            if let doing = mover.doing {
                HStack(alignment: .top, spacing: 10) {
                    ProgressView().controlSize(.small)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(doing).fontWeight(.semibold)
                        if mover.mayBeAsleep {
                            Text("If your server was asleep, this can take a minute.").font(.callout).foregroundStyle(Theme.secondary)
                        }
                    }
                    Spacer(minLength: 0)
                }
                .padding(12)
                .background(Theme.listBackground, in: RoundedRectangle(cornerRadius: 10, style: .continuous))
            }
            if let result = mover.result { OutcomeLine(outcome: result) }
        }
    }
}

private struct ConnectSheet: View {
    @Bindable var mover: ListMover
    let from: ListPlace

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Text("Connect your online list").font(.title3.bold()).accessibilityAddTraits(.isHeader)
            ConnectForm(mover: mover)
            HStack {
                Spacer()
                Button("Cancel") { mover.cancel() }.keyboardShortcut(.cancelAction).disabled(mover.working)
                Button("Connect") { Task { await mover.connect() } }
                    .keyboardShortcut(.defaultAction)
                    .prominentButton()
                    .disabled(!mover.canConnect)
            }
        }
        .padding(24)
        .frame(width: 480)
        .interactiveDismissDisabled(mover.working)
        .sheet(item: $mover.confirm) { move in
            ConfirmMove(move: move, from: from) { bring in Task { await mover.go(move, bring: bring) } }
        }
    }
}

/// Says what a move does before it happens, and asks whether the to-dos
/// that the other list doesn't have should come along.
struct ConfirmMove: View {
    let move: Move
    let from: ListPlace
    let go: (_ bring: Bool) -> Void
    @Environment(\.dismiss) private var dismiss

    private var new: Int {
        if case .success(let a) = move.new { a.items ?? 0 } else { 0 }
    }

    /// To-dos that both lists have already.
    private var skipped: Int {
        if case .success(let a) = move.new { a.skipped ?? 0 } else { 0 }
    }

    private var isEmpty: Bool { (move.items ?? 0) == 0 }

    /// The green button brings them for a list that is new or already shares
    /// to-dos with this one, but not for an unrelated one.
    private var suggestsBringing: Bool { new > 0 && (isEmpty || skipped > 0) }

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(title).font(.title3.bold()).accessibilityAddTraits(.isHeader)
            Text(there + " " + (new > 0 ? bringText : nothingToBring)).fixedSize(horizontal: false, vertical: true)
            if move.upgrade {
                Label("An older version of Fetchup made this list. Using it here updates it, and older versions can’t open it after that: update the app on your other devices too. A backup is saved on this Mac first.",
                      systemImage: "exclamationmark.triangle.fill")
                    .foregroundStyle(Theme.needs)
                    .fixedSize(horizontal: false, vertical: true)
            }
            Text("Your AI apps follow by themselves, and you can switch back at any time.")
                .foregroundStyle(.secondary)
                .fixedSize(horizontal: false, vertical: true)
            HStack {
                Spacer()
                Button("Cancel") { dismiss() }.keyboardShortcut(.cancelAction)
                if new > 0 { answer(!suggestsBringing) }
                answer(suggestsBringing).keyboardShortcut(.defaultAction).prominentButton()
            }
            .padding(.top, 6)
        }
        .padding(22)
        .frame(width: 460)
    }

    private func answer(_ bring: Bool) -> some View {
        Button(bring ? (new == 1 ? "Bring It Along" : "Bring Them Along") : new == 0 ? "Switch" : isEmpty ? "Start Empty" : "Only Switch") {
            dismiss()
            go(bring)
        }
    }

    private var title: String {
        guard new > 0 else { return move.to == .thisMac ? "Use the list on this Mac?" : "Use the online list?" }
        let kind = skipped > 0 ? "new " : ""
        return new == 1 ? "Bring your \(kind)to-do along?" : "Bring your \(new) \(kind)to-dos along?"
    }

    private var fromPhrase: String { from == .online ? "your online list" : "the list on this Mac" }

    private var there: String {
        (move.to == .thisMac ? "The list on this Mac " : "The online list ") + (isEmpty ? "is empty." : "has \(Wording.toDos(move.items ?? 0)).")
    }

    private var bringText: String {
        (new == 1 ? "It can be copied there, and also stays in " : "They can be copied there, and also stay in ") + fromPhrase + "."
            + (skipped == 0 ? "" : skipped == 1 ? " 1 more is already there and isn’t copied again." : " \(skipped) more are already there and aren’t copied again.")
    }

    private var nothingToBring: String {
        switch move.new {
        case nil: "Nothing is copied by switching. The list you use now stays as it is."
        case .success: skipped > 0 ? "Everything in \(fromPhrase) is already there, so there is nothing to copy." : "Your current list has no to-dos to bring along."
        // Lists can only be compared once both are up to date.
        case .failure where move.upgrade: "Your to-dos stay in \(fromPhrase). To bring them along, switch first, then copy them in Settings, under Advanced."
        case .failure: "Your to-dos in \(fromPhrase) can’t be read right now, so they can’t come along. They stay there, and you can copy them later."
        }
    }
}

/// Settings › Advanced: a one-time copy into the list in use.
struct CopySheet: View {
    @Environment(AppState.self) private var state
    @Environment(\.dismiss) private var dismiss
    var finished: () -> Void = {}

    private enum Source: Hashable { case mine, another }
    @State private var source: Source = .mine
    @State private var target = DatabaseTarget()
    @State private var movedPassword = false
    @State private var count: DatabaseAnswer?
    @State private var done: DatabaseAnswer?
    @State private var problem: DatabaseProblem?
    @State private var working = false

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            VStack(alignment: .leading, spacing: 6) {
                Text("Copy to-dos from another list").font(.title3.bold()).accessibilityAddTraits(.isHeader)
                Text("They are added to the list you use now, \(state.place == .online ? "your online list" : "the one on this Mac"). The other list isn’t changed.")
                    .foregroundStyle(.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
            if let o = ListMover.other(state) {
                Picker("Copy from", selection: $source) {
                    Text(o == .thisMac ? "The list on this Mac" : "Your online list").tag(Source.mine)
                    Text("Another online list").tag(Source.another)
                }
                .pickerStyle(.radioGroup)
                .labelsHidden()
                .disabled(working)
            }
            if source == .another { TargetForm(target: $target, movedPassword: $movedPassword, savedAddress: nil).disabled(working) }
            if done != nil || problem != nil || count != nil { summary }
            HStack {
                if working { ProgressView().controlSize(.small) }
                Spacer()
                Button(done == nil ? "Cancel" : "Done") { dismiss() }.keyboardShortcut(.cancelAction).disabled(working)
                if done == nil {
                    if let n = count?.items, n > 0 {
                        Button(n == 1 ? "Copy 1 To-do" : "Copy \(n) To-dos") { Task { await run(dryRun: false) } }
                            .keyboardShortcut(.defaultAction).prominentButton()
                            .disabled(working || state.busy)
                    } else if source == .another || problem != nil {
                        Button("Check") { Task { await run(dryRun: true) } }
                            .keyboardShortcut(.defaultAction).prominentButton()
                            .disabled(working || state.busy || (source == .another && !target.isReady(saved: nil)))
                    }
                }
            }
        }
        .padding(24)
        .frame(width: 480)
        .interactiveDismissDisabled(working)
        .task(id: Key(source: source, place: state.place)) {
            if ListMover.other(state) == nil { source = .another }
            clear()
            if source == .mine { await run(dryRun: true) }
        }
        .onChange(of: target) { old, new in
            var emptied = old
            emptied.password = ""
            if done == nil || new != emptied { clear() }  // run() empties the password when it is done
        }
    }

    private struct Key: Equatable { let source: Source, place: ListPlace }

    @ViewBuilder private var summary: some View {
        if let done {
            Label("Copied \(Wording.toDos(done.items ?? 0)).\(skipped(done))", systemImage: "checkmark.circle.fill")
                .foregroundStyle(Theme.link)
        } else if let problem {
            HStack(alignment: .firstTextBaseline) {
                Label(problem.message, systemImage: "exclamationmark.triangle.fill").foregroundStyle(Theme.needs)
                    .fixedSize(horizontal: false, vertical: true)
                if let d = problem.detail, !d.isEmpty { DetailsButton(text: d) }
            }
        } else if let count {
            let n = count.items ?? 0, projects = count.projects ?? 0
            Text(n == 0
                ? ((count.skipped ?? 0) == 0 ? "That list has no to-dos." : "There is nothing new to copy.\(skipped(count))")
                : "\(Wording.toDos(n))\(projects == 0 ? "" : projects == 1 ? " in 1 project" : " in \(projects) projects") will be added.\(skipped(count))")
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    private func skipped(_ a: DatabaseAnswer) -> String {
        let n = a.skipped ?? 0
        return n == 0 ? "" : n == 1 ? " 1 is already here and stays as it is." : " \(n) are already here and stay as they are."
    }

    private func clear() { count = nil; done = nil; problem = nil }

    private func run(dryRun: Bool) async {
        let from: ListPlace = source == .another ? .online : ListMover.other(state) ?? .online
        working = true
        defer { working = false }
        let result = await state.copyList(from: from, source == .another ? target : nil, dryRun: dryRun)
        if Task.isCancelled { return }
        problem = nil
        switch result {
        case .success(let a):
            if dryRun { count = a } else { done = a; target.password = ""; finished() }
        case .failure(let p):
            problem = p
        }
    }
}
