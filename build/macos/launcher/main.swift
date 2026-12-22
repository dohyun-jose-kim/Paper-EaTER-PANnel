import AppKit
import SwiftUI
@preconcurrency import UserNotifications

let args = CommandLine.arguments
// Development build (build-app.sh --dev): fake CLIs in Resources, separate -dev data root.
let devFakeCLI = Bundle.main.object(forInfoDictionaryKey: "PEPDevFakeCLI") as? Bool == true
let noBrowser = args.contains("--no-browser")  // automated checks only
let exposeToken = args.contains("--expose-token")  // automated checks only: writes out/token (0600)
let bundleDir = Bundle.main.bundleURL.deletingLastPathComponent()
let logURL = bundleDir.appendingPathComponent("launcher.log")

@MainActor func log(_ kind: String, _ fields: [String: Any] = [:]) {
    var rec = fields
    rec["at"] = ISO8601DateFormatter().string(from: Date())
    rec["src"] = "launcher"
    rec["kind"] = kind
    guard let d = try? JSONSerialization.data(withJSONObject: rec),
        var line = String(data: d, encoding: .utf8)
    else { return }
    line += "\n"
    if let h = try? FileHandle(forWritingTo: logURL) {
        h.seekToEndOfFile()
        h.write(line.data(using: .utf8)!)
        try? h.close()
    } else {
        try? line.write(to: logURL, atomically: false, encoding: .utf8)
    }
}

struct Snap: Decodable {
    var phase: String
    var done: Int
    var planned: Int
    var current: String
    var callElapsedS: Double
    var elapsedS: Double
    var reviewsWaiting: Int
    var callsPaused: Int
    var callsWaiting: Int
    var forceAvailable: Bool
    var longCall: Bool
    var tabs: Int
    var spines: Int
    var pipelines: Int
    var background: Bool
}

// One reason to notify the user. The backend derives the set from run state
// (issue 41). Kinds: import, failed, review, change. The ID is stable for one
// batch or run and kind. It is also the notification identifier.
struct Alert: Decodable {
    var id: String
    var kind: String
    var own: Bool
    var paper: String?
    var title: String?
    var count: Int?
    var total: Int?
    var waiting: [String]?  // own review alerts: the k papers
}

enum Choice: String { case stop, background, cancel, force }

@MainActor final class Model: ObservableObject {
    @Published var s: Snap?
    @Published var connected = false
    @Published var alerts: [Alert] = []
    @Published var papers: [Paper]?  // nil until a profile's list was read
    @Published var profileName = ""
    @Published var needsProfile = false  // profiles are on and none is active
    @Published var selection: SidebarItem = .stage("review")
    var active: Bool {
        guard let s else { return false }
        return ["processing", "waiting", "stopping"].contains(s.phase)
    }
}

// MARK: backend process and API

@MainActor final class Backend {
    let model: Model
    var proc: Process?
    var origin = "", token = ""
    var onTabClosed: ((Snap) -> Void)?
    var onState: ((Snap) -> Void)?
    var onAlerts: (([Alert], Bool) -> Void)?  // the full set; true for the first set since launch
    var alertsSeen = false
    var onShow: ((String) -> Void)?
    var onPapers: (() -> Void)?
    var refreshing = false, refreshAgain = false
    var profileID = ""
    var onExit: (() -> Void)?
    init(model: Model) { self.model = model }

