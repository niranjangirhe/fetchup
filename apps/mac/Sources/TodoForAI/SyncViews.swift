import SwiftUI
import TodoCore

/// Below the list: says when changes aren't online, or need the person.
/// Nothing while all is well.
struct SyncLine: View {
    private var store: ListStore { .shared }

    var body: some View {
        if let sync = store.sync, let line = sync.shortLine {
            Button { Windows.shared.showSettings(tab: .list) } label: {
                HStack(spacing: 7) {
                    Image(systemName: Self.symbol(sync))
                        .font(.callout)
                        .foregroundStyle(sync.isTrouble ? Theme.needs : Theme.secondary)
                        .accessibilityHidden(true)
                    Text(line)
                        .font(.callout)
                        .foregroundStyle(sync.isTrouble ? Theme.needs : Theme.secondary)
                        // Not fixedSize: it makes a small window taller than
                        // it is, and all of it moves up under the toolbar.
                        .lineLimit(3)
                        .multilineTextAlignment(.leading)
                    Spacer(minLength: 0)
                }
                .padding(.horizontal, 18)
                .padding(.vertical, 6)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .help("Open Settings › Your List")
        }
    }

    static func symbol(_ s: SyncState) -> String {
        if !s.needsYou.isEmpty { return "exclamationmark.triangle.fill" }
        switch s.state {
        case "offline": return "wifi.slash"
        case "syncing": return "arrow.triangle.2.circlepath"
        case "first": return "arrow.down.circle"
        case "synced": return "checkmark.circle.fill"
        default: return "exclamationmark.triangle.fill"
        }
    }
}

/// Settings › Your List: how the exchange with the online list is going.
struct SyncRow: View {
    private var store: ListStore { .shared }
    @State private var working = false

    var body: some View {
        if let sync = store.sync, sync.on {
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                let bad = sync.isTrouble && sync.needsYou.isEmpty
                Image(systemName: SyncLine.symbol(sync.withoutNeeds))
                    .foregroundStyle(bad ? Theme.needs : sync.state == "synced" ? Theme.link : Theme.secondary)
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 3) {
                    TimelineView(.periodic(from: .now, by: 30)) { t in Text(sync.heading(now: t.date)) }
                    Text(sync.problem ?? "Your list is also on this Mac, so it works without a connection.")
                        .font(.callout)
                        .foregroundStyle(.secondary)
                }
                .fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 8)
                if let d = sync.problemDetail, !d.isEmpty { DetailsButton(text: d) }
                if sync.state != "direct" {
                    if working { ProgressView().controlSize(.small) }
                    Button("Sync Now") {
                        Task {
                            working = true
                            await store.syncNow()
                            working = false
                        }
                    }
                    .disabled(working)
                }
            }
        }
    }
}

/// Settings › Your List: the changes that couldn't be made online.
struct SyncChanges: View {
    private var store: ListStore { .shared }

    var body: some View {
        if let sync = store.sync, sync.on, !sync.needsYou.isEmpty {
            Section(SyncState.needsYouLine(sync.needsYou.count)) {
                ForEach(sync.needsYou) { SyncChangeRow(change: $0) }
            }
        }
    }
}

/// Settings › Advanced, for an online list with a copy on this Mac.
struct DownloadRow: View {
    private var store: ListStore { .shared }
    @State private var working = false

    var body: some View {
        if let sync = store.sync, sync.on, sync.state != "direct" {
            SettingRow(title: "Download the online list again",
                       text: sync.waiting > 0 ? "Possible when all changes are online." : "In case something looks wrong here.") {
                if working { ProgressView().controlSize(.small) }
                Button("Download") {
                    Task {
                        working = true
                        await store.downloadAgain()
                        working = false
                    }
                }
                .disabled(working || !sync.canDownload)
            }
        }
    }
}

private extension SyncState {
    /// How the exchange itself is going.
    var withoutNeeds: SyncState { var s = self; s.needsYou = []; return s }
}

private struct SyncChangeRow: View {
    let change: SyncChange
    private var store: ListStore { .shared }
    @State private var working = false

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if let title = change.title, !title.isEmpty { Text(title).fontWeight(.semibold) }
            Text(change.message).foregroundStyle(.secondary)
            ForEach(Array(change.changes.enumerated()), id: \.offset) { _, made in
                VStack(alignment: .leading, spacing: 2) {
                    Text("\(made.what) · \(Wording.ago(made.at))").font(.callout)
                    if let text = made.text, !text.isEmpty {
                        Text(text).lineLimit(6).textSelection(.enabled)
                            .padding(.leading, 9)
                            .overlay(alignment: .leading) { Rectangle().fill(Theme.hairline).frame(width: 2) }
                    }
                }
            }
            HStack {
                if !change.allText.isEmpty {
                    Button("Copy Text") {
                        NSPasteboard.general.clearContents()
                        NSPasteboard.general.setString(change.allText, forType: .string)
                        store.show(Toast("Copied"))
                    }
                }
                Spacer()
                if working { ProgressView().controlSize(.small) }
                Button("Discard…") { discard() }
                if change.canTryAgain {
                    if let id = change.itemId, store.row(id) != nil {
                        Button("Open To-do") { store.showAll(.overview); store.selection = id; Windows.shared.showList() }
                    }
                    Button("Try Again") { run { await store.retryChange(change.id) } }.prominentButton()
                }
                if change.canRestore { Button("Restore") { run { await store.restoreChange(change.id) } }.prominentButton() }
            }
            .disabled(working)
            .padding(.top, 2)
        }
        .fixedSize(horizontal: false, vertical: true)
        .padding(.vertical, 4)
    }

    private func discard() {
        let many = change.changes.count > 1
        Sheets.shared.mainQuestion = Confirmation(
            title: many ? "Discard these changes?" : "Discard this change?",
            text: (change.canRestore ? "The to-do stays deleted, and what" : "What") + " you wrote on this Mac is lost. This can’t be undone.",
            button: "Discard", returnConfirms: false, action: { run { await store.discardChange(change.id) } })
    }

    private func run(_ work: @escaping () async -> Void) {
        Task {
            working = true
            await work()
            working = false
        }
    }
}
