// QuitSpine: decision prototype launcher. Not product code.
// It starts the fake backend, shows a menu bar spine panel, handles Apple
// Event quit, and turns a closed dashboard tab into a notification.
import AppKit
import SwiftUI
@preconcurrency import UserNotifications

let args = CommandLine.arguments
let dockMode = args.contains("--dock")
let noBrowser = args.contains("--no-browser")   // automated checks only
let exposeToken = args.contains("--expose-token") // automated checks only: writes out/token (0600)
let bundleDir = Bundle.main.bundleURL.deletingLastPathComponent()
let logURL = bundleDir.appendingPathComponent("launcher.log")

func log(_ kind: String, _ fields: [String: Any] = [:]) {
    var rec = fields
    rec["at"] = ISO8601DateFormatter().string(from: Date()); rec["src"] = "launcher"; rec["kind"] = kind
    guard let d = try? JSONSerialization.data(withJSONObject: rec), var line = String(data: d, encoding: .utf8) else { return }
    line += "\n"
    if let h = try? FileHandle(forWritingTo: logURL) { h.seekToEndOfFile(); h.write(line.data(using: .utf8)!); try? h.close() }
    else { try? line.write(to: logURL, atomically: false, encoding: .utf8) }
}

struct Snap: Decodable {
    var phase: String; var done: Int; var planned: Int; var current: String
    var callElapsedS: Double; var elapsedS: Double; var reviewsWaiting: Int
    var longCall: Bool; var tabs: Int; var spines: Int; var background: Bool
}

enum Choice: String { case stop, background, cancel }

@MainActor final class Model: ObservableObject {
    @Published var s: Snap?
    @Published var connected = false
    var active: Bool { guard let s else { return false }; return ["processing", "waiting", "stopping"].contains(s.phase) }
}

// MARK: backend process and API

@MainActor final class Backend {
    let model: Model
    var proc: Process?
    var origin = "", token = ""
    var onTabClosed: ((Snap) -> Void)?
    var onExit: (() -> Void)?
    init(model: Model) { self.model = model }

    func start() throws {
        let p = Process()
        p.executableURL = Bundle.main.bundleURL.appendingPathComponent("Contents/MacOS/quitspine-backend")
        p.arguments = ["-log", bundleDir.appendingPathComponent("backend.log").path]
        let out = Pipe(); p.standardOutput = out
        p.terminationHandler = { pr in
            Task { @MainActor in log("backend-exit", ["status": Int(pr.terminationStatus)]); self.model.connected = false; self.onExit?() }
        }
        try p.run(); proc = p
        // First stdout line: {"origin": ..., "token": ...}; the token never touches disk.
        var buf = Data()
        while !buf.contains(0x0a) { let d = out.fileHandleForReading.availableData; if d.isEmpty { break }; buf.append(d) }
        let line = buf.split(separator: 0x0a).first ?? Data()
        let v = try JSONSerialization.jsonObject(with: Data(line)) as? [String: String] ?? [:]
        origin = v["origin"] ?? ""; token = v["token"] ?? ""
        log("backend-start", ["pid": Int(p.processIdentifier), "origin": origin])
        if exposeToken {
            let f = bundleDir.appendingPathComponent("token").path
            FileManager.default.createFile(atPath: f, contents: (origin + " " + token).data(using: .utf8), attributes: [.posixPermissions: 0o600])
        }
        Task { await stream() }
    }

    var dashboardURL: URL { URL(string: origin + "/#t=" + token)! }

    func request(_ path: String, _ body: [String: String] = [:], timeout: TimeInterval = 10) async -> [String: Any]? {
        var r = URLRequest(url: URL(string: origin + path)!, timeoutInterval: timeout)
        r.httpMethod = "POST"; r.setValue(token, forHTTPHeaderField: "X-App-Token")
        r.setValue("application/json", forHTTPHeaderField: "Content-Type")
        r.httpBody = try? JSONSerialization.data(withJSONObject: body)
        guard let (d, _) = try? await URLSession.shared.data(for: r) else { return nil }
        return try? JSONSerialization.jsonObject(with: d) as? [String: Any]
    }