    func start() throws {
        let p = Process()
        p.executableURL = Bundle.main.bundleURL.appendingPathComponent("Contents/MacOS/paper-eater-pannel")
        var arguments = ["-launcher"]
        if devFakeCLI {
            let fakeDir = Bundle.main.bundleURL.appendingPathComponent("Contents/Resources/fakecli")
            arguments += ["-dev-fake-cli", fakeDir.path]
            if let i = args.firstIndex(of: "--dev-data-root"), i + 1 < args.count {
                arguments += ["-data-root", args[i + 1]]
            }
        }
        p.arguments = arguments
        let out = Pipe()
        p.standardOutput = out
        p.terminationHandler = { pr in
            Task { @MainActor in
                log("backend-exit", ["status": Int(pr.terminationStatus)])
                self.model.connected = false
                self.onExit?()
            }
        }
        try p.run()
        proc = p
        // Read the one-line handshake before opening Chrome or connecting the spine.
        var buf = Data()
        while !buf.contains(0x0a) {
            let d = out.fileHandleForReading.availableData
            if d.isEmpty { break }
            buf.append(d)
        }
        let line = buf.split(separator: 0x0a).first ?? Data()
        let v = try JSONSerialization.jsonObject(with: Data(line)) as? [String: String] ?? [:]
        guard let address = v["origin"], URL(string: address)?.host == "127.0.0.1",
            let secret = v["token"], !secret.isEmpty
        else { throw URLError(.badServerResponse) }
        origin = address
        token = secret
        log("backend-start", ["pid": Int(p.processIdentifier), "origin": origin])
        if exposeToken {
            let f = bundleDir.appendingPathComponent("token").path
            let fd = Darwin.open(f, O_WRONLY | O_CREAT | O_EXCL, 0o600)
            guard fd >= 0 else { throw POSIXError(POSIXErrorCode(rawValue: errno) ?? .EIO) }
            let handle = FileHandle(fileDescriptor: fd, closeOnDealloc: true)
            do {
                try handle.write(contentsOf: Data((origin + " " + token).utf8))
                try handle.close()
            } catch {
                unlink(f)
                throw error
            }
        }
        Task { await stream() }
    }

    var dashboardURL: URL { URL(string: origin + "/ui/#t=" + token)! }

    func request(_ path: String, _ body: [String: String] = [:], timeout: TimeInterval = 10) async -> [String:
        Any]?
    {
        var r = URLRequest(url: URL(string: origin + path)!, timeoutInterval: timeout)
        r.httpMethod = "POST"
        r.setValue(token, forHTTPHeaderField: "X-App-Token")
        r.setValue("application/json", forHTTPHeaderField: "Content-Type")
        r.httpBody = try? JSONSerialization.data(withJSONObject: body)
        guard let (d, response) = try? await URLSession.shared.data(for: r),
            (response as? HTTPURLResponse)?.statusCode == 200
        else { return nil }
        return try? JSONSerialization.jsonObject(with: d) as? [String: Any]
    }

    func getAlerts() async -> [Alert]? { await get([Alert].self, "/api/alerts") }

    func get<T: Decodable>(_ type: T.Type, _ path: String, scope: String? = nil) async -> T? {
        var r = URLRequest(url: URL(string: origin + path)!, timeoutInterval: 10)
        r.setValue(token, forHTTPHeaderField: "X-App-Token")
        r.setValue(scope, forHTTPHeaderField: "X-Profile-Scope")
        guard let (d, response) = try? await URLSession.shared.data(for: r),
            (response as? HTTPURLResponse)?.statusCode == 200
        else { return nil }
        return try? JSONDecoder().decode(T.self, from: d)
    }

    // Read the paper list for the panel and the native window. Requests are
    // coalesced: at most one read per second.
    func refreshPapers() {
        if refreshing {
            refreshAgain = true
            return
        }
        refreshing = true
        Task {
            repeat {
                refreshAgain = false
                await loadPapers()
                try? await Task.sleep(nanoseconds: 1_000_000_000)
            } while refreshAgain
            refreshing = false
        }
    }

    // A failed read keeps the last list. A profile switch sends another event.
    func loadPapers() async {
        guard let p = await get(ProfileChoices.self, "/api/profiles") else { return }
        model.needsProfile = p.enabled && p.active.isEmpty
        if model.needsProfile {
            model.papers = nil
            model.profileName = ""
            profileID = ""
        } else {
            if p.active != profileID {
                model.papers = nil  // never show the previous profile's papers
                profileID = p.active
            }
            model.profileName = p.profiles?.first { $0.id == p.active }?.name ?? ""
            if let list = await get([Paper].self, "/api/papers", scope: p.scope) { model.papers = list }
        }
        onPapers?()
    }

    // The event stream starts at the newest event, so read the current set after each connect.
    func seedAlerts() async {
        guard let list = await getAlerts() else { return }
        onAlerts?(list, !alertsSeen)
        alertsSeen = true
    }

