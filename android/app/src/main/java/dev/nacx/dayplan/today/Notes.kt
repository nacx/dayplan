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
package dev.nacx.dayplan.today

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.AnnotatedString

/** The most notes the core keeps (domain.MaxNotesLen), in code points. */
const val MAX_NOTES = 100_000

/** The colours rendered notes use. */
data class NotesColors(val text: Color, val muted: Color, val link: Color, val codeBackground: Color)

/** A rendered task-list checkbox: its 0-based source [line], its state, and where it starts in the text. */
data class NoteCheckbox(val line: Int, val checked: Boolean, val offset: Int)

/** Notes rendered for display: the text (links annotated) and its task-list checkboxes. */
data class RenderedNotes(val text: AnnotatedString, val checkboxes: List<NoteCheckbox>)

/**
 * [md] rendered as Compose text (ADR 0045): CommonMark with GFM task lists and autolinks; only
 * [allowedLink] links are clickable. Presentation only: a toggle goes through Go's ToggleTaskLine.
 */
fun renderNotes(md: String, colors: NotesColors): RenderedNotes = TODO()

/** Whether a notes link opens outside the app: http, https and mailto only (spec; stricter than the Mac). */
fun allowedLink(url: String): Boolean = TODO()
