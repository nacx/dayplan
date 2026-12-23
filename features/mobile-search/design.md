# Design: Search in the mobile app
Spec: ./spec.md · Exemplar feature: `SearchLinkCandidates` (dependencies / android-details: proto `planner.proto:380-390,1559-1595`, core `planner.go:936-976`, handler `connectapi/server.go:405-421`, Android caller `today/DetailModel.kt:402-425`, picker UI `today/LinksCard.kt:178-240`); reveal and flash from android-alarms (`TodayViewModel.revealOnToday` `:554`, `TodayScreen.kt:336-375`).

## Overview
Matching, ordering, paging and the notes excerpt are rules, so they live in the **Go core** behind a
new unary RPC `PlannerService.SearchTasks` (ADR 0039: an Android screen reads the core, never a Kotlin
copy of the rules). The core already holds every live task in memory (`Service.tasks`,
`planner.go:54-59`; deleted tasks are not in it), so search is a linear scan under `mu` like
`SearchLinkCandidates`, with no store or migration change. The gomobile bridge mounts the whole
Connect handler (`mobile/bridge/bridge.go:176`), so the RPC reaches the phone without bridge code.

On Android, a `SearchModel` (owned by `TodayViewModel`, like `DetailModel`; the last query is kept in
a process-scoped `core/LastSearch` beside `CoreHolder`, so it outlives the overlay and the activity but
not the process) turns the query into pages with latest-wins `flatMapLatest`. A `SearchOverlay` is drawn over
the Today list inside `TodayScreen`'s root `Box`, like `DetailOverlay`, so closing it leaves the view,
day and scroll position untouched. Choosing a result reads the task's current state with the first
`WatchTask` message (deleted → "Task no longer exists"). Then a generalised reveal moves the day or week
view to the task's own day and shows that row even when it is hidden (`rows(…, reveal)`). It flashes
the row with the existing flash.

The desktop and its `/` filter are untouched.

## Diagrams

Placement: what this feature adds (new), changes (changed) and relies on (existing), by layer.
Legend: solid accent = new, dashed accent = changed, grey = existing.

```mermaid
flowchart LR
  subgraph Android["Android app (android/, platform only)"]
    entry["EntryBar magnifier (option B)"]:::changed
    overlay["today/SearchOverlay.kt"]:::new
    lastq["core/LastSearch (process scope)"]:::new
    smodel["today/SearchModel.kt"]:::new
    srows["today/SearchResults.kt (resultRows, highlight, excerpt spans)"]:::new
    field["ui/SearchField.kt (extracted from LinkPicker)"]:::new
    tvm["today/TodayViewModel (revealOn)"]:::changed
    rowsK["today/TodayRows.rows(reveal)"]:::changed
    screen["today/TodayScreen + WeekAgenda (flash on any day)"]:::changed
    labels["today/Labels.dayLabel(withYear)"]:::changed
  end
  subgraph Bridge["mobile/bridge (composition)"]
    br["Core.Call (generic unary)"]:::existing
  end
  subgraph Adapter["internal/adapter/connectapi"]
    h["Server.SearchTasks"]:::new
    hw["Server.WatchTask"]:::existing
  end
  subgraph Contract["api/ (dayplan.v1)"]
    proto["SearchTasks RPC + messages"]:::new
  end
  subgraph Core["internal/core"]
    svc["Service.SearchTasks (search.go)"]:::new
    fold["containsFold (search.go)"]:::new
    links["Service.SearchLinkCandidates"]:::changed
    wt["Service.WatchTask"]:::existing
  end
  entry --> overlay --> smodel
  smodel --> lastq
  overlay --> srows
  overlay --> field
  smodel -->|searchTasks| br
  overlay -->|onChoose| tvm
  tvm -->|watchTask first msg| br
  tvm --> rowsK
  tvm --> screen
  srows --> labels
  br --> h --> svc
  h -.generated from.-> proto
  svc --> fold
  links --> fold
  br --> hw --> wt
  classDef new fill:#F2541B,color:#fff,stroke:#F2541B
  classDef changed fill:#fff,color:#18181B,stroke:#F2541B,stroke-dasharray: 5 3
  classDef existing fill:#e4e4e7,color:#18181B,stroke:#a1a1aa
```

Interfaces: the new core port method and the Android types around it.