    // fetch-SSE client, the same contract the Chrome tab uses.
    func stream() async {
        var lastID: String?
        while proc?.isRunning == true {
            var r = URLRequest(url: URL(string: origin + "/api/events")!, timeoutInterval: 3600)
            r.setValue(token, forHTTPHeaderField: "X-App-Token")
            r.setValue("spine", forHTTPHeaderField: "X-Client")
            r.setValue(lastID, forHTTPHeaderField: "Last-Event-ID")
            do {
                let (bytes, response) = try await URLSession.shared.bytes(for: r)
                guard (response as? HTTPURLResponse)?.statusCode == 200 else {
                    throw URLError(.badServerResponse)
                }
                model.connected = true
                Task { await seedAlerts() }
                refreshPapers()
                var type = ""
                var id = ""
                for try await line in bytes.lines {
                    if line.hasPrefix("id: ") {
                        id = String(line.dropFirst(4))
                    } else if line.hasPrefix("event: ") {
                        type = String(line.dropFirst(7))
                    } else if line.hasPrefix("data: "), let d = line.dropFirst(6).data(using: .utf8) {
                        lastID = id
                        if type == "lifecycle", let s = try? JSONDecoder().decode(Snap.self, from: d) {
                            let old = model.s
                            model.s = s
                            onState?(s)
                            // A new snapshot every second during a call is not a paper change.
                            if old?.phase != s.phase || old?.done != s.done || old?.pipelines != s.pipelines
                                || old?.reviewsWaiting != s.reviewsWaiting || old?.callsPaused != s.callsPaused
                                || old?.callsWaiting != s.callsWaiting
                            {
                                refreshPapers()
                            }
                        }
                        if ["profile", "paper", "paper-summary", "review", "run", "trash", "resync", "alerts"]
                            .contains(type)
                        {
                            refreshPapers()
                        }
                        if type == "show", let o = try? JSONDecoder().decode([String: String].self, from: d),
                            let view = o["view"]
                        {
                            onShow?(view)
                        }
                        if type == "alerts", let list = try? JSONDecoder().decode([Alert].self, from: d) {
                            onAlerts?(list, false)
                        }
                        if type == "tab-closed",
                            let o = try? JSONSerialization.jsonObject(with: d) as? [String: Any],
                            let sd = try? JSONSerialization.data(withJSONObject: o["state"] ?? [:]),
                            let s = try? JSONDecoder().decode(Snap.self, from: sd)
                        {
                            log("tab-closed-received", ["closingBeacon": o["closingBeacon"] ?? false])
                            onTabClosed?(s)
                        }
                    }
                }
            } catch {}
            model.connected = false
            try? await Task.sleep(nanoseconds: 1_000_000_000)
        }
    }
}

// MARK: spine panel

struct SpineView: View {
    @ObservedObject var model: Model
    let navigate: (String) -> Void
    let open: () -> Void, openWindow: () -> Void, cancelCall: () -> Void, quit: () -> Void, force: () -> Void
    func mmss(_ s: Double) -> String { String(format: "%d:%02d", Int(s) / 60, Int(s) % 60) }
    var title: String {
        switch model.s?.phase {
        case "processing": return "Processing"
        case "waiting": return "Waiting"
        case "stopping": return "Stopping…"
        case "stopped": return "Stopped"
        default: return model.connected ? "Idle" : "Connecting…"
        }
    }
    var color: Color {
        model.s?.longCall == true ? .orange : (model.s?.phase == "processing" ? .green : .blue)
    }
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Circle().fill(color).frame(width: 9, height: 9)
                Text(title).font(.headline)
                Spacer()
                if let s = model.s { Text(mmss(s.elapsedS)).monospacedDigit().foregroundStyle(.secondary) }
            }
            if let s = model.s {
                if let progress = model.paperProgress {
                    Text(progress).font(.callout)
                    if !model.stageSummary.isEmpty {
                        Text(model.stageSummary).font(.caption).foregroundStyle(.secondary)
                    }
                }
                if s.phase == "processing" && !s.current.isEmpty {
                    Text("Current call: \(s.current) · \(Int(s.callElapsedS))s").font(.callout)
                }
                if s.longCall {
                    Label(
                        "Long-running call. You decide whether to cancel.",
                        systemImage: "clock.badge.exclamationmark"
                    ).foregroundStyle(.orange).font(.callout)
                }
                if s.callsPaused > 0 {
                    Button("\(s.callsPaused) \(s.callsPaused == 1 ? "call" : "calls") paused after a CLI change") { navigate("pauses") }
                }
                if s.reviewsWaiting > 0 {
                    Button("\(s.reviewsWaiting) \(s.reviewsWaiting == 1 ? "item" : "items") waiting for your review") { navigate("reviews") }
                }
                Label(
                    s.tabs > 0 ? "Dashboard open in Chrome" : "No dashboard tab open",
                    systemImage: s.tabs > 0 ? "macwindow" : "macwindow.badge.plus"
                )
                .font(.caption).foregroundStyle(.secondary)
                if s.background { Text("Running in background").font(.caption).foregroundStyle(.secondary) }
            }
            if model.s?.forceAvailable == true { Button("Force quit now", action: force) }
            Divider()
            HStack {
                Button("Open dashboard", action: open)
                Button("Open window", action: openWindow)
            }
            HStack {
                Button("Cancel call…", action: cancelCall).disabled(model.s?.phase != "processing")
                Spacer()
                Button("Quit…", action: quit)
            }
        }.padding(14).frame(width: 330)
    }
}