    // fetch-SSE client, the same contract the Chrome tab uses.
    func stream() async {
        while proc?.isRunning == true {
            var r = URLRequest(url: URL(string: origin + "/api/events")!, timeoutInterval: 3600)
            r.setValue(token, forHTTPHeaderField: "X-App-Token"); r.setValue("spine", forHTTPHeaderField: "X-Client")
            do {
                let (bytes, _) = try await URLSession.shared.bytes(for: r)
                model.connected = true
                var type = ""
                for try await line in bytes.lines {
                    if line.hasPrefix("event: ") { type = String(line.dropFirst(7)) }
                    else if line.hasPrefix("data: "), let d = line.dropFirst(6).data(using: .utf8) {
                        if type == "state", let s = try? JSONDecoder().decode(Snap.self, from: d) { model.s = s }
                        if type == "tab-closed", let o = try? JSONSerialization.jsonObject(with: d) as? [String: Any],
                           let sd = try? JSONSerialization.data(withJSONObject: o["state"] ?? [:]),
                           let s = try? JSONDecoder().decode(Snap.self, from: sd) {
                            log("tab-closed-received", ["closingBeacon": o["closingBeacon"] ?? false]); onTabClosed?(s)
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
    let open: () -> Void, cancelCall: () -> Void, quit: () -> Void
    func mmss(_ s: Double) -> String { String(format: "%d:%02d", Int(s) / 60, Int(s) % 60) }
    var title: String {
        switch model.s?.phase { case "processing": return "Processing"; case "waiting": return "Waiting for your review"
        case "stopping": return "Stopping…"; case "stopped": return "Stopped"; default: return model.connected ? "Idle" : "Connecting…" }
    }
    var color: Color { model.s?.longCall == true ? .orange : (model.s?.phase == "processing" ? .green : .blue) }
    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack { Circle().fill(color).frame(width: 9, height: 9); Text(title).font(.headline); Spacer()
                if let s = model.s { Text(mmss(s.elapsedS)).monospacedDigit().foregroundStyle(.secondary) } }
            if let s = model.s {
                ProgressView(value: Double(s.done), total: Double(max(s.planned, 1)))
                Text(s.phase == "processing" ? "Call \(s.done + 1) of \(s.planned) · \(s.current) · \(Int(s.callElapsedS))s" : "\(s.done) of \(s.planned) calls done")
                    .font(.callout)
                if s.longCall { Label("Long-running call. You decide whether to cancel.", systemImage: "clock.badge.exclamationmark").foregroundStyle(.orange).font(.callout) }
                if s.reviewsWaiting > 0 { Label("\(s.reviewsWaiting) review items waiting", systemImage: "tray.full").font(.callout) }
                Label(s.tabs > 0 ? "Dashboard open in Chrome" : "No dashboard tab open", systemImage: s.tabs > 0 ? "macwindow" : "macwindow.badge.plus")
                    .font(.caption).foregroundStyle(.secondary)
                if s.background { Text("Running in background").font(.caption).foregroundStyle(.secondary) }
            }
            Divider()
            HStack {
                Button("Open dashboard", action: open)
                Button("Cancel call…", action: cancelCall).disabled(model.s?.phase != "processing")
                Spacer()
                Button("Quit…", action: quit)
            }
        }.padding(14).frame(width: 330)
    }
}

// MARK: app delegate

@MainActor final class AppDelegate: NSObject, NSApplicationDelegate, NSPopoverDelegate, UNUserNotificationCenterDelegate {
    let model = Model()
    lazy var backend = Backend(model: model)
    var item: NSStatusItem!
    let popover = NSPopover()
    var asking = false
    var stoppingForQuit = false
    var quitFromSpine = false

    func applicationDidFinishLaunching(_ n: Notification) {
        NSApp.setActivationPolicy(dockMode ? .regular : .accessory)
        let menu = NSMenu(); let appItem = NSMenuItem(); menu.addItem(appItem)
        let sub = NSMenu(); sub.addItem(withTitle: "Quit QuitSpine", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        appItem.submenu = sub; NSApp.mainMenu = menu

        item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        item.button?.image = NSImage(systemSymbolName: "doc.text.magnifyingglass", accessibilityDescription: "Paper-EaTER-PANnel")
        item.button?.imagePosition = .imageLeading
        item.button?.action = #selector(togglePopover); item.button?.target = self
        popover.contentViewController = NSHostingController(rootView: SpineView(model: model,
            open: { [weak self] in self?.openDashboard() }, cancelCall: { [weak self] in self?.cancelCall() },
            quit: { [weak self] in self?.quitFromSpine = true; NSApp.terminate(nil) }))
        popover.behavior = .transient; popover.delegate = self

        let c = UNUserNotificationCenter.current(); c.delegate = self
        let open = UNNotificationAction(identifier: "OPEN", title: "Open dashboard", options: [.foreground])
        let stop = UNNotificationAction(identifier: "STOP", title: "Stop & quit…", options: [.foreground])
        c.setNotificationCategories([UNNotificationCategory(identifier: "TAB", actions: [open, stop], intentIdentifiers: [])])
        c.requestAuthorization(options: [.alert, .sound]) { ok, err in log("notify-auth", ["granted": ok, "error": err?.localizedDescription ?? ""]) }

        backend.onTabClosed = { [weak self] s in self?.tabClosed(s) }
        backend.onExit = { [weak self] in self?.backendExited() }
        do { try backend.start() } catch { log("backend-start-failed", ["error": "\(error)"]); NSApp.terminate(nil) }
        Timer.scheduledTimer(withTimeInterval: 1, repeats: true) { [weak self] _ in Task { @MainActor in self?.refreshIcon() } }
        if !noBrowser { openDashboard() }
        log("launch", ["dock": dockMode])
    }

    func refreshIcon() {
        guard let s = model.s else { return }
        let t = s.phase == "processing" ? " \(s.done)/\(s.planned)" : (s.phase == "waiting" ? " \(s.reviewsWaiting)" : "")
        item.button?.title = t + (s.longCall ? " ⏱" : "")
        if dockMode { NSApp.dockTile.badgeLabel = s.phase == "processing" ? "\(s.done)/\(s.planned)" : nil }
    }

    @objc func togglePopover() {
        if popover.isShown { popover.performClose(nil) }
        else if let b = item.button { popover.show(relativeTo: b.bounds, of: b, preferredEdge: .minY); NSApp.activate(ignoringOtherApps: true) }
    }
    func popoverShouldDetach(_ p: NSPopover) -> Bool { log("popover-detach"); return true }
    // Dock mode: clicking the Dock icon opens the spine panel.
    func applicationShouldHandleReopen(_ s: NSApplication, hasVisibleWindows: Bool) -> Bool {
        if !popover.isShown { togglePopover() }
        return false
    }

    func openDashboard() {
        let p = Process(); p.executableURL = URL(fileURLWithPath: "/usr/bin/open")
        p.arguments = ["-a", "Google Chrome", backend.dashboardURL.absoluteString]; try? p.run()
    }

    func cancelCall() {
        let a = NSAlert(); a.messageText = "Cancel the current call?"
        a.informativeText = "It is recorded as cancelled, not failed. No replacement call is sent."
        a.addButton(withTitle: "Cancel call"); a.addButton(withTitle: "Keep running")
        NSApp.activate(ignoringOtherApps: true)
        if a.runModal() == .alertFirstButtonReturn { Task { _ = await backend.request("/api/cancel-call") } }
    }

    // A closed dashboard tab during work becomes a notification with actions.
    func tabClosed(_ s: Snap) {
        Task {
            let center = UNUserNotificationCenter.current()
            let st = await center.notificationSettings()
            guard st.authorizationStatus == .authorized || st.authorizationStatus == .provisional else {
                log("notify-fallback", ["status": st.authorizationStatus.rawValue]) // open the spine panel itself
                if !popover.isShown { togglePopover() }
                return
            }
            let c = UNMutableNotificationContent()
            c.title = "Processing continues in the background"
            c.body = "\(s.done) of \(s.planned) calls done · \(s.reviewsWaiting) review items waiting. The menu bar icon shows progress."
            c.categoryIdentifier = "TAB"
            do { try await center.add(UNNotificationRequest(identifier: UUID().uuidString, content: c, trigger: nil)); log("notify-post") }
            catch { log("notify-post", ["error": error.localizedDescription]) }
        }
    }
    nonisolated func userNotificationCenter(_ c: UNUserNotificationCenter, willPresent n: UNNotification) async -> UNNotificationPresentationOptions { [.banner, .list] }
    nonisolated func userNotificationCenter(_ c: UNUserNotificationCenter, didReceive r: UNNotificationResponse) async {
        let id = r.actionIdentifier
        await MainActor.run {
            log("notify-action", ["action": id])
            if id == "STOP" { NSApp.terminate(nil) } else { openDashboard() }
        }
    }

    // MARK: quit

    func quitReason() -> String {
        guard let ev = NSAppleEventManager.shared().currentAppleEvent else { return "no-apple-event" }
        guard let d = ev.attributeDescriptor(forKeyword: AEKeyword(kAEQuitReason)) else { return "no-reason" }
        let v = d.enumCodeValue
        let s = String(bytes: [24, 16, 8, 0].map { UInt8((v >> $0) & 0xff) }, encoding: .ascii) ?? "\(v)"
        return s
    }

    func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
        let reason = quitReason()
        log("quit-event", ["reason": reason, "active": model.active, "fromSpine": quitFromSpine])
        if stoppingForQuit || !model.active || backend.proc?.isRunning != true { backend.proc?.terminate(); return .terminateNow }
        if ["logo", "rlgo", "rrst", "rsdn", "rest", "shut"].contains(reason) {
            // Prototype of D2 (a): logout/restart/shutdown never waits for an answer.
            Task { _ = await backend.request("/api/quit", ["choice": "stop", "source": "logout"]); stoppingForQuit = true }
            DispatchQueue.main.asyncAfter(deadline: .now() + 5) { NSApp.reply(toApplicationShouldTerminate: true) }
            return .terminateLater
        }
        if asking { return .terminateCancel }
        asking = true
        let source = quitFromSpine ? "the menu bar panel" : (reason == "no-apple-event" ? "⌘Q" : "the Dock or another app")
        quitFromSpine = false
        Task { let c = await ask(source: source); asking = false; apply(c) }
        return .terminateLater
    }

    func ask(source: String) async -> Choice {
        if (model.s?.tabs ?? 0) > 0 {
            NSRunningApplication.runningApplications(withBundleIdentifier: "com.google.Chrome").first?.activate()
            if let r = await backend.request("/api/ask", ["source": source], timeout: 130),
               let c = Choice(rawValue: r["choice"] as? String ?? "") { log("answer", ["via": "tab", "choice": c.rawValue]); return c }
        }
        let s = model.s
        let a = NSAlert(); a.messageText = "Processing is still running"
        a.informativeText = "\(s?.done ?? 0) of \(s?.planned ?? 0) calls done, \(s?.reviewsWaiting ?? 0) review items waiting. Choose what happens to processing."
        for t in ["Stop and quit", "Keep running in background", "Don't quit"] { a.addButton(withTitle: t) }
        a.buttons[0].keyEquivalent = "" // no preselected choice
        NSApp.activate(ignoringOtherApps: true)
        let r = a.runModal()
        let c: Choice = r == .alertFirstButtonReturn ? .stop : (r == .alertSecondButtonReturn ? .background : .cancel)
        log("answer", ["via": "native", "choice": c.rawValue]); return c
    }

    func apply(_ c: Choice) {
        switch c {
        case .stop:
            stoppingForQuit = true
            Task { _ = await backend.request("/api/quit", ["choice": "stop", "source": "launcher"]) }
            // Reply when the backend exits (backendExited); fall back after 15 s.
            DispatchQueue.main.asyncAfter(deadline: .now() + 15) { NSApp.reply(toApplicationShouldTerminate: true) }
        case .background:
            Task { _ = await backend.request("/api/quit", ["choice": "background", "source": "launcher"]) }
            if dockMode { NSApp.setActivationPolicy(.accessory) } // leave the Dock, keep the menu bar spine
            NSApp.reply(toApplicationShouldTerminate: false)
        case .cancel:
            NSApp.reply(toApplicationShouldTerminate: false)
        }
    }

    func backendExited() {
        if stoppingForQuit { NSApp.reply(toApplicationShouldTerminate: true); NSApp.terminate(nil) }
    }
}

let app = NSApplication.shared
let delegate = AppDelegate()
app.delegate = delegate
app.run()
