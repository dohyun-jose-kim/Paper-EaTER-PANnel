// Native Dashboard window (issue 38): sidebar and detail, read-only. The work
// screens and the working Dashboard role stay in Chrome.
import SwiftUI

// The fields of GET /api/papers that the launcher shows.
struct Paper: Decodable, Identifiable {
    var digest: String
    var filename: String
    var title: String
    var stage: String
    var status: String
    var id: String { digest }
    var stageKey: String { stage.isEmpty ? "import" : stage }
    var name: String { title.isEmpty ? filename : title }
    // The paper tab of the stage. A paper at Import opens Plan, as in Chrome.
    var view: String { "paper/\(digest)/\(stageKey == "import" ? "plan" : stageKey)" }
}

// GET /api/profiles. The scope is the header that GET /api/papers requires.
struct ProfileChoices: Decodable {
    struct Profile: Decodable { var id: String, name: String }
    var enabled: Bool
    var profiles: [Profile]?
    var active: String
    var scope: String
}

enum SidebarItem: Hashable {
    case alert(String)  // alert ID
    case stage(String)
}

// The seven stages with the labels of the Chrome pipeline bar.
let stages: [(key: String, label: String)] = [
    ("profile", "Profile"), ("import", "Import"), ("plan", "Plan"), ("run", "Run"),
    ("review", "Review"), ("finalize", "Finalize"), ("done", "Done"),
]

func stageLabel(_ key: String) -> String { stages.first { $0.key == key }?.label ?? key }

extension Model {
    // Profile covers every paper of the active profile.
    func papers(atStage key: String) -> [Paper] {
        (papers ?? []).filter { key == "profile" || $0.stageKey == key }
    }
    var paperProgress: String? {
        guard let papers else { return nil }
        let done = papers.filter { $0.stageKey == "done" }.count
        return "\(done) of \(papers.count) \(papers.count == 1 ? "paper" : "papers") done"
    }
    var stageSummary: String {
        stages.dropFirst().compactMap { st in
            let n = papers(atStage: st.key).count
            return n > 0 ? "\(st.label) \(n)" : nil
        }.joined(separator: " · ")
    }
    // Import-finished alerts ask nothing of the user.
    var attention: [Alert] { alerts.filter { ["review", "change", "failed"].contains($0.kind) } }
}

struct DashboardView: View {
    @ObservedObject var model: Model
    let showPanel: () -> Void
    let openChrome: (String?) -> Void

    // An alert that ended falls back to the Review stage.
    var selected: SidebarItem {
        if case .alert(let id) = model.selection, !model.attention.contains(where: { $0.id == id }) {
            return .stage("review")
        }
        return model.selection
    }

    var summary: String {
        guard model.connected else { return "Connecting…" }
        let n = model.s?.pipelines ?? 0
        return "\(n) active \(n == 1 ? "pipeline" : "pipelines")"
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Text(summary)
                Spacer()
                Button("Show panel", action: showPanel)
                Button("Open in Chrome") { openChrome(nil) }
            }.padding(8)
            Divider()
            HStack(spacing: 0) {
                sidebar.frame(width: 200)
                Divider()
                detail.frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
    }

    var sidebar: some View {
        List(selection: Binding(get: { selected }, set: { if let v = $0 { model.selection = v } })) {
            Section("Attention") {
                if model.attention.isEmpty { Text("Nothing waiting").foregroundStyle(.secondary) }
                ForEach(model.attention, id: \.id) { a in
                    alertRow(a).tag(SidebarItem.alert(a.id))
                }
            }
            Section("Stages") {
                ForEach(stages, id: \.key) { st in
                    HStack {
                        Text(st.label)
                        Spacer()
                        Text(model.papers == nil ? "—" : "\(model.papers(atStage: st.key).count)")
                            .monospacedDigit().foregroundStyle(.secondary)
                    }.tag(SidebarItem.stage(st.key))
                }
            }
        }.listStyle(.sidebar)
    }

    func alertLabel(_ kind: String) -> String {
        switch kind {
        case "review": return "Review"
        case "change": return "CLI change"
        default: return "Run error"
        }
    }

    func alertRow(_ a: Alert) -> some View {
        VStack(alignment: .leading) {
            HStack {
                Text(alertLabel(a.kind))
                Spacer()
                if a.kind == "review" { Text("\(a.count ?? 0)/\(a.total ?? 0)").monospacedDigit() }
            }.foregroundStyle(a.kind == "failed" ? Color.red : Color.orange)
            Text(a.own ? (a.title ?? "") : "Another profile")
                .font(.caption).foregroundStyle(.secondary).lineLimit(1)
        }
    }

    // The papers of the selected item, or the reason why none can show.
    var listed: (papers: [Paper], empty: String) {
        guard let all = model.papers else {
            return ([], model.needsProfile ? "Choose a profile in Chrome." : "Loading papers…")
        }
        switch selected {
        case .stage(let key):
            return (model.papers(atStage: key), "No papers in \(stageLabel(key)).")
        case .alert(let id):
            guard let a = model.attention.first(where: { $0.id == id }), a.own else {
                return ([], "This item belongs to another profile.")
            }
            let ids = Set(a.waiting ?? a.paper.map { [$0] } ?? [])
            return (all.filter { ids.contains($0.digest) }, "The paper is no longer in the library.")
        }
    }

    @ViewBuilder var detail: some View {
        let shown = listed
        if shown.papers.isEmpty {
            Text(shown.empty).foregroundStyle(.secondary)
        } else {
            List(shown.papers) { p in
                Button {
                    openChrome(p.view)
                } label: {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(String(p.digest.prefix(12))).font(.caption.monospaced())
                            .foregroundStyle(.secondary)
                        Text(p.name).bold().fixedSize(horizontal: false, vertical: true)
                        Text("\(stageLabel(p.stageKey)): \(p.status.isEmpty ? "—" : p.status)")
                            .font(.callout)
                            .foregroundStyle(
                                p.status == "error"
                                    ? Color.red : p.status == "waiting" ? Color.orange : Color.secondary)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .help("Open in Chrome")
            }
        }
    }
}