// MARK: app delegate

@MainActor
final class AppDelegate: NSObject, NSApplicationDelegate, NSPopoverDelegate, UNUserNotificationCenterDelegate
{
    let model = Model()
    lazy var backend = Backend(model: model)
    var item: NSStatusItem!
    let popover = NSPopover()
    var pendingQuit = false
    var loggingOut = false
    var forceAlert: NSAlert?
    var offeredForce = false
    var quitFromSpine = false

    func applicationDidFinishLaunching(_ n: Notification) {
        NSApp.setActivationPolicy(.regular)
        let menu = NSMenu()
        let appItem = NSMenuItem()
        menu.addItem(appItem)
        let sub = NSMenu()
        sub.addItem(
            withTitle: "Quit Paper-EaTER-PANnel", action: #selector(NSApplication.terminate(_:)),
            keyEquivalent: "q")
        appItem.submenu = sub
        NSApp.mainMenu = menu

        item = NSStatusBar.system.statusItem(withLength: 100)
        if let menuIcon = Bundle.main.image(forResource: "MenuBarIcon") {
            menuIcon.isTemplate = true
            menuIcon.size = NSSize(width: 18, height: 18)
            menuIcon.accessibilityDescription = "Paper-EaTER-PANnel"
            item.button?.image = menuIcon
        } else {
            item.button?.image = NSImage(
                systemSymbolName: "doc.text.magnifyingglass", accessibilityDescription: "Paper-EaTER-PANnel")
        }
        item.button?.imagePosition = .imageLeading
        item.button?.action = #selector(togglePopover)
        item.button?.target = self
        popover.contentViewController = NSHostingController(
            rootView: SpineView(
                model: model,
                navigate: { [weak self] view in self?.openDashboard(view: view) },
                open: { [weak self] in self?.openDashboard() },
                openWindow: { [weak self] in self?.showWindow() },
                cancelCall: { [weak self] in self?.cancelCall() },
                quit: { [weak self] in
                    self?.quitFromSpine = true
                    NSApp.terminate(nil)
                },
                force: { [weak self] in self?.forceQuit() }))
        popover.behavior = .transient
        popover.delegate = self

        let c = UNUserNotificationCenter.current()
        c.delegate = self
        let open = UNNotificationAction(identifier: "OPEN", title: "Open dashboard", options: [.foreground])
        let stop = UNNotificationAction(identifier: "STOP", title: "Stop & quit…", options: [.foreground])
        c.setNotificationCategories([
            UNNotificationCategory(identifier: "TAB", actions: [open, stop], intentIdentifiers: [])
        ])
        c.requestAuthorization(options: [.alert, .sound]) { ok, err in
            Task { @MainActor in
                log("notify-auth", ["granted": ok, "error": err?.localizedDescription ?? ""])
            }
        }

        backend.onTabClosed = { [weak self] s in self?.tabClosed(s) }
        backend.onExit = { [weak self] in self?.backendExited() }
        backend.onAlerts = { [weak self] list, seed in
            guard let self else { return }
            self.model.alerts = list
            // A selected alert that ended does not come back on its own.
            if case .alert(let id) = self.model.selection, !self.model.attention.contains(where: { $0.id == id }) {
                self.model.selection = .stage("review")
            }
            self.alertsChanged(list, seed: seed)
        }
        backend.onShow = { [weak self] view in
            log("show", ["view": view])
            if view == "window" { self?.showWindow() } else if view == "panel" { self?.showPopover() }
        }
        backend.onPapers = { [weak self] in
            self?.refreshIcon()
            self?.updateWindowTitle()
        }
        backend.onState = { [weak self] s in
            self?.refreshIcon()
            if s.forceAvailable { self?.offerForce() }
        }
        do { try backend.start() } catch {
            log("backend-start-failed", ["error": error.localizedDescription])
            if backend.proc?.isRunning == true { backend.proc?.terminate() } else { NSApp.terminate(nil) }
            return
        }
        if !noBrowser { openDashboard() }
        log("launch")
    }

