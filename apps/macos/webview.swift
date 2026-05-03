import Cocoa
import WebKit
import Foundation

let API_PORT = 8766

let bundleMacOS = Bundle.main.executableURL!.deletingLastPathComponent()
let serverBin = bundleMacOS.appendingPathComponent("aicilhub-server")

var serverProcess: Process?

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
            if let url = URL(string: "http://localhost:\(port)/api/version"),
               let _ = try? Data(contentsOf: url) {
                DispatchQueue.main.async { completion() }
                return
            }
            Thread.sleep(forTimeInterval: 0.5)
        }
        DispatchQueue.main.async { completion() }
    }
}

// WKWebView subclass that accepts first mouse click without requiring window focus first.
class ClickableWebView: WKWebView {
    override func acceptsFirstMouse(for event: NSEvent?) -> Bool { return true }
}

class WindowDelegate: NSObject, NSWindowDelegate {
    func windowWillClose(_ notification: Notification) {
        serverProcess?.terminate()
        NSApplication.shared.terminate(nil)
    }
}

class AppDelegate: NSObject, NSApplicationDelegate {
    var window: NSWindow!
    var webView: ClickableWebView!
    var winDelegate = WindowDelegate()

    func applicationDidFinishLaunching(_ notification: Notification) {
        killPort(API_PORT)

        if FileManager.default.fileExists(atPath: serverBin.path) {
            serverProcess = startProcess(serverBin, env: ["AICILHUB_PORT": "\(API_PORT)"])
        }

        let config = WKWebViewConfiguration()
        config.preferences.setValue(true, forKey: "developerExtrasEnabled")
        // Allow clicking links and form elements without issues
        config.preferences.setValue(true, forKey: "allowsInlinePredictions")

        webView = ClickableWebView(frame: .zero, configuration: config)
        webView.allowsMagnification = false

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
        // Give the webview first responder status so it receives mouse + keyboard events
        window.makeFirstResponder(webView)
        window.delegate = winDelegate

        // Load the UI HTML directly from disk as a file:// URL.
        // This avoids WKWebView's same-origin restrictions that block fetch()
        // from one localhost port to another.
        let bundleRoot = bundleMacOS.deletingLastPathComponent()
        let htmlFile = bundleRoot.appendingPathComponent("Resources/web-static/index.html")
        waitForPort(API_PORT) {
            self.webView.loadFileURL(htmlFile, allowingReadAccessTo: htmlFile.deletingLastPathComponent())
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
