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

package android.util;

import dev.nacx.dayplan.LogLines;

/**
 * The JVM tests' android.util.Log: it records every line in {@link LogLines} and otherwise behaves
 * as the SDK stub does under unitTests.isReturnDefaultValues (returns 0, never throws). It shadows
 * the SDK's stub on the unit-test classpath, so the app's own Log calls are observable without a
 * logging seam (android-alarms AC-16).
 */
public final class Log {
    public static final int VERBOSE = 2;
    public static final int DEBUG = 3;
    public static final int INFO = 4;
    public static final int WARN = 5;
    public static final int ERROR = 6;
    public static final int ASSERT = 7;

    private Log() {}

    private static int record(String tag, String msg, Throwable tr) {
        LogLines.record(tag, msg, tr);
        return 0;
    }

    public static int v(String tag, String msg) { return record(tag, msg, null); }

    public static int v(String tag, String msg, Throwable tr) { return record(tag, msg, tr); }

    public static int d(String tag, String msg) { return record(tag, msg, null); }

    public static int d(String tag, String msg, Throwable tr) { return record(tag, msg, tr); }

    public static int i(String tag, String msg) { return record(tag, msg, null); }

    public static int i(String tag, String msg, Throwable tr) { return record(tag, msg, tr); }

    public static int w(String tag, String msg) { return record(tag, msg, null); }

    public static int w(String tag, String msg, Throwable tr) { return record(tag, msg, tr); }

    public static int w(String tag, Throwable tr) { return record(tag, "", tr); }

    public static int e(String tag, String msg) { return record(tag, msg, null); }

    public static int e(String tag, String msg, Throwable tr) { return record(tag, msg, tr); }

    public static int wtf(String tag, String msg) { return record(tag, msg, null); }

    public static int wtf(String tag, String msg, Throwable tr) { return record(tag, msg, tr); }

    public static int wtf(String tag, Throwable tr) { return record(tag, "", tr); }

    public static int println(int priority, String tag, String msg) { return record(tag, msg, null); }

    public static boolean isLoggable(String tag, int level) { return false; }

    public static String getStackTraceString(Throwable tr) { return ""; }
}
