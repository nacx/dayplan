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
package dev.nacx.dayplan.sync

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.error
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.nacx.dayplan.R

/** The paste field's test tags. */
object PasteTags {
    const val FIELD = "sync-link-field"
    const val PAIR = "sync-pair"
    const val ADDRESSES = "sync-link-addresses"
    const val ERROR = "sync-link-error"
    const val ALLOW = "sync-link-allow"
}

/**
 * The paste field: the pairing link (whitespace ignored by the core), the hub's addresses when the
 * link came from another app, the hint or the in-place error (with Allow when local network access
 * is off), and Cancel / Pair. Pair shows "Pairing…" in place while the core joins.
 */
@Composable
fun PasteLink(pairing: Pairing, onText: (String) -> Unit, onPair: () -> Unit, onCancel: () -> Unit, onAllow: () -> Unit) {
    val label = stringResource(R.string.sync_link_label)
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(label, fontSize = 13.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
        val border = if (pairing.error != null) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.outlineVariant
        BasicTextField(
            value = pairing.text,
            onValueChange = onText,
            textStyle = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 12.5.sp, lineHeight = 18.sp, color = MaterialTheme.colorScheme.onBackground),
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            minLines = 3,
            // The link holds the sync key and a one-time code: no autocorrect or suggestions.
            keyboardOptions = KeyboardOptions(
                capitalization = KeyboardCapitalization.None,
                autoCorrectEnabled = false,
                keyboardType = KeyboardType.Uri,
            ),
            enabled = !pairing.joining,
            modifier = Modifier.fillMaxWidth()
                .border(if (pairing.error != null) 1.5.dp else 1.dp, border, RoundedCornerShape(8.dp))
                .background(MaterialTheme.colorScheme.surface, RoundedCornerShape(8.dp))
                .padding(10.dp)
                .semantics {
                    contentDescription = label
                    pairing.error?.let { error(it) }
                }
                .testTag(PasteTags.FIELD),
            decorationBox = { inner ->
                if (pairing.text.isEmpty()) Text("dayplan://pair?…", fontFamily = FontFamily.Monospace, fontSize = 12.5.sp, color = MaterialTheme.colorScheme.outline)
                inner()
            },
        )
        if (pairing.fromLink && pairing.link != null) {
            Text(
                stringResource(R.string.sync_link_hub, pairing.link.addresses.joinToString(" · ")),
                fontFamily = FontFamily.Monospace,
                fontSize = 12.sp,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.testTag(PasteTags.ADDRESSES),
            )
        }
        when {
            pairing.error != null -> Column(modifier = Modifier.testTag(PasteTags.ERROR)) {
                ErrorText(pairing.error)
                if (pairing.errorOffersAllow) TextButton(stringResource(R.string.sync_allow), onAllow, Modifier.testTag(PasteTags.ALLOW))
            }
            pairing.fromLink -> Hint(stringResource(R.string.sync_link_from_app))
            else -> Hint(stringResource(R.string.sync_link_hint))
        }
        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.End)) {
            TonalButton(stringResource(R.string.sync_cancel), onCancel)
            PrimaryButton(
                stringResource(if (pairing.joining) R.string.sync_pairing else R.string.sync_pair),
                onPair,
                Modifier.defaultMinSize(minWidth = 88.dp).testTag(PasteTags.PAIR),
                enabled = pairing.text.isNotBlank() && !pairing.joining,
            )
        }
    }
}

@Composable
private fun Hint(text: String) =
    Text(text, fontSize = 13.sp, lineHeight = 18.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