    func refreshIcon() {
        guard let s = model.s else { return }
        // Papers done of all papers. No screen shows call counts.
        let count = model.papers.map { "\($0.filter { $0.stageKey == "done" }.count)/\($0.count)" }
        let t =
            s.phase == "processing"
            ? " \(count ?? "Processing")" : (s.phase == "waiting" ? " Waiting" : "")
        item.button?.title = t + (s.longCall ? " ⏱" : "")
        NSApp.dockTile.badgeLabel = s.phase == "processing" ? count : nil
    }

    @objc func togglePopover() {
        if popover.isShown { popover.performClose(nil) } else { showPopover() }
    }
    func showPopover() {
        // Activate first: activating after show can raise the window and close the transient panel.
        NSApp.activate(ignoringOtherApps: true)
        if popover.isShown {
            popover.contentViewController?.view.window?.makeKeyAndOrderFront(nil)
        } else if let b = item.button {
            popover.show(relativeTo: b.bounds, of: b, preferredEdge: .minY)
        }
        // A request from Chrome arrives while another app is in front.
        popover.contentViewController?.view.window?.orderFrontRegardless()
        popover.contentViewController?.view.window?.makeKey()
    }

    // MARK: native window

    // One instance. Closing hides it; opening it again restores it.
    var dashboardWindow: NSWindow?

    func makeWindow() -> NSWindow {
        let host = NSHostingController(
            rootView: DashboardView(
                model: model,
                showPanel: { [weak self] in self?.showPopover() },
                openChrome: { [weak self] view in self?.openDashboard(view: view) }))
        host.sizingOptions = []
        let w = NSWindow(contentViewController: host)
        w.styleMask = [.titled, .closable, .miniaturizable, .resizable]
        w.isReleasedWhenClosed = false
        w.setContentSize(NSSize(width: 720, height: 440))
        w.contentMinSize = NSSize(width: 560, height: 320)
        w.center()
        w.setFrameAutosaveName("Dashboard")
        return w
    }

    func updateWindowTitle() {
        dashboardWindow?.title =
            model.profileName.isEmpty ? "Paper-EaTER-PANnel" : "Paper-EaTER-PANnel — \(model.profileName)"
    }

    func showWindow() {
        let window = dashboardWindow ?? makeWindow()
        dashboardWindow = window
        updateWindowTitle()
        if window.isMiniaturized { window.deminiaturize(nil) }
        window.makeKeyAndOrderFront(nil)
        window.orderFrontRegardless()
        NSApp.activate(ignoringOtherApps: true)
        backend.refreshPapers()
    }

    func popoverShouldDetach(_ p: NSPopover) -> Bool {
        log("popover-detach")
        return true
    }
    // Dock mode: clicking the Dock icon opens the spine panel.
    func applicationShouldHandleReopen(_ s: NSApplication, hasVisibleWindows: Bool) -> Bool {
        showPopover()
        return false
    }

    func openDashboard(view: String? = nil) {
        // One working Dashboard per session. If it is connected, do not open a
        // second tab. Bring Chrome to the front. Automatic activation of the
        // right tab is undecided. A requested view reaches the Dashboard
        // through the backend; if that fails, open the view in a new tab.
        if (model.s?.tabs ?? 0) > 0 {
            NSRunningApplication.runningApplications(withBundleIdentifier: "com.google.Chrome").first?.activate()
            if let view {
                Task {
                    if await backend.request("/api/dashboard/navigate", ["view": view]) == nil {
                        openDashboardTab(view: view)
                    }
                }
            }
            return
        }
        openDashboardTab(view: view)
    }

