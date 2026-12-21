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

import org.junit.Assert.assertEquals
import org.junit.Assert.assertSame
import org.junit.Test

class EntryTextTest {
    @Test
    fun everyLineBreakTheCoreRefusesBecomesASpace() {
        // domain.LineBreaks: CR, LF, VT, FF, NEL, LINE and PARAGRAPH SEPARATOR.
        assertEquals("a b c d e f g h", singleLine("a\rb\nc\u000Bd\u000Ce\u0085f\u2028g\u2029h"))
        val plain = "waiting on Ana"
        assertSame(plain, singleLine(plain))
    }
}
