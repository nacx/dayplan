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

// Screenshots taken by website/screenshots (mac.sh, android.sh). Every scene exists in a light
// and a dark version, and the page shows the one matching the site's colour mode.
import type { ReactNode } from "react";
import clsx from "clsx";
import ThemedImage from "@theme/ThemedImage";
import useBaseUrl from "@docusaurus/useBaseUrl";
import { usePluginData } from "@docusaurus/useGlobalData";
import type { ScreenshotSizes } from "@site/plugins/screenshot-sizes";
import styles from "./styles.module.css";

/**
 * The scene's light and dark sources, plus its pixel size (from plugins/screenshot-sizes) as the
 * <img> width and height, so the page reserves the screenshot's space before it loads instead of
 * reflowing when it arrives. CSS still sizes the image; only the aspect ratio comes from these.
 */
export function useShot(platform: "mac" | "android", name: string) {
  const sizes = usePluginData("screenshot-sizes") as ScreenshotSizes;
  const size = sizes[`${platform}/${name}-light.png`];
  if (!size) {
    throw new Error(`missing screenshot: img/screenshots/${platform}/${name}-light.png`);
  }
  return {
    sources: {
      light: useBaseUrl(`/img/screenshots/${platform}/${name}-light.png`),
      dark: useBaseUrl(`/img/screenshots/${platform}/${name}-dark.png`),
    },
    width: size.width,
    height: size.height,
  };
}

type ShotProps = {
  /** The scene's name: img/screenshots/mac/<name>-light.png and -dark.png. */
  name: string;
  alt: string;
  caption?: ReactNode;
  /** Display width in CSS pixels; the window shots are 2x. */
  width?: number;
  className?: string;
};

/** A Mac window screenshot (with its shadow), in the site's colour mode. */
export function Shot({ name, alt, caption, width = 640, className }: ShotProps): ReactNode {
  const shot = useShot("mac", name);
  return (
    <figure className={clsx(styles.figure, className)}>
      <ThemedImage className={styles.mac} {...shot} alt={alt} style={{ width }} />
      {caption && <figcaption className={styles.caption}>{caption}</figcaption>}
    </figure>
  );
}

type PhoneProps = {
  /** The scene's name: img/screenshots/android/<name>-light.png and -dark.png. */
  name: string;
  alt: string;
  caption?: ReactNode;
  className?: string;
};

/** An Android screenshot inside a drawn phone frame, in the site's colour mode. */
export function Phone({ name, alt, caption, className }: PhoneProps): ReactNode {
  const shot = useShot("android", name);
  return (
    <figure className={clsx(styles.figure, styles.phoneFigure, className)}>
      <div className={styles.phone}>
        <span className={styles.camera} aria-hidden="true" />
        <ThemedImage className={styles.screen} {...shot} alt={alt} />
      </div>
      {caption && <figcaption className={styles.caption}>{caption}</figcaption>}
    </figure>
  );
}

/** Phones side by side, wrapping on narrow screens. */
export function Phones({ children }: { children: ReactNode }): ReactNode {
  return <div className={styles.phones}>{children}</div>;
}
