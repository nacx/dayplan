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

//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// setWindowAppearance sets an NSWindow's appearance: 0 nil (follow macOS), 1 Aqua, 2 DarkAqua.
// Main thread only.
static void setWindowAppearance(void *win, int mode) {
	NSAppearance *appearance = nil;
	if (mode == 1) appearance = [NSAppearance appearanceNamed:NSAppearanceNameAqua];
	if (mode == 2) appearance = [NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
	[(NSWindow *)win setAppearance:appearance];
}
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

// setAppearance sets the native window's appearance (nil follows macOS): the backdrop, the title
// bar and the traffic lights repaint at once. Wails has no public setter, so it goes through the
// window's NSWindow, on the main thread (ADR 0027).
func setAppearance(w *application.WebviewWindow, a appearance) {
	application.InvokeSync(func() {
		if win := w.NativeWindow(); win != nil {
			C.setWindowAppearance(win, C.int(a))
		}
	})
}
