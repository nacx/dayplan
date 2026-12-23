// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Drives the screenshot copy of the Mac app through the accessibility tree of its webview. The
// WKWebView exposes the DOM: controls carry their aria-label as the AX description, or their text
// as the AX title or value. Built and run by mac.sh:
//
//   ax <pid> dump                 the labelled elements, indented
//   ax <pid> press <label>        AXPress the first control whose label starts with <label>
//   ax <pid> focus <label>        focus it
//   ax <pid> set <label> <value>  focus a text field and set its value
//   ax <pid> window               the window's CGWindowID
//   ax <pid> frame <x> <y> <w> <h> move and resize the window (points)
//   ax <pid> move <x> <y>         move the window, keeping its size
//   ax <pid> key <keycode> [shift|alt|cmd ...]  post a key press to the process only
//   ax <pid> type <text>          post the text's characters to the process only
//   ax <pid> unhover              tell the app the pointer is over the title bar, so no row keeps
//                                 a hover state from wherever the real pointer happens to be
//   ax 0 retina                   top-left (AX coordinates) of a 2x display, to capture at Retina
//                                 resolution; nothing when there is none
import AppKit
import ApplicationServices
import CoreGraphics
import Foundation

func fail(_ msg: String) -> Never {
    FileHandle.standardError.write((msg + "\n").data(using: .utf8)!)
    exit(1)
}

let args = CommandLine.arguments
guard args.count >= 3, let pid = Int32(args[1]) else {
    fail("usage: ax <pid> dump|press|focus|set|window|frame ...")
}
if args[2] == "retina" {
    let primary = NSScreen.screens.first?.frame.height ?? 0
    if let s = NSScreen.screens.first(where: { $0.backingScaleFactor >= 2 }) {
        print(Int(s.frame.minX) + 40, Int(primary - s.frame.maxY) + 60)
    }
    exit(0)
}
let app = AXUIElementCreateApplication(pid)
// Ask WebKit for its tree without needing VoiceOver.
AXUIElementSetAttributeValue(app, "AXManualAccessibility" as CFString, kCFBooleanTrue)
AXUIElementSetAttributeValue(app, "AXEnhancedUserInterface" as CFString, kCFBooleanTrue)

func attr(_ el: AXUIElement, _ name: String) -> AnyObject? {
    var v: AnyObject?
    return AXUIElementCopyAttributeValue(el, name as CFString, &v) == .success ? v : nil
}

func str(_ el: AXUIElement, _ name: String) -> String {
    guard let v = attr(el, name) else { return "" }
    if let s = v as? String { return s }
    if CFGetTypeID(v) == AXUIElementGetTypeID() || CFGetTypeID(v) == AXValueGetTypeID() { return "" }
    return "\(v)"
}

func label(_ el: AXUIElement) -> String {
    ["AXDescription", "AXTitle", "AXValue"].map { str(el, $0) }.filter { !$0.isEmpty }.joined(separator: " | ")
}

func children(_ el: AXUIElement) -> [AXUIElement] {
    (attr(el, "AXChildren") as? [AXUIElement]) ?? []
}

func window() -> AXUIElement {
    for _ in 0..<50 {
        if let ws = attr(app, "AXWindows") as? [AXUIElement], let w = ws.first { return w }
        usleep(100_000)
    }
    fail("no window")
}

func find(_ want: String) -> AXUIElement? {
    // The tree fills in shortly after the first request: retry a few times.
    for _ in 0..<30 {
        var stack: [(AXUIElement, Int)] = [(window(), 0)]
        while !stack.isEmpty {
            let (el, depth) = stack.removeFirst()
            let role = str(el, "AXRole")
            if role != "AXStaticText", label(el).hasPrefix(want) { return el }
            if depth < 30 { stack += children(el).map { ($0, depth + 1) } }
        }
        usleep(100_000)
    }
    return nil
}

