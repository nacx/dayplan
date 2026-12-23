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

import java.io.File
import java.time.LocalDate
import org.junit.Assert.assertEquals
import org.junit.Test

// The shared drop fixtures (test/fixtures/drops.json, ADR 0043): the Mac's order.test.ts reads the
// same keyboardDrop and dragDrop cases, so the phone's ports read rows as the Mac does.
class DropsTest {
    private val today = LocalDate.of(2026, 12, 2)

    @Suppress("UNCHECKED_CAST")
    private val fixtures: Map<String, Any?> by lazy {
        // Gradle runs unit tests from the module directory (android/app).
        val file = generateSequence(File("").absoluteFile) { it.parentFile }
            .map { File(it, "test/fixtures/drops.json") }
            .first { it.isFile }
        MiniJson(file.readText()).value() as Map<String, Any?>
    }

    @Suppress("UNCHECKED_CAST")
    private fun cases(section: String) = fixtures.getValue(section) as List<Map<String, Any?>>

    @Suppress("UNCHECKED_CAST")
    private fun rows(c: Map<String, Any?>) = (c.getValue("rows") as List<Map<String, Any?>>).map { r ->
        val parent = r["parent"] as String?
        DropRow(
            id = r.getValue("id") as String,
            depth = if (parent == null) 0 else 1,
            parentId = parent,
            day = today.plusDays(((r["day"] as Double?) ?: 0.0).toLong()),
            done = r["done"] == true,
            pinned = r["pinned"] == true,
        )
    }

    @Suppress("UNCHECKED_CAST")
    private fun drop(m: Any?) = (m as Map<String, Any?>?)?.let { Drop(it["above"] as String?, it["below"] as String?, it["parent"] as String?) }

    @Test
    fun keyboardDropReadsTheMacsCases() {
        for (c in cases("keyboardDrop")) {
            val got = keyboardDrop(rows(c), c.getValue("move") as String, up = c["up"] == true, viewDay = today)
            assertEquals(c["name"] as String, drop(c["want"]), got)
        }
    }

    @Suppress("UNCHECKED_CAST")
    @Test
    fun dragDropReadsTheMacsCases() {
        for (c in cases("dragDrop")) {
            val visible = rows(c)
            val id = c.getValue("move") as String
            val task = visible.firstOrNull { it.id == id }
            val edge = Edge.valueOf((c.getValue("edge") as String).uppercase())
            val got = dragDrop(visible, id, c.getValue("row") as String, edge) { p -> task != null && mayNest(task, visible.firstOrNull { it.id == p }) }
            val want = (c["want"] as Map<String, Any?>?)?.let { w ->
                val line = w.getValue("line") as Map<String, Any?>
                drop(w["drop"])!! to DropLine(line.getValue("id") as String, LineEdge.valueOf((line.getValue("edge") as String).uppercase()))
            }
            assertEquals(c["name"] as String, want, got)
        }
    }
}

/** A minimal JSON reader for test fixtures: objects → Map, arrays → List, numbers → Double (DropsTest, DetailsAcceptanceTest). */
internal class MiniJson(private val s: String) {
    private var i = 0

    fun value(): Any? {
        skip()
        return when (s[i]) {
            '{' -> obj()
            '[' -> arr()
            '"' -> str()
            't' -> lit("true", true)
            'f' -> lit("false", false)
            'n' -> lit("null", null)
            else -> num()
        }
    }

    private fun skip() { while (i < s.length && s[i].isWhitespace()) i++ }

    private fun lit(word: String, v: Any?): Any? { check(s.startsWith(word, i)); i += word.length; return v }

    private fun num(): Double {
        val start = i
        while (i < s.length && (s[i].isDigit() || s[i] in "+-.eE")) i++
        return s.substring(start, i).toDouble()
    }

    private fun str(): String {
        val b = StringBuilder()
        i++ // "
        while (s[i] != '"') {
            if (s[i] == '\\') {
                i++
                when (s[i]) {
                    'n' -> b.append('\n')
                    'r' -> b.append('\r')
                    't' -> b.append('\t')
                    'b' -> b.append('\b')
                    'f' -> b.append('\u000C')
                    'u' -> { b.append(s.substring(i + 1, i + 5).toInt(16).toChar()); i += 4 }
                    else -> b.append(s[i])
                }
            } else {
                b.append(s[i])
            }
            i++
        }
        i++
        return b.toString()
    }

    private fun obj(): Map<String, Any?> {
        val m = LinkedHashMap<String, Any?>()
        i++
        skip()
        if (s[i] == '}') { i++; return m }
        while (true) {
            skip()
            val k = str()
            skip(); check(s[i] == ':'); i++
            m[k] = value()
            skip()
            if (s[i] == ',') { i++; continue }
            check(s[i] == '}'); i++
            return m
        }
    }

    private fun arr(): List<Any?> {
        val l = ArrayList<Any?>()
        i++
        skip()
        if (s[i] == ']') { i++; return l }
        while (true) {
            l += value()
            skip()
            if (s[i] == ',') { i++; continue }
            check(s[i] == ']'); i++
            return l
        }
    }
}