```mermaid
classDiagram
  class Planner {
    <<interface>>
    +SearchTasks(ctx, SearchQuery) (SearchPage, error)
    +SearchLinkCandidates(ctx, CandidateQuery) ([]Candidate, error)
    +WatchTask(ctx, id) (<-chan TaskView, error)
  }
  class Service
  Service ..|> Planner
  class SearchQuery {
    +Query string
    +Limit int
    +PageToken string
  }
  class SearchPage {
    +Hits []SearchHit
    +Total int
    +NextPageToken string
  }
  class SearchHit {
    +Task domain.Task
    +ParentTitle string
    +Excerpt string
  }
  Planner --> SearchQuery
  Planner --> SearchPage
  SearchPage --> SearchHit
  class Server {
    +SearchTasks(ctx, req) (resp, error)
  }
  Server --> Planner : uses
  class SearchModel {
    +query StateFlow~String~
    +state StateFlow~SearchState~
    +setQuery(q)
    +showMore()
    +refresh()
  }
  class SearchState {
    <<sealed>>
    Hint
    NoMatch(query)
    Results(query, total, rows, more)
  }
  SearchModel --> SearchState
  class TodayViewModel {
    +search SearchModel
    +revealOn(taskId) RevealOutcome
    +revealIndex(taskId, day) Int?
  }
  TodayViewModel --> SearchModel
  SearchModel --> PlannerServiceClientInterface : searchTasks
  TodayViewModel --> PlannerServiceClientInterface : watchTask
  class PlannerServiceClientInterface {
    <<interface>>
  }
```

Happy path (AC-6, AC-11): typing then choosing a result from the day view.

```mermaid
sequenceDiagram
  actor U as User
  participant O as SearchOverlay
  participant M as SearchModel
  participant C as PlannerService (bridge → connectapi)
  participant S as core.Service
  participant V as TodayViewModel
  participant T as TodayScreen
  U->>O: types "den"
  O->>M: setQuery("den")
  M->>C: searchTasks(query="den", page_size=50)
  U->>O: types "t"
  O->>M: setQuery("dent")
  Note over M: flatMapLatest cancels the "den" call, its answer is dropped
  M->>C: searchTasks(query="dent", page_size=50)
  C->>S: SearchTasks(SearchQuery{"dent",50,""})
  S-->>C: SearchPage{hits, total, next}
  C-->>M: SearchTasksResponse
  M-->>O: Results("dent", 73, rows, more=true)
  U->>O: taps a result
  O->>V: revealOn(id)
  V->>C: watchTask(id) (first message, then cancel)
  alt task live
    V->>V: pick(task.day), reveal = id (+ parent)
    V-->>O: Revealed(index)
    O->>O: close
    V-->>T: state with the revealed row → scroll + flash
  else task deleted
    V-->>O: Gone
    O->>U: "Task no longer exists"
    O->>M: refresh()
  end
```

Paging (AC-8): "Show more" follows the page token; a stale token is refused.

```mermaid
sequenceDiagram
  participant M as SearchModel
  participant C as connectapi.Server
  participant S as core.Service
  M->>C: searchTasks("item", page_size=50)
  C->>S: SearchTasks
  S-->>M: 50 hits, total=120, next=t1
  M->>C: searchTasks("item", 50, page_token=t1)
  S-->>M: 50 hits, total=120, next=t2
  M->>C: searchTasks("item", 50, page_token=t2)
  S-->>M: 20 hits, total=120, next=""
  alt token from another query (e.g. "ite")
    C-->>M: INVALID_ARGUMENT (page token)
    M->>M: restart from the first page of the current query
  end
```

## Components & placement

| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `SearchTasks` RPC, `SearchTasksRequest/Response`, `TaskMatch` | `api/dayplan/v1/planner.proto` | new | the contract; generated Go/TS/Kotlin via `make gen` |
| `Planner.SearchTasks`, `SearchQuery`, `SearchHit`, `SearchPage`, `DefaultSearchPage`, `MaxSearchPage` | `internal/core/core.go` | new | port method and types beside `SearchLinkCandidates` (`core.go:170-174, 551-570`) |
| `Service.SearchTasks`, `containsFold`, `excerpt`, `searchOrder`, search page token | `internal/core/search.go` | new | scan, match, order, page, excerpt |
| `Service.SearchLinkCandidates` | `internal/core/planner.go:965` | changed | uses `containsFold` instead of the inline `strings.Contains(strings.ToLower…)` |
| `Server.SearchTasks`, `matchesToProto` | `internal/adapter/connectapi/server.go`, `convert.go` | new | proto ↔ core, `toConnectError` |
| `SearchModel`, `SearchState` | `android/…/today/SearchModel.kt` | new | query → pages (latest wins), show more, refresh, keep query |
| `resultRows`, `ResultUi`, `highlight` | `android/…/today/SearchResults.kt` | new | pure presentation of a response (JVM-testable) |
| `SearchOverlay`, `ResultRow`, `SearchTags` | `android/…/today/SearchOverlay.kt` | new | the screen: field, states, rows, "Show more", Back |
| `SearchField` | `android/…/ui/SearchField.kt` | new (extracted) | the `BasicTextField` + decoration now private in `LinkPicker` (`LinksCard.kt:207-229`) |
| `LinkPicker` | `today/LinksCard.kt` | changed | uses `SearchField` |
| `Glyphs.Search` | `today/Glyphs.kt` | new | magnifier glyph, 16-viewport stroke like `Glyphs.Sync` |
| `EntryBar` magnifier (`onSearch`) | `today/EntryBar.kt`, wired in `TodayScreen.kt:442` | changed | opens search (option B, see Visual design) |
| `LastSearch` | `android/…/core/LastSearch.kt`, held by `DayplanApp` beside `CoreHolder` | new | the last query string for the process lifetime (spec: kept "while the app runs", AC-14/15) |
| `TodayViewModel.search`, `revealOn`, `revealed` | `today/TodayViewModel.kt` | changed | own the `SearchModel`; reveal on any day |
| `rows(…, reveal)` | `today/TodayRows.kt` | changed | show the revealed row (and its parent, expanded) regardless of `showCompleted`/`collapsed` |
| `revealIndex`, week flash | `TodayViewModel.kt:729`, `WeekAgenda.kt:280`, `TodayScreen.kt:336-375` | changed | find the row in the target day/section, flash in any week section |
| `dayLabel(…, withYear)` | `today/Labels.kt:68` | changed | optional year when not the current year |
| strings | `res/values/strings.xml` (`<!-- Feature: search -->`) | changed | hint, no match, count plural, show more, gone, a11y labels |

## Interfaces & contracts

Go core (`internal/core/core.go`):

```go
// In Planner, after SearchLinkCandidates:

// SearchTasks finds the live tasks and subtasks whose title or notes contain q.Query (trimmed,
// case-insensitive), on every day and in every phase: open tasks first, nearest day to today
// first (the future first on a tie; within a day in the day view's order), then done tasks,
// most recently completed first. A blank query matches nothing. It returns one page and the
// total number of matches. Errors: ErrInvalid for a query over maxQueryLen (1000) runes, counted with
// utf8.RuneCountInString as SearchLinkCandidates does (planner.go:41,950), a negative
// limit, or a page token that doesn't parse or belongs to another query.
SearchTasks(ctx context.Context, q SearchQuery) (SearchPage, error)

// DefaultSearchPage is SearchTasks' page size when SearchQuery.Limit is 0; MaxSearchPage is the
// largest page it returns (larger limits are clamped, never rejected).
const (
	DefaultSearchPage = 50
	MaxSearchPage     = 200
)

// SearchQuery asks SearchTasks for one page of matches.
type SearchQuery struct {
	// Query is matched case-insensitively against title and notes after trimming; "" matches nothing.
	Query string
	// Limit is the page size: 0 means DefaultSearchPage, more than MaxSearchPage is clamped, and a
	// negative Limit is ErrInvalid.
	Limit int
	// PageToken is the NextPageToken of the previous page of the same query, "" for the first.
	PageToken string
}

// SearchHit is one matching task.
type SearchHit struct {
	// Task is the task with its notes cleared (they can be large; WatchTask reads them).
	Task domain.Task
	// ParentTitle is the title of a subtask's parent, "" for a top-level task.
	ParentTitle string
	// Excerpt is one line of the notes around the first match when the title doesn't match, else "":
	// each line break or tab replaced by one space (one for one, so the match stays intact), up to
	// 30 runes of context before the match, at most ExcerptRunes runes (or the match plus 60 when
	// longer, so it always contains the whole match), "…" where cut.
	Excerpt string
}

// SearchPage is one page of SearchTasks.
type SearchPage struct {
	Hits []SearchHit
	// Total is the number of matches over every page.
	Total int
	// NextPageToken reads the next page; "" on the last one.
	NextPageToken string
}

// ExcerptRunes is the longest SearchHit.Excerpt, in runes (the "…" marks included).
const ExcerptRunes = 120
```

