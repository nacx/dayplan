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

package dev.nacx.dayplan;

import java.util.List;
import java.util.concurrent.CopyOnWriteArrayList;

/**
 * Every line the app writes through android.util.Log in a JVM test, as "tag: message" (the test
 * source set's recording android.util.Log puts them here). For checks on what is logged (the
 * android-alarms AC-16 rule: task IDs and instants, never titles).
 */
public final class LogLines {
    /** The recorded lines, in order. */
    public static final List<String> lines = new CopyOnWriteArrayList<>();

    private LogLines() {}

    /** Records one line. */
    public static void record(String tag, String msg, Throwable tr) {
        lines.add(tag + ": " + msg + (tr == null ? "" : " " + tr));
    }

    /** Forgets every line. */
    public static void clear() {
        lines.clear();
    }
}