switch args[2] {
case "dump":
    func walk(_ el: AXUIElement, _ depth: Int) {
        let l = label(el)
        if !l.isEmpty { print(String(repeating: "  ", count: depth) + str(el, "AXRole") + ": " + l) }
        if depth < 30 { children(el).forEach { walk($0, depth + 1) } }
    }
    usleep(300_000)
    walk(window(), 0)
case "press", "focus", "set":
    guard args.count >= 4, let el = find(args[3]) else { fail("no control labelled \"\(args.count >= 4 ? args[3] : "")\"") }
    if args[2] == "press" {
        let r = AXUIElementPerformAction(el, kAXPressAction as CFString)
        if r != .success { fail("press \(args[3]): \(r.rawValue)") }
    } else {
        AXUIElementSetAttributeValue(el, kAXFocusedAttribute as CFString, kCFBooleanTrue)
        if args[2] == "set", args.count >= 5 {
            AXUIElementSetAttributeValue(el, kAXValueAttribute as CFString, args[4] as CFString)
        }
    }
case "window":
    let ws = CGWindowListCopyWindowInfo([.optionAll], kCGNullWindowID) as? [[String: Any]] ?? []
    let mine = ws.filter {
        ($0[kCGWindowOwnerPID as String] as? Int32) == pid && ($0[kCGWindowLayer as String] as? Int) == 0
    }
    let best = mine.max { a, b in
        let area = { (w: [String: Any]) -> Double in
            let r = w[kCGWindowBounds as String] as? [String: Double] ?? [:]
            return (r["Width"] ?? 0) * (r["Height"] ?? 0)
        }
        return area(a) < area(b)
    }
    guard let id = best?[kCGWindowNumber as String] as? Int else { fail("no window for pid \(pid)") }
    print(id)
case "frame":
    guard args.count == 7, let x = Double(args[3]), let y = Double(args[4]), let w = Double(args[5]),
          let h = Double(args[6]) else { fail("frame <x> <y> <w> <h>") }
    let win = window()
    var p = CGPoint(x: x, y: y)
    var s = CGSize(width: w, height: h)
    AXUIElementSetAttributeValue(win, kAXPositionAttribute as CFString, AXValueCreate(.cgPoint, &p)!)
    AXUIElementSetAttributeValue(win, kAXSizeAttribute as CFString, AXValueCreate(.cgSize, &s)!)
case "key", "type":
    // Posted to the process, never to whatever app has focus.
    let src = CGEventSource(stateID: .hidSystemState)
    func post(_ code: CGKeyCode, _ flags: CGEventFlags, _ text: String?) {
        for down in [true, false] {
            guard let e = CGEvent(keyboardEventSource: src, virtualKey: code, keyDown: down) else { continue }
            e.flags = flags
            if let t = text {
                let u = Array(t.utf16)
                e.keyboardSetUnicodeString(stringLength: u.count, unicodeString: u)
            }
            e.postToPid(pid)
            usleep(20_000)
        }
    }
    if args[2] == "key" {
        guard args.count >= 4, let code = CGKeyCode(args[3]) else { fail("key <keycode> [mods]") }
        var flags: CGEventFlags = []
        for m in args.dropFirst(4) {
            switch m {
            case "shift": flags.insert(.maskShift)
            case "alt": flags.insert(.maskAlternate)
            case "cmd": flags.insert(.maskCommand)
            default: fail("unknown modifier \(m)")
            }
        }
        post(code, flags, nil)
    } else {
        guard args.count >= 4 else { fail("type <text>") }
        // US layout key codes, so the page sees the right KeyboardEvent.code as well as .key.
        let codes: [Character: CGKeyCode] = [
            "a": 0, "s": 1, "d": 2, "f": 3, "h": 4, "g": 5, "z": 6, "x": 7, "c": 8, "v": 9, "b": 11,
            "q": 12, "w": 13, "e": 14, "r": 15, "y": 16, "t": 17, "1": 18, "2": 19, "3": 20, "4": 21,
            "6": 22, "5": 23, "9": 25, "7": 26, "8": 28, "0": 29, "o": 31, "u": 32, "i": 34, "p": 35,
            "l": 37, "j": 38, "k": 40, "n": 45, "m": 46, "/": 44, " ": 49, "-": 27, ".": 47, ",": 43,
        ]
        for ch in args[3] {
            let lower = Character(ch.lowercased())
            var shift = ch.isUppercase
            var code = codes[lower]
            if ch == "?" { code = 44; shift = true }
            post(code ?? 0, shift ? .maskShift : [], String(ch))
        }
    }
case "unhover":
    var v: AnyObject?
    var p = CGPoint.zero
    if AXUIElementCopyAttributeValue(window(), kAXPositionAttribute as CFString, &v) == .success,
       let pos = v, CFGetTypeID(pos) == AXValueGetTypeID() {
        AXValueGetValue(pos as! AXValue, .cgPoint, &p)
    }
    let at = CGPoint(x: p.x + 200, y: p.y + 14)
    for type in [CGEventType.mouseMoved, .mouseMoved] {
        CGEvent(mouseEventSource: nil, mouseType: type, mouseCursorPosition: at, mouseButton: .left)?.postToPid(pid)
        usleep(50_000)
    }
case "move":
    guard args.count == 5, let x = Double(args[3]), let y = Double(args[4]) else { fail("move <x> <y>") }
    var p = CGPoint(x: x, y: y)
    AXUIElementSetAttributeValue(window(), kAXPositionAttribute as CFString, AXValueCreate(.cgPoint, &p)!)
default:
    fail("unknown command \(args[2])")
}