`internal/core/search.go` (package-private):

```go
// containsFold reports whether s contains lq, the already lower-cased (strings.ToLower) query.
func containsFold(s, lq string) bool

// excerpt returns one line of notes around the first occurrence of lq (see SearchHit.Excerpt):
// up to 30 runes of context before the match, the rest after it.
func excerpt(notes, lq string) string

// searchToken is the position a page starts at, bound to the query it was issued for:
// base64url("s1|<offset>|<fnv-64a of the lower-cased query, hex>").
type searchToken struct{ offset int; query uint64 }
func (t searchToken) encode() string
func decodeSearchToken(token, lq string) (searchToken, error) // ErrInvalid on parse, query mismatch, or an offset < 0 or > math.MaxInt32
// An offset at or past the end returns an empty page with no next token.
// The adapter range-checks SearchPage.Total (≤ math.MaxInt32, else INTERNAL) before narrowing it to int32.
```

Order (`searchOrder`, a `slices.SortFunc` comparator):
1. open (`!Done()`) before done;
2. open: `|today.DaysUntil(day)|` ascending, then the later day first (the future wins a tie);
   within a day, by the top-level position: `(topRank, topID, isSubtask, ownRank, id)`, where
   top = the task itself, or its parent for a subtask (the day view's order, `tree.go:30-43`,
   `sortTasks` `planner.go:1308`);
3. done: `CompletedAt` descending, then `id`.

`today` is `domain.DayOf(s.clock.Now())`, the core's local day (the same "today" as an unset
`WatchDayRequest.day`). "Day" is the task's own `Task.Day` (spec: "the task's day"). An overdue open
task (one carried to today) sorts and lands on its planned day, where the day view also shows it
(`ShownOn`, `internal/domain/task.go:111-119`).

Kotlin (`android/app/src/main/java/dev/nacx/dayplan/today/`, beside `DetailModel`/`DetailOverlay`: feature packages never import each other, architecture.md):

```kotlin
/** What the search overlay shows. */
sealed interface SearchState {
    /** Blank query: the hint. */
    data object Hint : SearchState
    /** No task matches [query]. */
    data class NoMatch(val query: String) : SearchState
    /** [total] matches of [query]; [rows] are the pages loaded so far; [more] when a next page exists. */
    data class Results(val query: String, val total: Int, val rows: List<ResultUi>, val more: Boolean) : SearchState
}

/** One result row, presentation only. */
data class ResultUi(
    val id: String,
    val title: String,
    val day: LocalDate,
    val dayText: String,          // dayLabel(day, today, withYear = true)
    val priority: Priority,
    val status: Status,           // as RowUi's, for StatusCheck
    val done: Boolean,
    val parentTitle: String?,
    val excerpt: String?,
    val titleMatches: List<IntRange>,
    val excerptMatches: List<IntRange>,
)

/** The ranges of [text] that match [query] (trimmed, lowercase(Locale.ROOT)), non-overlapping, in order. */
fun highlight(text: String, query: String): List<IntRange>

/** The rows of a page. */
fun resultRows(resp: SearchTasksResponse, query: String, today: LocalDate, locale: Locale): List<ResultUi>

class SearchModel(scope: CoroutineScope, holder: CoreHolder, clock: Clock) {
    val query: StateFlow<String>
    val state: StateFlow<SearchState>
    fun setQuery(q: String)   // latest wins: flatMapLatest; trimmed for the request, raw kept for the field
    fun showMore()            // appends the next page; ignored while one loads or for a stale query
    fun refresh()             // re-runs the current query from page 1 (reopen, after "Gone")
}
```

`TodayViewModel` additions:

```kotlin
val search: SearchModel

/** Outcome of choosing a result. */
sealed interface RevealOutcome { data class Shown(val index: Int) : RevealOutcome; data object Gone : RevealOutcome }

/**
 * Shows task [taskId] where it lives now: reads it with the first WatchTask message (deleted → Gone),
 * moves the current mode's view to its day (pick(day): Day shows that day, Week the week containing
 * it), marks it revealed (shown even if completed-hidden or under a collapsed parent), waits for that
 * view and returns the row's index. The mark clears when the shown day (Day) or week (Week) changes.
 */
suspend fun revealOn(taskId: String): RevealOutcome
```