    func openDashboardTab(view: String?) {
        var target = URLComponents(url: backend.dashboardURL, resolvingAgainstBaseURL: false)!
        if let view { target.queryItems = [URLQueryItem(name: "view", value: view)] }
        let p = Process()
        p.executableURL = URL(fileURLWithPath: "/usr/bin/open")
        p.arguments = ["-a", "Google Chrome", target.url!.absoluteString]
        try? p.run()
    }

    func cancelCall() {
        guard let current = model.s?.current else { return }
        let a = NSAlert()
        a.messageText = "Cancel \(current)?"
        a.informativeText = "Processing will continue with the next call."
        a.addButton(withTitle: "Cancel call")
        a.addButton(withTitle: "Keep running")
        NSApp.activate(ignoringOtherApps: true)
        if a.runModal() == .alertFirstButtonReturn {
            Task {
                if await backend.request("/api/cancel-call", ["current": current]) == nil {
                    let alert = NSAlert()
                    alert.messageText = "The call could not be cancelled."
                    alert.runModal()
                }
            }
        }
    }

    // A closed dashboard tab during work becomes a notification with actions.
    func tabClosed(_ s: Snap) {
        Task {
            let center = UNUserNotificationCenter.current()
            let st = await center.notificationSettings()
            guard st.authorizationStatus == .authorized || st.authorizationStatus == .provisional else {
                log("notify-fallback", ["status": st.authorizationStatus.rawValue])  // open the spine panel itself
                showPopover()
                return
            }
            let c = UNMutableNotificationContent()
            c.title = "Processing continues in the background"
            let progress = model.paperProgress.map { "\($0) · " } ?? ""
            c.body = "\(progress)\(s.reviewsWaiting) review items waiting. The menu bar icon shows progress."
            c.categoryIdentifier = "TAB"
            do {
                try await center.add(
                    UNNotificationRequest(identifier: UUID().uuidString, content: c, trigger: nil))
                log("notify-post")
            } catch {
                log("notify-post", ["error": error.localizedDescription])
                showPopover()
            }
        }
    }
    // MARK: alert notifications

    // Alert IDs already posted or seen, with their counts. They survive
    // reconnects, so a repeated set posts nothing. An ID leaves when its reason ends.
    var posted: [String: (count: Int, total: Int)] = [:]

    func alertsChanged(_ list: [Alert], seed: Bool) {
        let ids = Set(list.map(\.id))
        let center = UNUserNotificationCenter.current()
        let gone = Set(posted.keys).subtracting(ids)
        if !gone.isEmpty {
            center.removeDeliveredNotifications(withIdentifiers: Array(gone))
            center.removePendingNotificationRequests(withIdentifiers: Array(gone))
            for id in gone { posted[id] = nil }
        }
        if seed {
            // Old alerts are not announced again. Remove notices of an earlier launch whose reason ended.
            Task {
                let old = await center.deliveredNotifications()
                    .filter { $0.request.content.userInfo["alert"] != nil && !ids.contains($0.request.identifier) }
                    .map(\.request.identifier)
                center.removeDeliveredNotifications(withIdentifiers: old)
            }
        }
        for a in list {
            let old = posted[a.id]
            let new = (count: a.count ?? 0, total: a.total ?? 0)
            posted[a.id] = new
            if seed { continue }
            if let old {
                // A review notice shows k/n. A higher k announces again; other changes are quiet.
                if a.kind == "review" && old != new { postAlert(a, quiet: new.count <= old.count) }
            } else {
                postAlert(a)
            }
        }
    }

