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

import type { ReactNode } from "react";
import Link from "@docusaurus/Link";
import Layout from "@theme/Layout";
import ThemedImage from "@theme/ThemedImage";
import useBaseUrl from "@docusaurus/useBaseUrl";
import { Phone } from "@site/src/components/Screenshots";
import styles from "./index.module.css";

function useMac(name: string) {
  return {
    light: useBaseUrl(`/img/screenshots/mac/${name}-light.png`),
    dark: useBaseUrl(`/img/screenshots/mac/${name}-dark.png`),
  };
}

function Hero(): ReactNode {
  return (
    <header className={styles.hero}>
      <div className={styles.heroText}>
        <img className={styles.icon} src={useBaseUrl("/img/logo.png")} alt="" width={88} height={88} />
        <h1 className={styles.title}>Plan your day. Then get on with it.</h1>
        <p className={styles.tagline}>
          Dayplan is a minimalist day planner for the Mac and Android. One list for today, everything
          edited in place, and nothing to wait for.
        </p>
        <div className={styles.buttons}>
          <Link className="button button--primary button--lg" to="/docs/getting-started/install-mac">
            Get started
          </Link>
          <Link className="button button--secondary button--lg" to="/docs/intro">
            Read the guide
          </Link>
        </div>
      </div>
      <div className={styles.heroShots}>
        <ThemedImage
          className={styles.heroMac}
          sources={useMac("today")}
          alt="Dayplan on the Mac: today's tasks for an engineer, with priorities, statuses and a reminder"
        />
        <Phone
          className={styles.heroPhone}
          name="today"
          alt="Dayplan on Android showing the same day's tasks"
        />
      </div>
    </header>
  );
}

type Feature = {
  title: string;
  body: ReactNode;
  shot: string;
  alt: string;
  to: string;
};

const features: Feature[] = [
  {
    title: "Everything in place",
    body: (
      <>
        Click a task to edit it. Expand it to write Markdown notes, see its links and set a reminder,
        right there in the list. No dialogs, no separate editor, no lost context.
      </>
    ),
    shot: "notes",
    alt: "A task expanded in place with Markdown notes, a link to another task and a reminder",
    to: "/docs/mac/notes",
  },
  {
    title: "Status at a glance",
    body: (
      <>
        To do, in progress, waiting for feedback or review, needs follow-up, blocked, done. Each status
        has its own glyph, and a short note says what you are waiting on.
      </>
    ),
    shot: "status",
    alt: "The status picker open on a task waiting for review",
    to: "/docs/mac/status-and-priority",
  },
  {
    title: "Your week and month",
    body: (
      <>
        Switch to the week or the month with one key. Drag a task to another day, and see what you
        finished and what is coming next.
      </>
    ),
    shot: "week",
    alt: "The week view with the past days' finished work and today's plan",
    to: "/docs/mac/views",
  },
  {
    title: "Fast from the keyboard",
    body: (
      <>
        Every action has a key: <kbd>x</kbd> completes, <kbd>p</kbd> sets the priority, <kbd>r</kbd>{" "}
        sets a reminder, <kbd>w</kbd> shows the week. Press <kbd>?</kbd> to see them all.
      </>
    ),
    shot: "shortcuts",
    alt: "The keyboard shortcuts panel",
    to: "/docs/mac/keyboard-shortcuts",
  },
];

function FeatureRow({ feature, flip }: { feature: Feature; flip: boolean }): ReactNode {
  const sources = useMac(feature.shot);
  return (
    <section className={`${styles.feature} ${flip ? styles.flip : ""}`}>
      <div className={styles.featureText}>
        <h2>{feature.title}</h2>
        <p>{feature.body}</p>
        <Link to={feature.to}>Learn more →</Link>
      </div>
      <div className={styles.featureShot}>
        <ThemedImage sources={sources} alt={feature.alt} />
      </div>
    </section>
  );
}

function Phones(): ReactNode {
  return (
    <section className={styles.android}>
      <div className={styles.androidText}>
        <h2>On your phone too</h2>
        <p>
          The Android app runs the same core as the Mac, works offline, and syncs with your Mac over
          your own network. Swipe to complete, long-press to drag, tap for the details.
        </p>
        <div className={styles.buttons}>
          <Link className="button button--secondary" to="/docs/android/overview">
            Dayplan on Android
          </Link>
          <Link className="button button--secondary" to="/docs/sync/overview">
            How sync works
          </Link>
        </div>
      </div>
      <div className={styles.androidShots}>
        <Phone name="week" alt="The week agenda on Android" />
        <Phone name="detail" alt="A task's detail page on Android, with its notes and links" />
        <Phone name="month" alt="The month grid on Android" />
      </div>
    </section>
  );
}

const principles = [
  ["Never wait", "No spinners, no loading states. Every change shows at once and saves in the background."],
  ["Undo everything", "Nothing asks for confirmation. Delete, complete or move, then press ⌘Z."],
  ["Yours, locally", "Tasks live in a database on your devices. Sync goes straight between them."],
];

export default function Home(): ReactNode {
  return (
    <Layout
      title="A minimalist day planner"
      description="Dayplan is a minimalist day planner for the Mac and Android: one list, everything edited in place, nothing to wait for."
    >
      <Hero />
      <main className={styles.main}>
        {features.map((f, i) => (
          <FeatureRow key={f.title} feature={f} flip={i % 2 === 1} />
        ))}
        <Phones />
        <section className={styles.principles}>
          {principles.map(([title, body]) => (
            <div key={title} className={styles.principle}>
              <h3>{title}</h3>
              <p>{body}</p>
            </div>
          ))}
        </section>
      </main>
    </Layout>
  );
}