`rows(view, showCompleted, keep, now, zone, cache, reveal: String? = null)`: the revealed task (and its
parent, when it is a subtask) is shown whatever `showCompleted` says. Under a collapsed parent **only the
revealed subtask** is drawn beneath it; the parent's row keeps its collapsed look (its `Progress` from the
stored state) and its other subtasks stay hidden (AC-13). `SetCollapsed` is never sent. The revealed task
and its parent **bypass `RowCache`** (built fresh on every render while revealed, never put in the cache),
so no cached row carries a reveal before or after it clears; a JVM `TodayRowsTest` with a warm cache
covers both directions.

## API design

```proto
  // SearchTasks finds tasks by text: the live tasks and subtasks whose title or notes contain the
  // query, ignoring case, on every day and in every phase. Open tasks come first, nearest day to
  // today first (the later day on a tie; within a day in the day view's order), then done tasks,
  // most recently completed first. A blank query matches nothing. It pages with page_token, and
  // total_count counts every match at the time of that page. Each page is computed afresh: a change
  // between pages (or a new day) can skip or repeat a match, so clients de-duplicate by task id.
  // Results carry no series.
  // Errors: INVALID_ARGUMENT for a query over 1000 characters, a negative page_size, or a page_token
  // that is malformed or was issued for another query.
  rpc SearchTasks(SearchTasksRequest) returns (SearchTasksResponse) {
    option (google.api.http) = {get: "/v1/tasks:search"};
    option idempotency_level = NO_SIDE_EFFECTS;
  }

// SearchTasksRequest asks for one page of the tasks matching query.
message SearchTasksRequest {
  // Text to find in titles and notes (at most 1000 characters). Leading and trailing spaces are
  // ignored; a blank query matches nothing.
  string query = 1 [(buf.validate.field).string.max_len = 1000];
  // Maximum number of matches in the page; 0 means 50, and larger values are clamped to 200.
  int32 page_size = 2 [(buf.validate.field).int32.gte = 0];
  // next_page_token of the previous page of the same query; empty for the first page.
  string page_token = 3 [(buf.validate.field).string.max_len = 2048];
}

// TaskMatch is a task that matches a search.
message TaskMatch {
  // The matching task, with links, blocked, collapsed, remind_at and status_note. Its notes are
  // always empty here, to keep each keystroke's response small; WatchTask reads a task's notes.
  Task task = 1;
  // Title of the task's parent when it is a subtask; empty for a top-level task.
  string parent_title = 2;
  // One line of the task's notes around the first match, when the query matches the notes but not
  // the title; empty otherwise. Line breaks and tabs read as single spaces (one for one, so the match
  // is intact), up to 30 characters of context come before the match, and it is at most 120
  // characters, or the match plus 60 when the match is longer; "…" marks a cut.
  string notes_excerpt = 3;
}

// SearchTasksResponse is one page of SearchTasks.
message SearchTasksResponse {
  // The page's matches, in search order.
  repeated TaskMatch matches = 1;
  // Number of matches over every page, counted when this page was computed.
  int32 total_count = 2;
  // Token for the next page; empty on the last page.
  string next_page_token = 3;
}
```

| RPC | HTTP | Errors | Permission |
|-----|------|--------|------------|
| `SearchTasks` | `GET /v1/tasks:search?query=…&page_size=…&page_token=…` | INVALID_ARGUMENT (query length, page_size < 0, bad/foreign token), INTERNAL | none (local, single-user API like every planner RPC) |

- The service doc comment's convention line (`planner.proto:40`) becomes "SearchLinkCandidates and
  SearchTasks carry no series."
- Paging follows ADR 0011 (`page_size` + opaque `page_token` → `next_page_token`). `total_count` is
  new to the API: the spec shows the count, and computing it costs nothing because the scan is
  complete anyway. The token is an **offset bound to the query**, not a keyset. Matches are recomputed
  on each call, and the two-section order (distance, then completion time) makes a keyset awkward. As
  with GetSnapshot, a change between pages can skip or repeat a match, and the client tolerates it (it
  de-duplicates by id on append).