    func alertText(_ a: Alert) -> (String, String) {
        var subject = "A paper in another profile"
        if a.own {
            let name = (a.title ?? "").prefix(100)
            subject = name.isEmpty ? "A paper" : "\u{201C}\(name)\u{201D}"
        }
        switch a.kind {
        case "import":
            let n = a.total ?? 1
            // n counts the registered PDFs of the batch, supplements included.
            let papers = "\(n) \(n == 1 ? "PDF" : "PDFs") imported"
            return ("Import finished", a.own ? "\(papers)." : "\(papers) in another profile.")
        case "review":
            let k = a.count ?? 1, n = a.total ?? 1
            if n == 1 { return ("Review needed", "\(subject) waits for your review (\(k)/\(n)).") }
            let batch = a.own ? "an import" : "an import in another profile"
            return ("Review needed", "\(k)/\(n) papers of \(batch) wait for review.")
        case "change": return ("CLI change needs a decision", "\(subject) is paused until you decide.")
        default: return ("Run error", "\(subject) failed.")  // failed
        }
    }

    // A quiet post only replaces the text of a notice that is still shown.
    func postAlert(_ a: Alert, quiet: Bool = false) {
        Task {
            let center = UNUserNotificationCenter.current()
            if quiet {
                let shown = await center.deliveredNotifications().map(\.request.identifier)
                guard shown.contains(a.id) else { return }
            }
            let st = await center.notificationSettings()
            guard st.authorizationStatus == .authorized || st.authorizationStatus == .provisional else {
                log("notify-fallback", ["status": st.authorizationStatus.rawValue, "kind": a.kind])
                showPopover()
                return
            }
            let c = UNMutableNotificationContent()
            (c.title, c.body) = alertText(a)
            c.userInfo = ["alert": a.id]
            if quiet { c.interruptionLevel = .passive }
            // The alert may have ended or changed while this task waited.
            guard let cur = posted[a.id], cur == (count: a.count ?? 0, total: a.total ?? 0) else { return }
            do {
                // The same identifier replaces an earlier notice of this batch or run and kind.
                try await center.add(UNNotificationRequest(identifier: a.id, content: c, trigger: nil))
                log("notify-post", ["kind": a.kind])
            } catch {
                log("notify-post", ["error": error.localizedDescription])
                showPopover()
            }
        }
    }

    // Check the target again. The reason may have ended, or the paper may belong to another profile.
    func alertClicked(_ id: String) {
        Task {
            guard let a = await backend.getAlerts()?.first(where: { $0.id == id }) else {
                log("notify-stale")
                showPopover()
                return
            }
            guard a.own, let paper = a.paper else {
                openDashboard()
                return
            }
            switch a.kind {
            case "review": openDashboard(view: "paper/\(paper)/review")
            case "change": openDashboard(view: "pauses")
            default: openDashboard(view: "paper/\(paper)/result")
            }
        }
    }

    nonisolated func userNotificationCenter(_ c: UNUserNotificationCenter, willPresent n: UNNotification)
        async -> UNNotificationPresentationOptions
    { n.request.content.interruptionLevel == .passive ? [.list] : [.banner, .list] }
    nonisolated func userNotificationCenter(
        _ c: UNUserNotificationCenter, didReceive r: UNNotificationResponse
    ) async {
        let id = r.actionIdentifier
        let alert = r.notification.request.content.userInfo["alert"] as? String
        await MainActor.run {
            log("notify-action", ["action": id])
            if let alert {
                alertClicked(alert)
            } else if id == "STOP" { NSApp.terminate(nil) } else { openDashboard() }
        }
    }

    // MARK: quit

    func quitReason() -> String {
        guard let ev = NSAppleEventManager.shared().currentAppleEvent else { return "no-apple-event" }
        guard
            let d = ev.paramDescriptor(forKeyword: AEKeyword(kAEQuitReason))
                ?? ev.attributeDescriptor(forKeyword: AEKeyword(kAEQuitReason))
        else { return "no-reason" }
        let v = d.enumCodeValue
        let s = String(bytes: [24, 16, 8, 0].map { UInt8((v >> $0) & 0xff) }, encoding: .ascii) ?? "\(v)"
        return s
    }

