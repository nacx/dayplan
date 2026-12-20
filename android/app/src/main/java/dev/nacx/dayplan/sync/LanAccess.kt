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

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build

/** The Android version that gates local network traffic behind a runtime permission. */
const val LAN_PERMISSION_SDK = 37

/** Whether [sdk] needs the local network permission and it isn't [granted]. */
fun needsLanRequest(sdk: Int, granted: Boolean): Boolean = sdk >= LAN_PERMISSION_SDK && !granted

/** Whether the app may reach the local network (always below Android 17). */
fun hasLanAccess(context: Context): Boolean =
    Build.VERSION.SDK_INT < LAN_PERMISSION_SDK ||
        context.checkSelfPermission(Manifest.permission.ACCESS_LOCAL_NETWORK) == PackageManager.PERMISSION_GRANTED