- Checked on a scratch copy of `api/` with these messages spliced in (design critique, `go tool -modfile=tools/go.mod buf`): `buf lint` (STANDARD + COMMENTS) clean; `buf format -d --exit-code` clean; `buf breaking` against the worktree's `api/` clean (additive).

## Data model & migrations
None. Search reads the in-memory graph. Notes are already on `domain.Task`.

## Reuse analysis

| Capability | Choice | Abstraction & location | Justification |
|-----------|--------|------------------------|---------------|
| Case-insensitive substring match | **Extract** | `containsFold` in `internal/core/search.go`; `SearchLinkCandidates` migrates (`planner.go:965`) | The inline `strings.Contains(strings.ToLower(…))` would get a second copy. It's a one-line migration in the same package. |
| Ordering by distance to a day | New (sibling) | `searchOrder` in `search.go` | `sortByDistance` (`links.go:251`) puts the past first on ties and has no done section. The spec needs the future first plus a completion-time section. Changing it would change link-picker order (a settled behaviour). |
| Paging | Extend (pattern) | own `searchToken` in `search.go`, base64url + version prefix like `page.go:31-45` | GetSnapshot's keyset cursor is over (day, rank, id). Same token conventions, different position. |
| Day-view order within a day | Reuse | the (rank, id) and parent-then-children rules of `children`/`sortTasks` (`tree.go:30-43`, `planner.go:1308`) | No new ordering rule. |
| Generated client over the bridge | Reuse | `CoreHolder` → `PlannerServiceClient` (`core/CoreHolder.kt:92`), `Core.Call` | No bridge change. |
| Latest-wins query | Reuse (pattern) | `flatMapLatest` as in `TodayViewModel.kt:196-202` | Not the picker's `searchJob.cancel()`, which lets a cancelled answer land (`DetailModel.kt:402-415`). |
| Search field | **Extract** | `ui/SearchField.kt` from `LinkPicker`'s private `BasicTextField` + decoration (`LinksCard.kt:207-229`); `LinkPicker` migrates | A second copy would otherwise appear in the overlay. |
| Priority dot, phase glyph | Reuse | `PriorityDot` (`TodayScreen.kt:1268`), `StatusCheck` (`:1237`) | `internal`, as-is. |
| Phase label for a11y | Extend | make `statusName` (`TodayScreen.kt:1313`) `internal` | A result row's TalkBack description names the phase (conventions: a row is one TalkBack item). |
| Day label | Extend | `dayLabel(day, today, locale, withYear = false)` (`Labels.kt:68`) | Adds the year when it differs. The default keeps every caller. |
| Hidden-row reveal | Extend | `rows(…, reveal)` (`TodayRows.kt:33`) | Same place that applies `keep`. Pure, so it's JVM-tested. |
| Reveal on a day + flash | Extend | `revealIndex(taskId, day: LocalDate? = null)` (`TodayViewModel.kt:729`; null = today, the notification path); `WeekAgenda` flashes in the revealed day's section (`WeekAgenda.kt:280`); `revealOnToday` stays as is (notifications) | The flash and scroll in `TodayScreen.kt:336-375` are reused unchanged. |
| Task's current state on tap | Reuse | `WatchTask` first message (sends `deleted` for a gone task, `planner.proto:312-320`) | Avoids a new GetTask RPC. |
| Highlight spans | New | `highlight` in `today/SearchResults.kt` | Nothing on Android highlights matches. It's a presentation-only mirror (conventions: mirrors only for presentation). |
| Notes excerpt | New (core) | `excerpt` in `search.go` | Keeps the response small (notes ≤ 100 k each) and keeps the rule in Go. |

## Architecture compliance

| Rule (architecture.md) | How this design honors it |
|------------------------|---------------------------|
| Android is platform only; screens read the core, never a Kotlin copy of the rules (ADR 0028, 0039) | Matching, order, paging, total and excerpt are in `core.SearchTasks`. Kotlin only formats (`dayLabel`) and highlights (presentation mirror). |
| Core depends only on `domain`; adapters talk to `core.Planner` only | `search.go` uses `domain` + stdlib. `connectapi` calls `Planner.SearchTasks`. |
| Generated planner API imported only by `connectapi`, `main.go`, tests (and the Android gen tree) | Unchanged. |
| buf: validation on requests only; `page_size` gte 0 clamped; tokens ≤ 2048; COMMENTS lint | As specified in API design. |
| Reads take `mu` and scan the in-memory graph | Like `SearchLinkCandidates` (`planner.go:936-976`). |
| Kotlin mirrors only for prediction/presentation | `highlight` and `dayLabel` only. |
| A list row is one TalkBack item whose description starts with the title (conventions, Compose UI) | `ResultRow` merges descendants. The description is "title, day, phase, priority, parent, excerpt". |
| Lifecycle: the keyboard never reopens by itself (Today clears focus on `ON_PAUSE`) | The overlay requests focus only when opened by the user. It clears focus on `ON_PAUSE` like Today. |