    func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
        let reason = quitReason()
        log("quit-event", ["reason": reason, "active": model.active, "fromSpine": quitFromSpine])
        guard let child = backend.proc, child.isRunning else { return .terminateNow }
        if ["logo", "rlgo", "rrst", "rsdn", "rest", "shut"].contains(reason) {
            pendingQuit = true
            loggingOut = true
            NSApp.abortModal()
            forceAlert?.window.close()
            child.terminate()
            DispatchQueue.main.asyncAfter(deadline: .now() + 8) {
                if child.isRunning { kill(child.processIdentifier, SIGKILL) }
                NSApp.reply(toApplicationShouldTerminate: true)
            }
        } else if !pendingQuit {
            pendingQuit = true
            let source = quitFromSpine ? "the menu bar panel" : "the app"
            quitFromSpine = false
            Task { await ask(source: source) }
        }
        return .terminateLater
    }

    func ask(source: String) async {
        if !noBrowser && (model.s?.tabs ?? 0) > 0 {
            NSRunningApplication.runningApplications(withBundleIdentifier: "com.google.Chrome").first?
                .activate()
        }
        var result = await backend.request("/api/ask", ["source": source], timeout: 604800)
        if result?["via"] as? String == "batch", let id = result?["batch"] as? String {
            let alert = NSAlert()
            alert.messageText = "Discard this PDF batch before quitting?"
            alert.informativeText = "All unregistered selections will be lost."
            alert.addButton(withTitle: "Keep reviewing")
            alert.addButton(withTitle: "Discard batch")
            guard alert.runModal() == .alertSecondButtonReturn else { keepRunning(); return }
            result = await backend.request("/api/ask", ["source": source, "batch": id], timeout: 604800)
        }
        guard !loggingOut else { return }
        let choice: Choice
        let via = result?["via"] as? String
        switch via {
        case "idle":
            // Ask initiated shutdown. The child exit callback replies to AppKit.
            return
        case "tab":
            guard let answer = Choice(rawValue: result?["choice"] as? String ?? "") else {
                keepRunning()
                return
            }
            choice = answer
        case "none":
            let alert = NSAlert()
            alert.messageText = "Processing is still running"
            if let s = model.s {
                let progress = model.paperProgress.map { "\($0), " } ?? ""
                alert.informativeText = "\(progress)\(s.reviewsWaiting) review items waiting."
            }
            for title in ["Stop and quit", "Keep running in background", "Don't quit"] {
                alert.addButton(withTitle: title).keyEquivalent = ""
            }
            alert.window.defaultButtonCell = nil
            NSApp.activate(ignoringOtherApps: true)
            switch alert.runModal() {
            case .alertFirstButtonReturn: choice = .stop
            case .alertSecondButtonReturn: choice = .background
            default: choice = .cancel
            }
        default:
            log("ask-failed")
            keepRunning()
            return
        }
        guard !loggingOut else { return }
        let applied = await backend.request("/api/quit", ["choice": choice.rawValue, "source": source])
        guard !loggingOut else { return }
        log(
            "answer",
            ["via": via == "none" ? "native" : "tab", "choice": choice.rawValue, "applied": applied != nil])
        if applied == nil || choice == .cancel || choice == .background { keepRunning() }
    }

    func keepRunning() {
        pendingQuit = false
        NSApp.reply(toApplicationShouldTerminate: false)
    }

    func offerForce() {
        guard !offeredForce, !loggingOut else { return }
        offeredForce = true
        let alert = NSAlert()
        alert.messageText = "Processing is still stopping"
        alert.informativeText = "You can keep waiting for an orderly stop or force the app to quit now."
        let wait = alert.addButton(withTitle: "Keep waiting")
        wait.target = self
        wait.action = #selector(closeForceAlert)
        let force = alert.addButton(withTitle: "Force quit now")
        force.target = self
        force.action = #selector(forceQuit)
        forceAlert = alert
        NSApp.activate(ignoringOtherApps: true)
        alert.window.makeKeyAndOrderFront(nil)
    }

    @objc func closeForceAlert() {
        forceAlert?.window.orderOut(nil)
        forceAlert = nil
    }

    @objc func forceQuit() {
        closeForceAlert()
        Task { _ = await backend.request("/api/quit", ["choice": "force"]) }
    }

    func backendExited() {
        NSApp.abortModal()
        closeForceAlert()
        if pendingQuit { NSApp.reply(toApplicationShouldTerminate: true) } else { NSApp.terminate(nil) }
    }
}

let app = NSApplication.shared
let delegate = AppDelegate()
app.delegate = delegate
app.run()
