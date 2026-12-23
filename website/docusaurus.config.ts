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

// Dayplan's documentation site. One version, published to GitHub Pages
// at https://dayplan.nacx.dev by .github/workflows/docs.yml. SITE_URL and BASE_URL override
// the address, e.g. for a fork.
import { themes as prismThemes } from "prism-react-renderer";
import type { Config } from "@docusaurus/types";
import type * as Preset from "@docusaurus/preset-classic";

const repo = "https://github.com/nacx/dayplan";

const config: Config = {
  title: "Dayplan",
  tagline: "A minimalist day planner. One list, everything edited in place, nothing to wait for.",
  favicon: "img/favicon.png",

  url: process.env.SITE_URL ?? "https://dayplan.nacx.dev",
  baseUrl: process.env.BASE_URL ?? "/",
  organizationName: "nacx",
  projectName: "dayplan",
  trailingSlash: false,

  onBrokenLinks: "throw",
  onBrokenAnchors: "throw",
  markdown: {
    hooks: { onBrokenMarkdownLinks: "throw" },
  },

  i18n: { defaultLocale: "en", locales: ["en"] },

  // Gives the screenshot components each image's size, so pages do not reflow as images load.
  plugins: ["./plugins/screenshot-sizes.ts"],

  presets: [
    [
      "classic",
      {
        docs: {
          sidebarPath: "./sidebars.ts",
          editUrl: `${repo}/tree/main/website/`,
          showLastUpdateTime: false,
        },
        blog: false,
        theme: { customCss: "./src/css/custom.css" },
      } satisfies Preset.Options,
    ],
  ],

  themeConfig: {
    image: "img/social-card.png",
    colorMode: { respectPrefersColorScheme: true },
    navbar: {
      title: "Dayplan",
      logo: { alt: "Dayplan", src: "img/logo.png", width: 32, height: 32 },
      items: [
        { type: "docSidebar", sidebarId: "guide", position: "left", label: "Guide" },
        { to: "/docs/mac/keyboard-shortcuts", label: "Shortcuts", position: "left" },
        { to: "/docs/sync/overview", label: "Sync", position: "left" },
        { href: repo, label: "GitHub", position: "right" },
      ],
    },
    footer: {
      style: "light",
      links: [
        {
          title: "Guide",
          items: [
            { label: "Getting started", to: "/docs/getting-started/install-mac" },
            { label: "Planning your day", to: "/docs/mac/planning-your-day" },
            { label: "Keyboard shortcuts", to: "/docs/mac/keyboard-shortcuts" },
          ],
        },
        {
          title: "Devices",
          items: [
            { label: "Android", to: "/docs/android/overview" },
            { label: "Sync", to: "/docs/sync/overview" },
          ],
        },
        {
          title: "Project",
          items: [
            { label: "GitHub", href: repo },
            { label: "Contributing", to: "/docs/contributing" },
            { label: "Architecture", href: `${repo}/blob/HEAD/docs/architecture.md` },
          ],
        },
      ],
      copyright: `Copyright © ${new Date().getFullYear()} Ignasi Barrera. All rights reserved.`,
    },
    prism: {
      theme: prismThemes.github,
      darkTheme: prismThemes.dracula,
      additionalLanguages: ["bash"],
    },
    tableOfContents: { minHeadingLevel: 2, maxHeadingLevel: 3 },
  } satisfies Preset.ThemeConfig,
};

export default config;