## AC → component map

| AC | Components | Test level |
|----|-----------|------------|
| AC-1 open from day/week | entry control, `SearchOverlay` | instrumented (`today/SearchTest`) |
| AC-2 close unchanged | `SearchOverlay` (drawn over the list, BackHandler) | instrumented |
| AC-3 title/notes, case, all days/phases | `core.SearchTasks`, `containsFold` | Go acceptance (`test/acceptance/mobile-search`) + core unit |
| AC-4 status note/deleted not matched | `core.SearchTasks` | Go acceptance |
| AC-5 trim, blank → hint | core (blank → nothing), `SearchModel` (Hint) | Go acceptance + JVM `SearchModelTest` |
| AC-6 live, latest wins | `SearchModel` | JVM (fake transport, delayed answers) |
| AC-7 order | `searchOrder` | Go acceptance + core unit |
| AC-8 paging + count | core token, `SearchModel.showMore`, "Show more" row | Go acceptance + JVM + instrumented ("120 results" visible) |
| AC-9 no matches | `SearchModel` (NoMatch), overlay | JVM + instrumented |
| AC-10 row content | core (`parent_title`, `notes_excerpt`), `resultRows`, `highlight`, `dayLabel(withYear)`, `ResultRow` | Go acceptance (data) + JVM (rows) + instrumented (facts) |
| AC-11 choose from day view | `revealOn`, `revealIndex`, flash | instrumented |
| AC-12 choose from week view | `revealOn`, `WeekAgenda` flash | instrumented |
| AC-13 hidden row reveal | `rows(…, reveal)`, `revealed` clearing | JVM (`TodayRowsTest`) + instrumented |
| AC-14 reopen keeps query, refreshed | `SearchModel.refresh` on open | JVM + instrumented |
| AC-15 clear / restart empty | `SearchModel` + `LastSearch` (process scope: a restart is a new process) | JVM (clear) + instrumented (restart) |
| AC-16 revealed row opens details | existing row tap | instrumented |
| AC-17 gone / moved | `revealOn` (WatchTask first message) | JVM (fake WatchTask deleted / moved) + instrumented (delete via API, then tap) |

The perf budget is guarded by a core benchmark `BenchmarkSearchTasks`: 10k tasks with 500-byte notes,
for a query that matches every title and one that matches only notes. Budget: one keystroke well under
16 ms on the dev Mac, as for `BenchmarkSearchLinkCandidates` (`links_test.go:782`). The hot RPC also gets
`BenchmarkSearchTasksRPC` in `internal/adapter/connectapi/bench_test.go` (mapping + encoding of a full
200-match page), beside `BenchmarkSnapshotRPC` (architecture.md recipe step 6).

## Security considerations
Local, single-user API with no new trust boundary. Input is bounded by protovalidate (query ≤ 1000,
token ≤ 2048) and by the core's rune check. A forged page token can only select an offset of the
caller's own data, and an out-of-range offset returns an empty page. Notes never travel in full: only
an excerpt of at most 120 runes does.

## Visual design
Prototype with the three options: https://claude.ai/artifact/MgoKL2vBLBYYuVhGA7upQ7 (`design-options.html`).
**Chosen: B · Search in the entry bar** (user, 2026-12-23). A (header magnifier) and C (pull down) were rejected.

- **Entry:** a 48 dp magnifier button (`Glyphs.Search`, 16-viewport stroke like `Glyphs.Sync`, tinted
  `onSurfaceVariant`) at the start of the bottom `EntryBar` row, before the faint plus. The bar is in both
  the Day and Week views (`TodayScreen.kt:442`), so AC-1 holds in both. TalkBack: "Search tasks". The
  header and its width budget are unchanged.
