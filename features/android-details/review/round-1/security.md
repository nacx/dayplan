## Reviewer: security
## Scope checked
I read the diff range c163f38..9584705 in /Users/nacx/src/git-worktrees/dayplan-android-details, which is the full feature range. I also read the spec's "Security & privacy considerations", the design's "Security considerations", settled.md and the Security sections of stacks/protobuf.md and stacks/go.md.

Files I read in full: Notes.kt, Intents.kt, the parts of TaskDetail.kt that show notes, the MainActivity changes and its intent handling, AndroidManifest.xml, build.gradle.kts, planner.proto (WatchTask), connectapi server.go and convert.go, core/taskview.go, domain/notes.go and mobile/bridge/presets.go.

Commands run: grep for how links are opened (UriHandler, ACTION_VIEW, CATEGORY_BROWSABLE), for logging in today/, and for where the PlannerService handler is mounted.

Trust boundaries I covered:
- **Notes Markdown.** The text can come from a synced peer. It is parsed by commonmark-java. Raw HTML is shown as plain text. Only links that pass allowedLink become tappable.
- **The WatchTask RPC.** It is only reachable in-process: through the Wails asset server in main.go:100 and the gomobile bridge in bridge.go:176. Its task_id is checked as a UUID both in protovalidate and in core.WatchTask. Related tasks have their notes removed in convert.go. It is uncapped, but settled.md accepts that.
- **ToggleTaskLine.** A negative line or a line past the end returns md unchanged. The index `box` always falls inside a regex match, so there is no out-of-range write.
- **Presets.** The zone is the device's own.
- **Logging.** The new log lines contain only exception class names, edit kinds, IDs and Connect codes. No titles or notes text are logged, so the spec holds.
- **New dependencies.** commonmark, commonmark-ext-task-list-items and commonmark-ext-autolink 0.33.0 are pinned and needed, because the design chose commonmark-java.

## Findings
### SEC-1 [minor] Notes links open through Compose's default UriHandler, not the explicit outside-app intent the design specifies
- Where: android/app/src/main/java/dev/nacx/dayplan/today/Notes.kt (the `is Link ->` branch in `inline`, `withLink(LinkAnnotation.Url(n.destination, …))`)
- Rule: design.md "Security considerations" (line 461): "Link opening uses an allowlist (http, https, mailto) and an explicit `ACTION_VIEW` intent with `FLAG_ACTIVITY_NEW_TASK` and `CATEGORY_BROWSABLE`". Spec line 390: links "open through an explicit outside-app intent".
- Evidence: Notes.kt sets no `LinkInteractionListener`, and nothing in android/app/src/main overrides `LocalUriHandler`. A grep finds no CATEGORY_BROWSABLE anywhere in main. A tap therefore goes to Compose's `AndroidUriHandler.openUri`, which starts a plain `Intent(ACTION_VIEW, Uri.parse(url))`.
  - Without CATEGORY_BROWSABLE, an http(s) URL from notes (which a synced peer can write) can resolve to any installed app with an ACTION_VIEW http filter. That includes handlers not marked safe for browser-origin links. CATEGORY_BROWSABLE exists to block exactly this.
  - The scheme allowlist does hold, so this is defense in depth, not an exploitable bypass.
  - Side effect, to confirm on device: recent Compose versions (BOM 2026.12.00 here) rethrow `ActivityNotFoundException` from openUri as `IllegalArgumentException`. If that holds, tapping a mailto link on a phone with no mail app crashes the app.
- Fix:
  - Give the `LinkAnnotation.Url` a `linkInteractionListener`, or provide a custom `LocalUriHandler` for the notes.
  - Have it re-check `allowedLink(url)` and start `Intent(ACTION_VIEW, Uri.parse(url)).addCategory(CATEGORY_BROWSABLE).addFlags(FLAG_ACTIVITY_NEW_TASK)`, catching `ActivityNotFoundException`.
  - Add a device test using espresso-intents `intended(allOf(hasAction(ACTION_VIEW), hasCategories(hasItem(CATEGORY_BROWSABLE))))`. The JVM AC-6 test only covers `allowedLink`.

## Learnings candidates
- A design's "Security considerations" bullet that names concrete intent flags should be traced to code in build, the same way Observability lines are (learning "Observability lines are traced like ACs"). Here no test checks the bullet, and no implementation note records the deviation.
