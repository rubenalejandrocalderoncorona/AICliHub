import Cocoa
import WebKit
import Foundation

let API_PORT = 8766
let WEB_PORT = 3001  // avoid clash with other Next.js dev servers

let bundleMacOS = Bundle.main.executableURL!.deletingLastPathComponent()
let bundleRoot  = bundleMacOS.deletingLastPathComponent()  // Contents/

let serverBin = bundleMacOS.appendingPathComponent("aicilhub-server")
let webDir    = bundleRoot.appendingPathComponent("Resources/web")

// Use the bundled node if present, otherwise fall back to system node.
let bundledNode = bundleMacOS.appendingPathComponent("node")
let nodeBin: URL = {
    if FileManager.default.fileExists(atPath: bundledNode.path) {
        return bundledNode
    }
    // Find system node via common paths
    for p in ["/usr/local/bin/node", "/opt/homebrew/bin/node", "/usr/bin/node"] {
        if FileManager.default.fileExists(atPath: p) {
            return URL(fileURLWithPath: p)
        }
    }
    return bundledNode // fallback, may fail
}()

var serverProcess: Process?
var webProcess: Process?

func killPort(_ port: Int) {
    let task = Process()
    task.executableURL = URL(fileURLWithPath: "/bin/sh")
    task.arguments = ["-c", "lsof -ti tcp:\(port) | xargs kill -9 2>/dev/null; true"]
    try? task.run()
    task.waitUntilExit()
}

func startProcess(_ bin: URL, args: [String] = [], env: [String: String] = [:], cwd: URL? = nil) -> Process {
    let p = Process()
    p.executableURL = bin
    p.arguments = args
    var fullEnv = ProcessInfo.processInfo.environment
    for (k, v) in env { fullEnv[k] = v }
    p.environment = fullEnv
    if let cwd { p.currentDirectoryURL = cwd }
    try? p.run()
    return p
}

func waitForPort(_ port: Int, maxAttempts: Int = 60, completion: @escaping () -> Void) {
    DispatchQueue.global().async {
        for _ in 0..<maxAttempts {
            if let url = URL(string: "http://localhost:\(port)"),
               let _ = try? Data(contentsOf: url) {
                DispatchQueue.main.async { completion() }
                return
            }
            Thread.sleep(forTimeInterval: 0.5)
        }
        DispatchQueue.main.async { completion() }
    }
}

class WindowDelegate: NSObject, NSWindowDelegate {
    func windowWillClose(_ notification: Notification) {
        serverProcess?.terminate()
        webProcess?.terminate()
        NSApplication.shared.terminate(nil)
    }
}

class AppDelegate: NSObject, NSApplicationDelegate {
    var window: NSWindow!
    var webView: WKWebView!
    var winDelegate = WindowDelegate()

func applicationDidFinishLaunching(_ notification: Notification) {
        // Kill any stale server on our ports before starting fresh ones.
        killPort(API_PORT)
        killPort(WEB_PORT)

        if FileManager.default.fileExists(atPath: serverBin.path) {
            serverProcess = startProcess(serverBin, env: ["AICILHUB_PORT": "\(API_PORT)"])
        }

        // Run: node node_modules/next/dist/bin/next start -p WEB_PORT
        let nextBin = webDir.appendingPathComponent("node_modules/next/dist/bin/next")
        if FileManager.default.fileExists(atPath: nextBin.path) {
            webProcess = startProcess(
                nodeBin,
                args: [nextBin.path, "start", "-p", "\(WEB_PORT)", "-H", "127.0.0.1"],
                env: [
                    "NEXT_PUBLIC_API_URL": "http://localhost:\(API_PORT)",
                    "NODE_ENV": "production",
                ],
                cwd: webDir
            )
        }

        let config = WKWebViewConfiguration()
        config.preferences.setValue(true, forKey: "developerExtrasEnabled")
        webView = WKWebView(frame: .zero, configuration: config)

        window = NSWindow(
            contentRect: NSRect(x: 0, y: 0, width: 1440, height: 900),
            styleMask: [.titled, .closable, .miniaturizable, .resizable, .fullSizeContentView],
            backing: .buffered,
            defer: false
        )
        window.title = "AICliHub"
        window.contentView = webView
        window.center()
        window.makeKeyAndOrderFront(nil)
        window.delegate = winDelegate

        waitForPort(WEB_PORT) {
            let url = URL(string: "http://localhost:\(WEB_PORT)")!
            self.webView.load(URLRequest(url: url))
        }
    }

    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { true }
}

let app = NSApplication.shared
let delegate = AppDelegate()
app.delegate = delegate
app.setActivationPolicy(.regular)
app.activate(ignoringOtherApps: true)
app.run()