- **Open:** the search overlay covers the Today screen (inside `TodayScreen`'s root `Box`, over the
  list, like `DetailOverlay`). Its query field is **docked at the bottom**, where the entry bar was, and
  focused with the keyboard up (`imePadding`), so typing happens where the thumb already is. The field
  is `SearchField` with a leading magnifier, the "Search tasks" placeholder, and a clear ✕ while it
  has text. IME action: Search (hides the keyboard, keeps the results).
- **Top strip:** the result count ("73 results"), or empty for the hint and no-match states, at the
  start, and a close ✕ (48 dp, "Close search") at the end. System Back also closes. When the keyboard is
  up, Back first hides it (platform behaviour), then closes.
- **Results:** they fill the space between the strip and the field, top-down in search order, in a
  surface card like the day list. A "Done" section label comes before the first done match. "Show more"
  is an accent text row at the end. Rows: status glyph (`StatusCheck`) on the left. Then the title, one
  line with the match highlighted on an accent tint (`primary` at 22 % in light, 30 % in dark). Then a
  meta line: the phase when it isn't To do, and "in <parent>" for a subtask. Then, for a notes-only
  match, a one-line excerpt with the match highlighted. On the right, the day label over the priority
  dot. Done rows show the title struck through in `onSurfaceVariant`, as in the day list, at 72 % alpha.
- **States:** the hint is a centred magnifier plus "Find any task by words in its title or notes, on
  any day." No match reads "No tasks match “q”". "Task no longer exists" is the existing `NoticeBar`
  snackbar style over the results.
- **Choosing:** the overlay closes (keyboard hidden) and the list moves and flashes as in the prototype
  (the existing 1200 ms flash). Reduced motion keeps the static tint (the existing animator-off path).

## Alternatives considered
### Client-side search over `GetSnapshot` — rejected
This would page every task (notes included) into Kotlin and copy the match and order rules there.
That breaks ADR 0039 (no Kotlin copy of rules) and costs a full snapshot per search.
### Generalise `SearchLinkCandidates` — rejected
It is a bounded type-ahead with no paging (ADR 0018). It matches titles only, lists open top-level
tasks, needs a `task_id`, and computes cycle info. Bending it would change a settled contract. Only the
matcher is shared (Extract).
### A streaming `WatchSearch` view — rejected
The spec only requires a refresh on the next keystroke or on reopen (live refresh while idle is a
non-goal). A unary call is simpler and needs no view fan-out.
### A separate `Screen.SEARCH` in `MainActivity` — rejected
Swapping screens disposes Today's composition and its list scroll state. AC-2 would then need saved
scroll state. An overlay over the list, like `DetailOverlay`, keeps it for free.
### Keyset page token — rejected
The two-section order would need a composite cursor (section, distance, side, ranks, completion
time). An offset bound to the query is simpler, and its skip-or-repeat on concurrent change is the
same trade-off GetSnapshot documents.

## Risks & open points
- Go `strings.ToLower` and Kotlin `lowercase(Locale.ROOT)` differ on a few special cases (e.g. 'İ').
  A highlight may then miss a match that the core found. This is accepted as presentation only.
- Notes scanning cost: 10k tasks × large notes per keystroke. The benchmark guards it. If the budget
  is missed in build, add a lower-cased text cache on `put` (a design deviation to raise, not a silent
  change).
- Week view: a carried-over open task also shows in today's section. The reveal flashes the section of
  the task's own day, as the spec says ("the week containing the task's day").

## Proposed ADRs
- `docs/adr/0046-task-search.md` (number checked free on main, every branch and every in-flight
  feature): text search lives in the core as `SearchTasks`. It matches title and notes on every day
  and phase, orders by an open/done two-section rule, uses an offset page token bound to the query,
  returns `total_count`, and returns excerpts instead of notes. On Android, a search is an overlay over
  Today, and a reveal can target any day and show a hidden row without changing preferences. It
  references 0018 (type-ahead exception) and 0045. It **amends ADR 0011**: phone search results show an
  explicit "Show more" row (the user's choice, settled at spec), where 0011 says "never page buttons";
  `total_count` is a new paging field (counted per page). It **refines ADR 0039**: search results are a
  query re-run on each keystroke or reopen, not a view stream, so 0039's view bounds don't apply. 0011's
  status line gets "amended by 0046" in the same change (repo ADR amendment convention).
