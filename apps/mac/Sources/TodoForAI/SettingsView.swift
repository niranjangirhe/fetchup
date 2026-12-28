import AppKit
import SwiftUI
import TodoCore

enum SettingsTab: Hashable {
    case general, agents, list, advanced
}

/// Settings: General, AI Apps, Your List, and Advanced for what nobody needs
/// every day.
/// A page of the main window that doesn't need the list, so it can also be
/// reached when the list doesn't open.
struct SettingsView: View {
    @Environment(AppState.self) private var state

    var body: some View {
        NavigationSplitView {
            List(selection: Binding(get: { Optional(state.settingsTab) }, set: { if let t = $0 { state.settingsTab = t } })) {
                Label("General", systemImage: "gearshape").tag(SettingsTab.general)
                Label("AI Apps", systemImage: "powerplug").tag(SettingsTab.agents)
                Label("Your List", systemImage: "checklist").tag(SettingsTab.list)
                Section {
                    Label("Advanced", systemImage: "slider.horizontal.3").tag(SettingsTab.advanced)
                }
            }
            .listStyle(.sidebar)
            .toolbar(removing: .sidebarToggle)
            .navigationSplitViewColumnWidth(min: 190, ideal: 224, max: 300)
        } detail: {
            Group {
                switch state.settingsTab {
                case .general: GeneralSettings()
                case .agents: AgentSettings()
                case .list: YourListSettings()
                case .advanced: AdvancedSettings()
                }
            }
            .scrollContentBackground(.hidden)
            .frame(maxWidth: 680)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Theme.detailBackground)
            .navigationTitle("Settings")
            .toolbar {
                ToolbarItem(placement: .navigation) {
                    Button { Pages.shared.leaveSettings() } label: { Label("Back", systemImage: "chevron.left") }
                        .keyboardShortcut("[")
                        .help("Back (⌘[)")
                }
            }
        }
        .navigationSplitViewStyle(.balanced)
        .onDisappear { state.clearMessage() }
    }
}

/// The last action's message or error, under a settings page.
struct ResultLine: View {
    @Environment(AppState.self) private var state

    var body: some View {
        if let error = state.lastError {
            Label(error, systemImage: "exclamationmark.triangle.fill")
                .foregroundStyle(Theme.needs)
                .textSelection(.enabled)
                .fixedSize(horizontal: false, vertical: true)
        } else if let message = state.message {
            Label(message, systemImage: "checkmark.circle.fill")
                .foregroundStyle(Theme.link)
                .fixedSize(horizontal: false, vertical: true)
        }
    }
}

private struct GeneralSettings: View {
    var body: some View {
        Form {
            if Instance.isSideBySide {
                Text(Instance.explanation).foregroundStyle(.secondary)
            }
            Section {
                LoginSettings()
                NotificationSettings()
                QuickAddSettings()
                if Updater.shared.isAvailable {
                    SettingRow(title: "Updates", text: "You have version \(Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "?").") {
                        Button("Check Now") { Updater.shared.checkForUpdates() }
                    }
                }
            }
            ResultLine()
        }
        .formStyle(.grouped)
    }
}

/// What works by itself, for those who want to look or change it.
private struct AdvancedSettings: View {
    @Environment(AppState.self) private var state
    @State private var showUninstall = false
    @State private var showCopy = false
    @State private var copiedVersion = false
    @State private var checksDaily = Updater.shared.checksAutomatically

    /// With what a test version has after the number, which the bundle's own
    /// version leaves out.
    private var version: String? {
        state.status?.version ?? Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String
    }

    private let license = Bundle.main.url(forResource: "LICENSE", withExtension: "txt")
    private let notices = Bundle.main.url(forResource: "THIRD-PARTY-NOTICES", withExtension: "txt")

