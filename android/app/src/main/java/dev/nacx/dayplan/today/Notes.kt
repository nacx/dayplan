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
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.LinkInteractionListener
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withLink
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.em
import org.commonmark.ext.autolink.AutolinkExtension
import org.commonmark.ext.task.list.items.TaskListItemMarker
import org.commonmark.ext.task.list.items.TaskListItemsExtension
import org.commonmark.node.BlockQuote
import org.commonmark.node.BulletList
import org.commonmark.node.Code
import org.commonmark.node.Emphasis
import org.commonmark.node.FencedCodeBlock
import org.commonmark.node.HardLineBreak
import org.commonmark.node.Heading
import org.commonmark.node.HtmlBlock
import org.commonmark.node.HtmlInline
import org.commonmark.node.Image
import org.commonmark.node.IndentedCodeBlock
import org.commonmark.node.Link
import org.commonmark.node.LinkReferenceDefinition
import org.commonmark.node.ListItem
import org.commonmark.node.Node
import org.commonmark.node.OrderedList
import org.commonmark.node.Paragraph
import org.commonmark.node.SoftLineBreak
import org.commonmark.node.StrongEmphasis
import org.commonmark.node.Text
import org.commonmark.node.ThematicBreak
import org.commonmark.parser.IncludeSourceSpans
import org.commonmark.parser.Parser

// The notes' Markdown on the phone (ADR 0045): CommonMark with GFM task lists and autolinks, as the
// Mac's markdown-it (html off: raw HTML shows as text). Rendering is presentation only; a checkbox
// tap is Go's ToggleTaskLine on the box's source line, never a Kotlin copy of the rule.

/** The most notes the core keeps (domain.MaxNotesLen), in code points. */
const val MAX_NOTES = 100_000

/** The colours rendered notes use. */
data class NotesColors(val text: Color, val muted: Color, val link: Color, val codeBackground: Color)

/** A rendered task-list checkbox: its 0-based source [line], its state, and where it starts in the text. */
data class NoteCheckbox(val line: Int, val checked: Boolean, val offset: Int)

/** Notes rendered for display: the text (links annotated) and its task-list checkboxes. */
data class RenderedNotes(val text: AnnotatedString, val checkboxes: List<NoteCheckbox>)

/**
 * One line-level block of rendered notes, as the page lays it out: its [text], indented [indent]
 * list levels, after a list [marker] ("•", "1.") or a [task] checkbox, quieter inside a quote.
 */
data class NoteBlock(
    val text: AnnotatedString,
    val indent: Int = 0,
    val marker: String? = null,
    val task: NoteCheckbox? = null,
    val quote: Boolean = false,
)

/**
 * [md] rendered as Compose text: [noteBlocks] joined by line breaks, each checkbox drawn as a box
 * character (its offset recorded). Only [allowedLink] links are annotated, so only they open.
 */
fun renderNotes(md: String, colors: NotesColors, onLink: ((String) -> Unit)? = null): RenderedNotes {
    val boxes = mutableListOf<NoteCheckbox>()
    val text = buildAnnotatedString {
        noteBlocks(md, colors, onLink).forEachIndexed { i, b ->
            if (i > 0) append('\n')
            append("  ".repeat(b.indent))
            when {
                b.task != null -> {
                    boxes += NoteCheckbox(b.task.line, b.task.checked, length)
                    append(if (b.task.checked) "☑ " else "☐ ")
                }
                b.marker != null -> append("${b.marker} ")
            }
            append(b.text)
        }
    }
    return RenderedNotes(text, boxes)
}

/** The line-level blocks of [md] (see [NoteBlock]), in document order. */
fun noteBlocks(md: String, colors: NotesColors, onLink: ((String) -> Unit)? = null): List<NoteBlock> {
    val out = mutableListOf<NoteBlock>()
    // A lone CR ends a line for the Mac and Go (CommonMark), not for this parser: as LF, the
    // source lines (each checkbox's) stay the same.
    Blocks(colors, out, onLink).block(parser.parse(md.replace(LONE_CR, "\n")), indent = 0, quote = false)
    return out
}

/** Whether a notes link opens outside the app: http, https and mailto only (spec; stricter than the Mac). */
fun allowedLink(url: String): Boolean {
    val scheme = url.substringBefore(':', "").lowercase()
    if (scheme.isEmpty() || scheme.length == url.length) return false
    return when (scheme) {
        "http", "https" -> url.length > scheme.length + 3 && url.regionMatches(scheme.length, "://", 0, 3)
        "mailto" -> url.length > scheme.length + 1
        else -> false
    }
}

/** A carriage return not followed by a line feed. */
private val LONE_CR = Regex("\r(?!\n)")

/** The parser, created on the first render so rows that never show notes never pay for it. */
private val parser: Parser by lazy {
    Parser.builder()
        .extensions(listOf(TaskListItemsExtension.create(), AutolinkExtension.create()))
        .includeSourceSpans(IncludeSourceSpans.BLOCKS)
        .build()
}

