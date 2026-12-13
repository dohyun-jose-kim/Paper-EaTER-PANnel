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
    var forceAvailable: Bool
    var longCall: Bool
    var tabs: Int
    var spines: Int
    var background: Bool
}

enum Choice: String { case stop, background, cancel, force }

@MainActor final class Model: ObservableObject {
    @Published var s: Snap?
    @Published var connected = false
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
                            model.s = s
                            onState?(s)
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
    let open: () -> Void, cancelCall: () -> Void, quit: () -> Void, force: () -> Void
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
                ProgressView(value: Double(s.done), total: Double(max(s.planned, 1)))
                Text(
                    s.phase == "processing"
                        ? "Call \(s.done + 1) of \(s.planned) · \(s.current) · \(Int(s.callElapsedS))s"
                        : "\(s.done) of \(s.planned) calls done"
                )
                .font(.callout)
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
        item.button?.image = NSImage(
            systemSymbolName: "doc.text.magnifyingglass", accessibilityDescription: "Paper-EaTER-PANnel")
        item.button?.imagePosition = .imageLeading
        item.button?.action = #selector(togglePopover)
        item.button?.target = self
        popover.contentViewController = NSHostingController(
            rootView: SpineView(
                model: model,
                navigate: { [weak self] view in self?.openDashboard(view: view) },
                open: { [weak self] in self?.openDashboard() },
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
        let t =
            s.phase == "processing"
            ? " \(s.done)/\(s.planned)" : (s.phase == "waiting" ? " Waiting" : "")
        item.button?.title = t + (s.longCall ? " ⏱" : "")
        NSApp.dockTile.badgeLabel = s.phase == "processing" ? "\(s.done)/\(s.planned)" : nil
    }

    @objc func togglePopover() {
        if popover.isShown { popover.performClose(nil) } else { showPopover() }
    }
    func showPopover() {
        if popover.isShown {
            popover.contentViewController?.view.window?.makeKeyAndOrderFront(nil)
        } else if let b = item.button {
            popover.show(relativeTo: b.bounds, of: b, preferredEdge: .minY)
            NSApp.activate(ignoringOtherApps: true)
        }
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
            c.body =
                "\(s.done) of \(s.planned) calls done · \(s.reviewsWaiting) review items waiting. The menu bar icon shows progress."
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
    nonisolated func userNotificationCenter(_ c: UNUserNotificationCenter, willPresent n: UNNotification)
        async -> UNNotificationPresentationOptions
    { [.banner, .list] }
    nonisolated func userNotificationCenter(
        _ c: UNUserNotificationCenter, didReceive r: UNNotificationResponse
    ) async {
        let id = r.actionIdentifier
        await MainActor.run {
            log("notify-action", ["action": id])
            if id == "STOP" { NSApp.terminate(nil) } else { openDashboard() }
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
                alert.informativeText =
                    "\(s.done) of \(s.planned) calls done, \(s.reviewsWaiting) review items waiting."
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