    var body: some View {
        Form {
            Section {
                SettingRow(title: "Version", text: "Fetchup \(version ?? "?")") {
                    Button(copiedVersion ? "Copied" : "Copy") {
                        NSPasteboard.general.clearContents()
                        copiedVersion = NSPasteboard.general.setString("Fetchup \(version ?? "?") for Mac", forType: .string)
                    }
                    .disabled(version == nil)
                    .accessibilityLabel(copiedVersion ? "Copied" : "Copy the version")
                }
                SettingRow(title: "Server", text: state.statusLine + (state.status?.running == true ? ". It connects your AI apps to your list." : "")) {
                    if state.status?.running == true {
                        Button("Stop") { Task { await state.stopServer() } }
                        Button("Restart") { Task { await state.restartServer() } }
                    } else {
                        Button("Start") { Task { await state.startServer() } }
                    }
                }
                .disabled(state.busy)
                SettingRow(title: "Start the server when I log in", text: loginText, isWarning: state.service == .needsApproval) {
                    Button("Login Items…") { state.allowInLoginItems() }.disabled(Instance.isSideBySide)
                }
                SettingRow(title: "Copy to-dos from another list", text: "Adds them to the list you use now.") {
                    Button("Copy…") { showCopy = true }.disabled(state.busy || state.status?.running != true)
                }
                DownloadRow()
                SettingRow(title: "Command-line tool", text: state.status?.cli.map { "Installed at \($0)" } ?? "Use todo in a terminal. Asks for your password.") {
                    if state.status != nil, state.status?.cli == nil {
                        Button("Install…") { Task { await state.installCommandLineTool() } }
                            .disabled(state.busy || Instance.isSideBySide)
                    }
                }
                if let folder = state.status?.dataFolder {
                    SettingRow(title: "Data folder", text: folder) {
                        Button("Show") { NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: folder)]) }
                    }
                }
                if Updater.shared.isAvailable {
                    SettingRow(title: "Check for updates every day") {
                        Toggle("Check for updates every day", isOn: $checksDaily).labelsHidden().toggleStyle(.switch)
                            .onChange(of: checksDaily) { Updater.shared.checksAutomatically = checksDaily }
                    }
                }
                // The build script adds both files; `swift run` has none.
                if let license, let notices {
                    SettingRow(title: "Licenses", text: "Open source, under the MIT license. It includes software made by others.") {
                        Button("License") { NSWorkspace.shared.open(license) }
                        Button("Third-Party Notices") { NSWorkspace.shared.open(notices) }
                    }
                }
                SettingRow(title: "Uninstall Fetchup", text: "You can keep your list.") {
                    Button("Uninstall…") { showUninstall = true }.disabled(state.busy || Instance.isSideBySide)
                }
            } header: {
                Text("You don’t need anything here for everyday use.").font(.body).foregroundStyle(.secondary)
            }
            ResultLine()
        }
        .formStyle(.grouped)
        .sheet(isPresented: $showUninstall) { UninstallSheet() }
        .sheet(isPresented: $showCopy) { CopySheet() }
    }

    private var loginText: String {
        switch state.service {
        case .on: "On"
        case .needsApproval: "Turned off in System Settings"
        case .off: "Off"
        case .unavailable: Instance.isSideBySide ? "Not for this copy" : "Only in the built app"
        }
    }
}

/// The app's own login item. The server's is under Advanced.
private struct LoginSettings: View {
    private var item: LoginItem { .shared }