/** Walks the document's blocks into [out]. */
private class Blocks(private val colors: NotesColors, private val out: MutableList<NoteBlock>, private val onLink: ((String) -> Unit)?) {
    fun block(node: Node, indent: Int, quote: Boolean) {
        var c = node.firstChild
        while (c != null) {
            when (c) {
                is Paragraph -> emit(inlines(c), indent, quote)
                is Heading -> emit(inlines(c, heading(c.level)), indent, quote)
                is BulletList -> items(c, indent, quote) { "•" }
                is OrderedList -> {
                    val start = c.markerStartNumber ?: 1
                    val delimiter = c.markerDelimiter ?: "."
                    items(c, indent, quote) { i -> "${start + i}$delimiter" }
                }
                is BlockQuote -> block(c, indent, quote = true)
                is FencedCodeBlock -> code(c.literal, indent, quote)
                is IndentedCodeBlock -> code(c.literal, indent, quote)
                is HtmlBlock -> emit(AnnotatedString(c.literal.trimEnd('\n')), indent, quote)
                is ThematicBreak -> emit(AnnotatedString("———"), indent, quote)
                is LinkReferenceDefinition -> Unit
                else -> block(c, indent, quote)
            }
            c = c.next
        }
    }

    /** The items of [list]: the first block of each after its [marker] (or its checkbox), the rest under it. */
    private fun items(list: Node, indent: Int, quote: Boolean, marker: (Int) -> String) {
        var item = list.firstChild
        var i = 0
        while (item != null) {
            if (item is ListItem) item(item, indent, quote, marker(i))
            item = item.next
            i++
        }
    }

    private fun item(item: ListItem, indent: Int, quote: Boolean, marker: String) {
        val box = item.firstChild as? TaskListItemMarker
        val line = item.sourceSpans.firstOrNull()?.lineIndex ?: -1
        val first = out.size
        block(item, indent + 1, quote)
        // The item's own line goes on its first block: its marker, or its checkbox.
        val lead = out.getOrNull(first)
        val head = if (box != null) {
            NoteBlock(lead?.text ?: AnnotatedString(""), indent, task = NoteCheckbox(line, box.isChecked, 0), quote = quote)
        } else {
            NoteBlock(lead?.text ?: AnnotatedString(""), indent, marker = marker, quote = quote)
        }
        if (lead != null && lead.indent == indent + 1 && lead.marker == null && lead.task == null) out[first] = head else out.add(first, head)
    }

    private fun code(literal: String, indent: Int, quote: Boolean) {
        for (l in literal.trimEnd('\n').split('\n')) {
            emit(AnnotatedString(l, SpanStyle(fontFamily = FontFamily.Monospace, background = colors.codeBackground)), indent, quote)
        }
    }

    private fun emit(text: AnnotatedString, indent: Int, quote: Boolean) {
        out += NoteBlock(if (quote) AnnotatedString.Builder(text).apply { addStyle(SpanStyle(color = colors.muted), 0, text.length) }.toAnnotatedString() else text, indent, quote = quote)
    }

    /** A heading's style: bold, bigger for higher levels. */
    private fun heading(level: Int) = SpanStyle(fontWeight = FontWeight.Bold, fontSize = if (level <= 1) 1.25.em else if (level == 2) 1.15.em else 1.05.em)

    /** [node]'s inline content, styled with [style] over all of it. */
    private fun inlines(node: Node, style: SpanStyle? = null): AnnotatedString = buildAnnotatedString {
        if (style != null) withStyle(style) { children(node) } else children(node)
    }

    private fun AnnotatedString.Builder.children(node: Node) {
        var c = node.firstChild
        while (c != null) {
            inline(c)
            c = c.next
        }
    }

    private fun AnnotatedString.Builder.inline(n: Node) {
        when (n) {
            is Text -> append(n.literal)
            is SoftLineBreak -> append(' ')
            is HardLineBreak -> append('\n')
            is Code -> withStyle(SpanStyle(fontFamily = FontFamily.Monospace, background = colors.codeBackground)) { append(n.literal) }
            is Emphasis -> withStyle(SpanStyle(fontStyle = FontStyle.Italic)) { children(n) }
            is StrongEmphasis -> withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { children(n) }
            is Link -> if (allowedLink(n.destination)) {
                val url = n.destination
                val listener = onLink?.let { open -> LinkInteractionListener { open(url) } }
                withLink(LinkAnnotation.Url(url, TextLinkStyles(SpanStyle(color = colors.link, textDecoration = TextDecoration.Underline)), listener)) { children(n) }
            } else {
                children(n)
            }
            is Image -> children(n) // its alt text: notes show no images
            is HtmlInline -> append(n.literal)
            is TaskListItemMarker -> Unit
            else -> children(n)
        }
    }
}

/**
 * Opens a notes link outside the app (design: an explicit browsable VIEW intent): only an
 * [allowedLink], as a CATEGORY_BROWSABLE ACTION_VIEW in a new task, so it reaches only apps that
 * accept links from a browser; nothing happens when no app takes it (a mailto with no mail app).
 */
fun openNotesLink(context: android.content.Context, url: String) {
    if (!allowedLink(url)) return
    val intent = android.content.Intent(android.content.Intent.ACTION_VIEW, android.net.Uri.parse(url))
        .addCategory(android.content.Intent.CATEGORY_BROWSABLE)
        .addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK)
    try {
        context.startActivity(intent)
    } catch (_: android.content.ActivityNotFoundException) {
        // No app takes it: the tap does nothing.
    }
}
