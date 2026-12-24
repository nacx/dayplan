/**
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

import type { SidebarsConfig } from "@docusaurus/plugin-content-docs";

const sidebars: SidebarsConfig = {
  guide: [
    "intro",
    {
      type: "category",
      label: "Getting started",
      collapsed: false,
      items: [
        "getting-started/install-mac",
        "getting-started/install-android",
        "getting-started/tour",
      ],
    },
    {
      type: "category",
      label: "Dayplan on the Mac",
      collapsed: false,
      items: [
        "mac/planning-your-day",
        "mac/status-and-priority",
        "mac/notes",
        "mac/subtasks",
        "mac/links",
        "mac/recurring-tasks",
        "mac/reminders",
        "mac/views",
        "mac/filtering",
        "mac/keyboard-shortcuts",
        "mac/appearance",
      ],
    },
    {
      type: "category",
      label: "Dayplan on Android",
      items: ["android/overview", "android/task-detail", "android/filtering", "android/search", "android/gestures", "android/reminders"],
    },
    {
      type: "category",
      label: "Sync",
      items: ["sync/overview", "sync/pairing", "sync/sync-server", "sync/troubleshooting"],
    },
    {
      type: "category",
      label: "Reference",
      items: ["reference/data-and-privacy", "reference/command-line", "contributing"],
    },
  ],
};

export default sidebars;