    var body: some View {
        Group {
            Toggle(isOn: Binding(get: { item.state == .on }, set: { on in Task { await item.set(on) } })) {
                Text("Open Fetchup when I log in")
                Text(LoginItem.isAvailable || Instance.isSideBySide ? "It waits in the menu bar. No window opens."
                     : "Move Fetchup to the Applications folder to use this.")
            }
            .disabled(!LoginItem.isAvailable)
            if item.state == .blocked {
                LabeledContent {
                    Button("Login Items…") { ServerService.openLoginItemsSettings() }
                } label: {
                    Label("Turned off for this app in System Settings", systemImage: "exclamationmark.triangle.fill")
                        .foregroundStyle(Theme.needs)
                }
            } else if let problem = item.problem {
                Label(problem, systemImage: "exclamationmark.triangle.fill")
                    .foregroundStyle(Theme.needs)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
        .task { item.check() }
        .onReceive(NotificationCenter.default.publisher(for: NSApplication.didBecomeActiveNotification)) { _ in item.check() }
    }
}

private struct NotificationSettings: View {
    @Bindable private var notifier = Notifier.shared

    var body: some View {
        Group {
            Toggle(isOn: $notifier.isOn) {
                Text("Notify me when an AI asks me something")
                Text("You can answer in the notification.")
            }
            .disabled(notifier.permission == .unavailable)
            if notifier.isOn, notifier.permission == .denied {
                LabeledContent {
                    Button("Open System Settings") { notifier.openSystemSettings() }
                } label: {
                    Label("Turned off for this app in System Settings", systemImage: "exclamationmark.triangle.fill")
                        .foregroundStyle(Theme.needs)
                }
            }
        }
        .task { await notifier.check() }
        .onReceive(NotificationCenter.default.publisher(for: NSApplication.didBecomeActiveNotification)) { _ in
            Task { await notifier.check() }
        }
    }
}

private struct QuickAddSettings: View {
    private var hotKey: HotKey { .shared }

    var body: some View {
        Group {
            Picker(selection: Binding(get: { hotKey.choice }, set: { hotKey.choose($0) })) {
                ForEach(HotKey.Choice.allCases) { Text($0.label).tag($0) }
            } label: {
                Text("Add a to-do from anywhere")
                Text("A shortcut that works in every app.")
            }
            if let problem = hotKey.problem {
                Label(problem, systemImage: "exclamationmark.triangle.fill")
                    .foregroundStyle(Theme.needs)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }
}

private struct AgentSettings: View {
    @Environment(AppState.self) private var state
    /// Apps whose parts are shown.
    @State private var open: Set<String> = []

    var body: some View {
        let groups = AgentGroup.from(state.status?.agents)
        let others = AgentGroup.notHere(state.status?.agents)
        Form {
            Section {
                if state.status == nil { Text("Looking for your AI apps…").foregroundStyle(.secondary) }
                ForEach(groups) { group in
                    SettingRow(title: group.name, text: group.says(toReopen: state.toReopen), isWarning: group.isWarning(toReopen: state.toReopen)) {
                        if !group.needGuide.isEmpty {
                            Button("Add Guide") { Task { await state.setAgents(group.needGuide, enabled: true) } }
                                .help("Installs a short guide that teaches \(group.name) to use the list well")
                        }
                        if group.hasParts {
                            Button(open.contains(group.id) ? "Hide" : "Choose") {
                                if open.contains(group.id) { open.remove(group.id) } else { open.insert(group.id) }
                            }
                            .buttonStyle(.link)
                            .tint(Theme.link)
                            .accessibilityLabel("Choose which parts of \(group.name)")
                        }
                        toggle(group.name, isOn: group.isOn) { on in await state.setAgents(group.toSwitch(on: on), enabled: on) }
                    }
                    .help(group.hasParts ? "" : group.members[0].configPath)
                    if open.contains(group.id) {
                        ForEach(group.members) { agent in
                            SettingRow(title: group.partName(agent), text: agent.problem ?? agent.configPath, isWarning: agent.problem != nil) {
                                toggle(agent.name, isOn: agent.configured) { on in await state.setAgent(agent, enabled: on) }
                            }
                            .padding(.leading, 22)
                        }
                    }
                }
            } header: {
                Text("These apps can read your list and add to it.").font(.body).foregroundStyle(.secondary)
            } footer: {
                if state.status != nil, !others.isEmpty {
                    Text("Fetchup \(groups.isEmpty ? "" : "also ")works with \(others). \(others.contains(" and ") ? "They show" : "It shows") up here once installed on this Mac.")
                        .foregroundStyle(.secondary)
                }
            }
            .disabled(state.busy || Instance.isSideBySide)
            ResultLine()
        }
        .formStyle(.grouped)
    }

    private func toggle(_ name: String, isOn: Bool, set: @escaping (Bool) async -> Void) -> some View {
        Toggle(name, isOn: Binding(get: { isOn }, set: { on in Task { await set(on) } }))
            .labelsHidden()
            .toggleStyle(.switch)
    }
}
